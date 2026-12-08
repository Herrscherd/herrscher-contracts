package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestBuildNeverLendsASignInOnlySecret(t *testing.T) {
	interactive := ConnectorKind{Name: "s3", Help: "h", SignIn: SignInInteractive, Settings: []ConnectorSetting{
		{Key: "password", Help: "h", Secret: true, SignInOnly: true},
		{Key: "session", Help: "h", Secret: true},
	}, Interactive: func(context.Context, SignInRun) (map[string]ConnectorSecret, error) {
		return make(map[string]ConnectorSecret), nil
	}}
	connector := NewConnector(testFamily, []ConnectorKind{interactive}, newTestBucket, NewOperation(readSpec(), streaming("")))
	source := &recordingSecrets{}
	lent := capturedSecrets(t, connector, source)
	ctx := context.Background()
	if _, err := lent.Secret(ctx, "session"); err != nil {
		t.Errorf("stored secret: %v", err)
	}
	rotated, err := NewConnectorSecret("rotated")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lent.Secret(ctx, "password"); !errors.Is(err, ErrUndeclaredSecret) {
		t.Errorf("Secret(sign in only) = %v, want ErrUndeclaredSecret", err)
	}
	if err := lent.Replace(ctx, "password", rotated); !errors.Is(err, ErrUndeclaredSecret) {
		t.Errorf("Replace(sign in only) = %v, want ErrUndeclaredSecret", err)
	}
	if strings.Join(source.asked, ",") != "session" || len(source.replaced) > 0 {
		t.Fatalf("the host store was asked %q and received %q, want only the stored secret read", source.asked, source.replaced)
	}
}

func TestHooksReachThePluginOnlyWhenItSetsThem(t *testing.T) {
	ctx := context.Background()
	bare := standardConnector()
	if held, err := bare.Holds(ctx, "dir", testInstance(t)); held || err != nil {
		t.Errorf("Holds without a hook = %v, %v, want false", held, err)
	}
	if err := bare.Forget(ctx, ConnectorConfig{}); err != nil {
		t.Errorf("Forget without a hook = %v", err)
	}
	if _, drives, err := bare.Tool(ctx, "dir"); drives || err != nil {
		t.Errorf("Tool without a hook = %v, %v, want no command", drives, err)
	}
	errGone := errors.New("gone")
	var forgotten ConnectorConfig
	hooked := standardConnector().WithHooks(ConnectorHooks{
		Holds: func(_ context.Context, dir string, name ConnectorName) (bool, error) {
			return dir == "dir" && name.String() == "assets", nil
		},
		Forget: func(_ context.Context, config ConnectorConfig) error { forgotten = config; return errGone },
		Tool: func(context.Context, string) (ConnectorTool, error) {
			return ConnectorTool{Command: "tool", Version: "v1"}, nil
		},
	})
	if held, err := hooked.Holds(ctx, "dir", testInstance(t)); !held || err != nil {
		t.Errorf("Holds = %v, %v, want true", held, err)
	}
	if err := hooked.Forget(ctx, ConnectorConfig{Instance: testInstance(t), Dir: "dir"}); !errors.Is(err, errGone) || forgotten.Dir != "dir" {
		t.Errorf("Forget = %v with %+v, want the hook's error and the config", err, forgotten)
	}
	if tool, drives, err := hooked.Tool(ctx, "dir"); !drives || err != nil || tool.Version != "v1" {
		t.Errorf("Tool = %+v, %v, %v", tool, drives, err)
	}
}

func TestTextRendersOnlyTheOperationsThatDeclareIt(t *testing.T) {
	connector := NewConnector(testFamily, []ConnectorKind{keysKind()}, newTestBucket,
		NewOperation(readSpec(), streaming("")).WithText(func(view TextView) (string, error) {
			var count int
			if err := json.Unmarshal(view.Data, &count); err != nil {
				return "", err
			}
			return view.Text("count", map[string]any{"Count": count}) + " in " + view.Path("key").String(), nil
		}),
		NewOperation(writeSpec(), streaming("")),
	)
	key, err := ParseScopedPath("a/b")
	if err != nil {
		t.Fatal(err)
	}
	view := TextView{Paths: map[string]ScopedPath{"key": key}, Data: json.RawMessage("3"), Text: func(key string, params map[string]any) string {
		return key + "=" + fmt.Sprint(params["Count"])
	}}
	text, err := connector.Text("get", view)
	if err != nil || text != "count=3 in a/b" {
		t.Errorf("Text(get) = %q, %v", text, err)
	}
	if _, err := connector.Text("put", view); !errors.Is(err, ErrNoText) {
		t.Errorf("Text(put) = %v, want ErrNoText for an operation that binds no renderer", err)
	}
}

func TestValidateRefusesEveryNameTheHostKeeps(t *testing.T) {
	for _, name := range ReservedOperations() {
		spec := readSpec()
		spec.Name = name
		err := NewConnector(testFamily, []ConnectorKind{keysKind()}, newTestBucket, NewOperation(spec, streaming(""))).Validate()
		if declaration, located := errors.AsType[*ConnectorDeclarationError](err); !errors.Is(err, ErrReservedOperation) || !located || declaration.Operation != name {
			t.Errorf("operation %q: Validate = %v, want ErrReservedOperation on it", name, err)
		}
	}
	for _, key := range ReservedSettings() {
		kind := keysKind()
		kind.Settings = append(kind.Settings, ConnectorSetting{Key: key, Help: "h"})
		err := NewConnector(testFamily, []ConnectorKind{kind}, newTestBucket, NewOperation(readSpec(), streaming(""))).Validate()
		if declaration, located := errors.AsType[*ConnectorDeclarationError](err); !errors.Is(err, ErrReservedSetting) || !located || declaration.Kind != kind.Name {
			t.Errorf("setting %q: Validate = %v, want ErrReservedSetting on its kind", key, err)
		}
	}
}

