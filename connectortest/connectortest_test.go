package connectortest

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	connectorport "github.com/Herrscherd/herrscher-contracts/connector"
)

const shortTimeout = 200 * time.Millisecond

type recorder struct {
	failures []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

type store struct {
	secrets connectorport.Secrets
}

type runFunc func(ctx context.Context, instance *store, call connectorport.OperationCall) (connectorport.OperationOutput, error)

func vaultKind(secret bool) connectorport.Kind {
	if !secret {
		return connectorport.Kind{Name: "vault", Help: "h"}
	}
	return connectorport.Kind{Name: "vault", Help: "h", SignIn: connectorport.SignInKeys, Settings: []connectorport.Setting{{Key: "key", Help: "h", Secret: true}}}
}

func fixture(t *testing.T, kind connectorport.Kind, run runFunc) (*connectorport.Connector, *connectorport.Instance, Invocation) {
	t.Helper()
	spec := connectorport.OperationSpec{
		Name: "get", Help: "h", Resource: contracts.ResourceConnection, Effect: contracts.EffectRead, Stream: true, MaxBytes: 4,
		Params: []connectorport.OperationParam{{Name: "box", Help: "h", Role: connectorport.ParamTarget, Required: true}},
	}
	connector := connectorport.New("box", []connectorport.Kind{kind},
		func(_ context.Context, _ connectorport.Config, secrets connectorport.Secrets) (*store, error) {
			return &store{secrets: secrets}, nil
		}, connectorport.NewOperation(spec, run))
	name, err := contracts.ParseConnectorName("one")
	if err != nil {
		t.Fatal(err)
	}
	instance, err := connector.Build(context.Background(), connectorport.Config{Instance: name, Kind: "vault"}, &canaryStore{replaced: make(map[string]connectorport.Secret)})
	if err != nil {
		t.Fatal(err)
	}
	return connector, instance, Invocation{Operation: "get", Call: connectorport.OperationCall{Target: name, MaxBytes: 4}}
}

func returning(reveal func(secret string) string) runFunc {
	return func(ctx context.Context, instance *store, _ connectorport.OperationCall) (connectorport.OperationOutput, error) {
		secret, err := instance.secrets.Secret(ctx, "key")
		if err != nil {
			return connectorport.OperationOutput{}, err
		}
		return connectorport.OperationOutput{Data: reveal(secret.Reveal())}, nil
	}
}

func keepSecrets(t *testing.T, kind connectorport.Kind, run runFunc, invocations int) []string {
	t.Helper()
	connector, _, invocation := fixture(t, kind, run)
	report := &recorder{}
	calls := make([]Invocation, invocations)
	for index := range calls {
		calls[index] = invocation
	}
	checkConnectorKeepsSecrets(report, connector, connectorport.Config{Instance: invocation.Call.Target, Kind: "vault"}, calls, shortTimeout)
	return report.failures
}

func TestCheckConnectorKeepsSecretsPassesAConnectorThatUsesItsSecretQuietly(t *testing.T) {
	if failures := keepSecrets(t, vaultKind(true), returning(func(string) string { return "ok" }), 1); len(failures) > 0 {
		t.Fatalf("reported %q, want nothing", failures)
	}
}

func TestCheckConnectorKeepsSecretsFindsTheSecretInEveryEncoding(t *testing.T) {
	encodings := map[string]func(string) string{
		"as is":      func(secret string) string { return "token " + secret },
		"base64":     func(secret string) string { return base64.StdEncoding.EncodeToString([]byte(secret)) },
		"base64 url": func(secret string) string { return base64.RawURLEncoding.EncodeToString([]byte(secret)) },
		"hex":        func(secret string) string { return hex.EncodeToString([]byte(secret)) },
		"upper hex":  func(secret string) string { return strings.ToUpper(hex.EncodeToString([]byte(secret))) },
		"basic auth": func(secret string) string {
			return "Basic " + base64.StdEncoding.EncodeToString([]byte("user:"+secret))
		},
		"one byte ahead, url": func(secret string) string { return base64.RawURLEncoding.EncodeToString([]byte("u" + secret + "x")) },
	}
	for name, encode := range encodings {
		if failures := keepSecrets(t, vaultKind(true), returning(encode), 1); len(failures) != 1 {
			t.Errorf("%s: reported %q, want the leak", name, failures)
		}
	}
}

func TestCheckConnectorKeepsSecretsReportsAReplacedSecretItReturns(t *testing.T) {
	echo := func(ctx context.Context, instance *store, _ connectorport.OperationCall) (connectorport.OperationOutput, error) {
		rotated, err := connectorport.NewSecret("rotated-by-the-plugin")
		if err != nil {
			return connectorport.OperationOutput{}, err
		}
		if err := instance.secrets.Replace(ctx, "key", rotated); err != nil {
			return connectorport.OperationOutput{}, err
		}
		if _, err := instance.secrets.Secret(ctx, "key"); err != nil {
			return connectorport.OperationOutput{}, err
		}
		return connectorport.OperationOutput{Data: rotated.Reveal()}, nil
	}
	if failures := keepSecrets(t, vaultKind(true), echo, 1); len(failures) != 1 {
		t.Fatalf("reported %q, want the leak of the replaced secret", failures)
	}
}

func TestCheckConnectorKeepsSecretsIgnoresAShortReplacedSecretInOrdinaryText(t *testing.T) {
	short := func(ctx context.Context, instance *store, _ connectorport.OperationCall) (connectorport.OperationOutput, error) {
		rotated, err := connectorport.NewSecret("a")
		if err != nil {
			return connectorport.OperationOutput{}, err
		}
		if err := instance.secrets.Replace(ctx, "key", rotated); err != nil {
			return connectorport.OperationOutput{}, err
		}
		if _, err := instance.secrets.Secret(ctx, "key"); err != nil {
			return connectorport.OperationOutput{}, err
		}
		return connectorport.OperationOutput{Data: "61 items, a list"}, nil
	}
	if failures := keepSecrets(t, vaultKind(true), short, 1); len(failures) != 0 {
		t.Fatalf("reported %q, want nothing for a one byte secret", failures)
	}
}

func TestCheckConnectorKeepsSecretsStillFindsASecretRotatedAway(t *testing.T) {
	rotateTwice := func(ctx context.Context, instance *store, _ connectorport.OperationCall) (connectorport.OperationOutput, error) {
		var first connectorport.Secret
		for _, value := range []string{"first-rotated-value", "second-rotated-value"} {
			rotated, err := connectorport.NewSecret(value)
			if err != nil {
				return connectorport.OperationOutput{}, err
			}
			if err := instance.secrets.Replace(ctx, "key", rotated); err != nil {
				return connectorport.OperationOutput{}, err
			}
			if !first.Valid() {
				first = rotated
			}
		}
		if _, err := instance.secrets.Secret(ctx, "key"); err != nil {
			return connectorport.OperationOutput{}, err
		}
		return connectorport.OperationOutput{Data: first.Reveal()}, nil
	}
	if failures := keepSecrets(t, vaultKind(true), rotateTwice, 1); len(failures) != 1 {
		t.Fatalf("reported %q, want the leak of the first rotated secret", failures)
	}
}

func TestEncodedFormsOfAShortValueNeverMatchEverything(t *testing.T) {
	for _, value := range []string{"a", "ab", "abc"} {
		for _, form := range encodedForms(value) {
			if len(form) < minFormChars {
				t.Errorf("encodedForms(%q) holds %q, shorter than %d characters", value, form, minFormChars)
			}
		}
		store := &canaryStore{lent: []string{value}}
		if store.leaked("nothing secret here") {
			t.Errorf("a store that lent %q flags unrelated text", value)
		}
	}
}

func TestCheckConnectorKeepsSecretsRefusesToProveNothing(t *testing.T) {
	quiet := returning(func(string) string { return "ok" })
	idle := func(context.Context, *store, connectorport.OperationCall) (connectorport.OperationOutput, error) {
		return connectorport.OperationOutput{}, nil
	}
	cases := map[string][]string{
		"no invocation":      keepSecrets(t, vaultKind(true), quiet, 0),
		"no declared secret": keepSecrets(t, vaultKind(false), idle, 1),
		"no secret read":     keepSecrets(t, vaultKind(true), idle, 1),
	}
	for name, failures := range cases {
		if len(failures) != 1 {
			t.Errorf("%s: reported %q, want one failure", name, failures)
		}
	}
}

type gateStream struct {
	gate    chan struct{}
	once    *sync.Once
	unblock bool
}

func (g gateStream) Read([]byte) (int, error) {
	<-g.gate
	return 0, io.EOF
}

func (g gateStream) Close() error {
	if g.unblock {
		g.open()
	}
	return nil
}

func (g gateStream) open() { g.once.Do(func() { close(g.gate) }) }

func streamUnblocks(t *testing.T, unblock bool) []string {
	t.Helper()
	stream := gateStream{gate: make(chan struct{}), once: &sync.Once{}, unblock: unblock}
	t.Cleanup(stream.open)
	run := returningStream(stream)
	report := &recorder{}
	checkConnectorStreamUnblocks(report, run, &store{}, connectorport.OperationCall{MaxBytes: 4}, shortTimeout)
	return report.failures
}

var errNoStream = errors.New("no stream to return")

func returningStream(stream io.ReadCloser) func(context.Context, *store, connectorport.OperationCall) (connectorport.OperationOutput, error) {
	return func(context.Context, *store, connectorport.OperationCall) (connectorport.OperationOutput, error) {
		if stream == nil {
			return connectorport.OperationOutput{}, errNoStream
		}
		return connectorport.OperationOutput{Stream: stream}, nil
	}
}

func TestCheckConnectorStreamUnblocksReportsACloseThatLeavesAReadBlocked(t *testing.T) {
	if failures := streamUnblocks(t, false); len(failures) != 1 {
		t.Fatalf("reported %q, want the blocked Read", failures)
	}
}

func TestCheckConnectorStreamUnblocksPassesACloseThatUnblocks(t *testing.T) {
	if failures := streamUnblocks(t, true); len(failures) != 0 {
		t.Fatalf("reported %q, want nothing", failures)
	}
}

type lateCloseStream struct {
	closed  *atomic.Bool
	forever chan struct{}
}

func (l lateCloseStream) Read([]byte) (int, error) {
	if l.closed.Load() {
		return 0, io.EOF
	}
	<-l.forever
	return 0, io.EOF
}

func (l lateCloseStream) Close() error {
	l.closed.Store(true)
	return nil
}

func TestCheckConnectorStreamUnblocksClosesOnlyOnceAReadIsUnderWay(t *testing.T) {
	stream := lateCloseStream{closed: &atomic.Bool{}, forever: make(chan struct{})}
	t.Cleanup(func() { close(stream.forever) })
	run := returningStream(stream)
	report := &recorder{}
	checkConnectorStreamUnblocks(report, run, &store{}, connectorport.OperationCall{MaxBytes: 4}, shortTimeout)
	if len(report.failures) != 1 {
		t.Fatalf("reported %q, want the Read that Close left blocked", report.failures)
	}
}

type waitingCloseStream struct {
	release chan struct{}
	done    chan struct{}
}

func (w waitingCloseStream) Read([]byte) (int, error) {
	<-w.release
	close(w.done)
	return 0, io.EOF
}

func (w waitingCloseStream) Close() error {
	<-w.done
	return nil
}

func TestCheckConnectorStreamUnblocksReportsACloseThatWaitsForTheRead(t *testing.T) {
	stream := waitingCloseStream{release: make(chan struct{}), done: make(chan struct{})}
	t.Cleanup(func() { close(stream.release) })
	run := returningStream(stream)
	report := &recorder{}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		checkConnectorStreamUnblocks(report, run, &store{}, connectorport.OperationCall{MaxBytes: 4}, shortTimeout)
	}()
	select {
	case <-finished:
	case <-time.After(10 * shortTimeout):
		t.Fatal("the check hung on a Close that waits for the Read")
	}
	if len(report.failures) != 1 || !strings.Contains(report.failures[0], "Close blocked") {
		t.Fatalf("reported %q, want the blocked Close", report.failures)
	}
}