func TestRunHandsTheMetaToTheHostEncodedWithinTheCap(t *testing.T) {
	spec := readSpec()
	spec.Stream, spec.MaxBytes, spec.MaxDataBytes = false, 0, 24
	meta := func(value any) runFunc {
		return func(context.Context, *testBucket, OperationCall) (OperationOutput, error) {
			return OperationOutput{Data: 1, Meta: value}, nil
		}
	}
	connector := testConnector(map[string]OperationSpec{"get": spec}, map[string]runFunc{"get": meta(map[string]bool{"truncated": true})})
	output, err := buildTest(t, connector, nil).Run(context.Background(), "get", keyedCall(t, 0))
	if raw, encoded := output.Meta.(json.RawMessage); err != nil || !encoded || string(raw) != `{"truncated":true}` {
		t.Fatalf("Run = %#v, %v, want the meta encoded", output.Meta, err)
	}
	large := testConnector(map[string]OperationSpec{"get": spec}, map[string]runFunc{"get": meta(strings.Repeat("x", 32))})
	if _, err := buildTest(t, large, nil).Run(context.Background(), "get", keyedCall(t, 0)); !errors.Is(err, ErrConnectorTooLarge) {
		t.Fatalf("Run with meta past the cap = %v, want ErrConnectorTooLarge", err)
	}
}

func TestSyncRunsOnlyWhenTheConnectorDeclaresIt(t *testing.T) {
	ctx := context.Background()
	config := ConnectorConfig{Instance: testInstance(t), Dir: "dir"}
	if got := standardConnector().SyncEvery(); got != 0 {
		t.Fatalf("SyncEvery without a hook = %v, want 0", got)
	}
	if err := standardConnector().Sync(ctx, config, nil); err != nil {
		t.Fatalf("Sync without a hook = %v", err)
	}
	var ran ConnectorConfig
	synced := standardConnector().WithHooks(ConnectorHooks{
		Sync: func(_ context.Context, config ConnectorConfig, _ ConnectorSecrets) error {
			ran = config
			return nil
		},
		SyncEvery: time.Minute,
	})
	if got := synced.SyncEvery(); got != time.Minute {
		t.Fatalf("SyncEvery = %v, want 1m", got)
	}
	if err := synced.Sync(ctx, config, nil); err != nil || ran.Dir != "dir" {
		t.Fatalf("Sync = %v with config %+v, want the hooked call with dir", err, ran)
	}
}

func TestNotifyRunsOnlyWhenTheConnectorDeclaresIt(t *testing.T) {
	ctx := context.Background()
	config := ConnectorConfig{Instance: testInstance(t), Dir: "dir"}
	if got := standardConnector().NotifyEvery(); got != 0 {
		t.Fatalf("NotifyEvery without a hook = %v, want 0", got)
	}
	if notices, err := standardConnector().Notify(ctx, config, nil); err != nil || notices != nil {
		t.Fatalf("Notify without a hook = %v, %v, want nothing", notices, err)
	}
	var ran ConnectorConfig
	notifying := standardConnector().WithHooks(ConnectorHooks{
		Notify: func(_ context.Context, config ConnectorConfig, _ ConnectorSecrets) ([]OperatorNotice, error) {
			ran = config
			return []OperatorNotice{{Key: "due", Params: map[string]any{"title": "call"}}}, nil
		},
		NotifyEvery: time.Minute,
	})
	if got := notifying.NotifyEvery(); got != time.Minute {
		t.Fatalf("NotifyEvery = %v, want 1m", got)
	}
	notices, err := notifying.Notify(ctx, config, nil)
	if err != nil || ran.Dir != "dir" || len(notices) != 1 || notices[0].Key != "due" || notices[0].Params["title"] != "call" {
		t.Fatalf("Notify = %v, %v with config %+v, want the hooked notice with dir", notices, err, ran)
	}
}

func TestNotifyEveryIsZeroWithoutANotifyHook(t *testing.T) {
	period := standardConnector().WithHooks(ConnectorHooks{NotifyEvery: time.Minute})
	if got := period.NotifyEvery(); got != 0 {
		t.Fatalf("NotifyEvery with a period but no Notify hook = %v, want 0 so the host runs no loop", got)
	}
}

func TestAcknowledgeReachesOnlyAConnectorThatDeclaresIt(t *testing.T) {
	ctx := context.Background()
	config := ConnectorConfig{Instance: testInstance(t), Dir: "dir"}
	if err := standardConnector().Acknowledge(ctx, config, nil, []string{"r1"}); err != nil {
		t.Fatalf("Acknowledge without a hook = %v, want nothing", err)
	}
	var acked []string
	acking := standardConnector().WithHooks(ConnectorHooks{
		Acknowledge: func(_ context.Context, _ ConnectorConfig, _ ConnectorSecrets, ids []string) error {
			acked = ids
			return nil
		},
	})
	if err := acking.Acknowledge(ctx, config, nil, []string{"r1", "r2"}); err != nil {
		t.Fatalf("Acknowledge = %v", err)
	}
	if len(acked) != 2 || acked[0] != "r1" || acked[1] != "r2" {
		t.Fatalf("acknowledged %v, want the two identifiers", acked)
	}
	called := false
	counting := standardConnector().WithHooks(ConnectorHooks{
		Acknowledge: func(context.Context, ConnectorConfig, ConnectorSecrets, []string) error {
			called = true
			return nil
		},
	})
	if err := counting.Acknowledge(ctx, config, nil, nil); err != nil || called {
		t.Fatalf("Acknowledge of nothing called the hook = %v, err %v, want no call", called, err)
	}
}