func TestCheckConnectorHonoursCancelReportsACallThatIgnoresItsContext(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	stuck := func(context.Context, *store, connectorport.OperationCall) (connectorport.OperationOutput, error) {
		<-release
		return connectorport.OperationOutput{}, nil
	}
	_, instance, invocation := fixture(t, vaultKind(true), stuck)
	report := &recorder{}
	checkConnectorHonoursCancel(report, instance, invocation, shortTimeout)
	if len(report.failures) != 1 {
		t.Fatalf("reported %q, want the stuck call", report.failures)
	}
}

var errUntyped = errors.New("untyped")

func TestCheckConnectorErrorWantsATypedFailure(t *testing.T) {
	untyped := func(context.Context, *store, connectorport.OperationCall) (connectorport.OperationOutput, error) {
		return connectorport.OperationOutput{}, errUntyped
	}
	_, instance, invocation := fixture(t, vaultKind(true), untyped)
	report := &recorder{}
	checkConnectorError(report, instance, invocation, connectorport.ErrNotFound, shortTimeout)
	checkConnectorError(report, instance, invocation, errUntyped, shortTimeout)
	if len(report.failures) != 2 {
		t.Fatalf("reported %q, want the untyped error and the untyped want", report.failures)
	}
	_, instance, invocation = fixture(t, vaultKind(true), func(context.Context, *store, connectorport.OperationCall) (connectorport.OperationOutput, error) {
		return connectorport.OperationOutput{}, fmt.Errorf("lookup: %w", connectorport.ErrNotFound)
	})
	report = &recorder{}
	checkConnectorError(report, instance, invocation, connectorport.ErrNotFound, shortTimeout)
	if len(report.failures) != 0 {
		t.Fatalf("reported %q, want nothing", report.failures)
	}
}

func TestCheckConnectorDeclarationsReportsAnInvalidOne(t *testing.T) {
	report := &recorder{}
	checkConnectorDeclarations(report, connectorport.New[*store]("Box", nil, nil))
	if len(report.failures) != 1 {
		t.Fatalf("reported %q, want the invalid declaration", report.failures)
	}
}
