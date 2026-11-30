package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

const testFamily = "bucket"

type testBucket struct{}

func targetParam() OperationParam {
	return OperationParam{Name: "bucket", Help: "h", Role: ParamTarget, Required: true}
}

func pathParam(name string, required bool) OperationParam {
	return OperationParam{Name: name, Help: "h", Role: ParamScopedPath, Required: required}
}

func readSpec() OperationSpec {
	return OperationSpec{Name: "get", Help: "h", Effect: EffectRead, Params: []OperationParam{targetParam(), pathParam("key", true)}, Stream: true, MaxBytes: 8}
}

func writeSpec() OperationSpec {
	return OperationSpec{
		Name: "put", Help: "h", Effect: EffectWrite, MaxBytes: 8,
		Params: []OperationParam{
			{Name: "from", Help: "h", Role: ParamLocalSource, Required: true},
			{Name: "class", Help: "h", Role: ParamValue},
			pathParam("key", true),
			targetParam(),
		},
	}
}

func keysKind() ConnectorKind {
	return ConnectorKind{Name: "s3", Help: "h", SignIn: SignInKeys, Settings: []ConnectorSetting{
		{Key: "access_key_id", Help: "h", Required: true},
		{Key: "secret_access_key", Help: "h", Required: true, Secret: true},
	}}
}

func newTestBucket(context.Context, ConnectorConfig, ConnectorSecrets) (*testBucket, error) {
	return &testBucket{}, nil
}

type runFunc func(ctx context.Context, bucket *testBucket, call OperationCall) (OperationOutput, error)

func testConnector(specs map[string]OperationSpec, runs map[string]runFunc) *Connector {
	operations := make([]Operation[*testBucket], 0, len(specs))
	for _, name := range []string{"get", "put", "other"} {
		if spec, ok := specs[name]; ok {
			operations = append(operations, NewOperation(spec, runs[name]))
		}
	}
	return NewConnector(testFamily, []ConnectorKind{keysKind()},
		newTestBucket, operations...)
}

func streaming(text string) runFunc {
	return func(context.Context, *testBucket, OperationCall) (OperationOutput, error) {
		return OperationOutput{Stream: io.NopCloser(strings.NewReader(text))}, nil
	}
}

func standardConnector() *Connector {
	return testConnector(
		map[string]OperationSpec{"get": readSpec(), "put": writeSpec()},
		map[string]runFunc{"get": streaming("ok"), "put": func(_ context.Context, _ *testBucket, call OperationCall) (OperationOutput, error) {
			source, _ := call.Source("from")
			read, err := io.ReadAll(source)
			return OperationOutput{Data: len(read)}, err
		}},
	)
}

func buildTest(t *testing.T, connector *Connector, secrets ConnectorSecrets) *ConnectorInstance {
	t.Helper()
	instance, err := connector.Build(context.Background(), ConnectorConfig{Instance: testInstance(t), Kind: "s3"}, secrets)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return instance
}

func testInstance(t *testing.T) ConnectorName {
	t.Helper()
	name, err := ParseConnectorName("assets")
	if err != nil {
		t.Fatal(err)
	}
	return name
}

func TestValidateAcceptsTheStandardDeclaration(t *testing.T) {
	if err := standardConnector().Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestValidateNamesEachFaultAndWhereItIs(t *testing.T) {
	withSpec := func(edit func(spec *OperationSpec)) map[string]OperationSpec {
		spec := writeSpec()
		edit(&spec)
		return map[string]OperationSpec{"put": spec}
	}
	cases := []struct {
		name  string
		specs map[string]OperationSpec
		param string
		want  error
	}{
		{"operation name", withSpec(func(s *OperationSpec) { s.Name = "Put" }), "", ErrInvalidConnectorWord},
		{"operation help", withSpec(func(s *OperationSpec) { s.Help = "" }), "", ErrMissingHelp},
		{"zero effect", withSpec(func(s *OperationSpec) { s.Effect = 0 }), "", ErrUnknownEffect},
		{"no target", withSpec(func(s *OperationSpec) { s.Params = s.Params[:3] }), "", ErrTargetCount},
		{"two targets", withSpec(func(s *OperationSpec) { s.Params = append(s.Params, targetParam()) }), "", ErrTargetCount},
		{"optional target", withSpec(func(s *OperationSpec) { s.Params[3].Required = false }), "", ErrTargetCount},
		{"write without a path", withSpec(func(s *OperationSpec) { s.Params[2].Required = false }), "", ErrWriteWithoutScopedPath},
		{"sink without stream", withSpec(func(s *OperationSpec) {
			s.Params = append(s.Params, OperationParam{Name: "to", Help: "h", Role: ParamLocalSink})
		}), "", ErrSinkWithoutStream},
		{"source without cap", withSpec(func(s *OperationSpec) { s.MaxBytes = 0 }), "", ErrMissingSizeCap},
		{"cap without use", map[string]OperationSpec{"get": func() OperationSpec { s := readSpec(); s.Stream = false; return s }()}, "", ErrMissingSizeCap},
		{"reserved param", withSpec(func(s *OperationSpec) { s.Params[1].Name = "json" }), "json", ErrReservedParam},
		{"duplicate param", withSpec(func(s *OperationSpec) { s.Params[1].Name = "key" }), "key", ErrDuplicateDeclaration},
		{"param help", withSpec(func(s *OperationSpec) { s.Params[1].Help = "" }), "class", ErrMissingHelp},
		{"zero role", withSpec(func(s *OperationSpec) { s.Params[1].Role = 0 }), "class", ErrUnknownParamRole},
	}
	for _, tc := range cases {
		err := testConnector(tc.specs, map[string]runFunc{"get": streaming(""), "put": streaming("")}).Validate()
		declaration, located := errors.AsType[*ConnectorDeclarationError](err)
		if !errors.Is(err, tc.want) || !located || declaration.Param != tc.param {
			t.Errorf("%s: Validate = %v, want %v on param %q", tc.name, err, tc.want, tc.param)
		}
	}
}

func TestValidateRefusesAnUnboundOperationAndADuplicate(t *testing.T) {
	unbound := testConnector(map[string]OperationSpec{"get": readSpec()}, nil)
	if err := unbound.Validate(); !errors.Is(err, ErrMissingRun) {
		t.Errorf("unbound operation: Validate = %v, want ErrMissingRun", err)
	}
	duplicate := NewConnector(testFamily, []ConnectorKind{keysKind()},
		newTestBucket,
		NewOperation(readSpec(), streaming("")), NewOperation(readSpec(), streaming("")))
	if err := duplicate.Validate(); !errors.Is(err, ErrDuplicateDeclaration) {
		t.Errorf("duplicate operation: Validate = %v, want ErrDuplicateDeclaration", err)
	}
	var factory ConnectorFactory[*testBucket]
	if err := NewConnector(testFamily, []ConnectorKind{keysKind()}, factory).Validate(); !errors.Is(err, ErrMissingRun) {
		t.Errorf("nil factory: Validate = %v, want ErrMissingRun", err)
	}
}

func TestValidateMatchesEachSignInWithItsSettings(t *testing.T) {
	secret := []ConnectorSetting{{Key: "token", Help: "h", Secret: true}}
	plain := []ConnectorSetting{{Key: "region", Help: "h"}}
	endpoint := OAuthEndpoint{AuthURL: "https://auth.example/a", TokenURL: "https://auth.example/t", ClientID: "id"}
	interactive := func(context.Context, PluginConfig, SignInTerminal) (map[string]ConnectorSecret, error) {
		return make(map[string]ConnectorSecret), nil
	}
	cases := []struct {
		name  string
		kind  ConnectorKind
		valid bool
	}{
		{"none without secret", ConnectorKind{SignIn: SignInNone, Settings: plain}, true},
		{"none with a secret", ConnectorKind{SignIn: SignInNone, Settings: secret}, false},
		{"keys with a secret", ConnectorKind{SignIn: SignInKeys, Settings: secret}, true},
		{"keys without secret", ConnectorKind{SignIn: SignInKeys, Settings: plain}, false},
		{"oauth with its endpoint", ConnectorKind{SignIn: SignInOAuth, OAuth: endpoint}, true},
		{"oauth over http", ConnectorKind{SignIn: SignInOAuth, OAuth: OAuthEndpoint{AuthURL: "http://a.example", TokenURL: endpoint.TokenURL, ClientID: "id"}}, false},
		{"oauth without client", ConnectorKind{SignIn: SignInOAuth, OAuth: OAuthEndpoint{AuthURL: endpoint.AuthURL, TokenURL: endpoint.TokenURL}}, false},
		{"oauth shadowing the token", ConnectorKind{SignIn: SignInOAuth, OAuth: endpoint, Settings: []ConnectorSetting{{Key: ConnectorAccessToken, Help: "h"}}}, false},
		{"interactive with its function", ConnectorKind{SignIn: SignInInteractive, Settings: secret, Interactive: interactive}, true},
		{"interactive without function", ConnectorKind{SignIn: SignInInteractive, Settings: secret}, false},
		{"keys with an endpoint", ConnectorKind{SignIn: SignInKeys, Settings: secret, OAuth: endpoint}, false},
		{"unknown sign in", ConnectorKind{SignIn: SignIn(9)}, false},
	}
	for _, tc := range cases {
		tc.kind.Name, tc.kind.Help = "kind", "h"
		connector := NewConnector(testFamily, []ConnectorKind{tc.kind},
			newTestBucket,
			NewOperation(readSpec(), streaming("")))
		err := connector.Validate()
		if tc.valid != (err == nil) || (err != nil && !errors.Is(err, ErrSignInMismatch)) {
			t.Errorf("%s: Validate = %v, want valid %v", tc.name, err, tc.valid)
		}
	}
}

func TestSubjectIsOneWhateverTheSpelling(t *testing.T) {
	connector := standardConnector()
	first, err := connector.Subject("put", map[string]string{"bucket": "assets", "key": "game/a.png/", "from": "out.png", "class": "cold"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := connector.Subject("put", map[string]string{"class": "cold", "from": "out.png", "key": "game/a.png", "bucket": "assets"})
	if err != nil {
		t.Fatal(err)
	}
	want := "bucket put assets game/a.png --from out.png --class cold"
	if strings.Join(first, " ") != want || strings.Join(second, " ") != want {
		t.Fatalf("Subject = %q and %q, want %q", first, second, want)
	}
	if _, err := connector.Subject("put", map[string]string{"bucket": "assets", "key": "../x"}); !errors.Is(err, ErrInvalidScopedPath) {
		t.Errorf("Subject with an escaping path: error = %v, want ErrInvalidScopedPath", err)
	}
	if _, err := connector.Subject("drop", nil); !errors.Is(err, ErrUnknownOperation) {
		t.Errorf("Subject of an undeclared operation: error = %v, want ErrUnknownOperation", err)
	}
}

type recordingSecrets struct {
	asked    []string
	replaced []string
}

func (r *recordingSecrets) Replace(_ context.Context, key string, _ ConnectorSecret) error {
	r.replaced = append(r.replaced, key)
	return nil
}

func (r *recordingSecrets) Secret(_ context.Context, key string) (ConnectorSecret, error) {
	r.asked = append(r.asked, key)
	return NewConnectorSecret("value-of-" + key)
}

func TestBuildLendsOnlyTheSecretsTheKindDeclares(t *testing.T) {
	source := &recordingSecrets{}
	lent := capturedSecrets(t, standardConnector(), source)
	if _, err := lent.Secret(context.Background(), "secret_access_key"); err != nil {
		t.Errorf("declared secret: %v", err)
	}
	for _, key := range []string{"access_key_id", "session_token", ConnectorAccessToken} {
		if _, err := lent.Secret(context.Background(), key); !errors.Is(err, ErrUndeclaredSecret) {
			t.Errorf("Secret(%q) = %v, want ErrUndeclaredSecret", key, err)
		}
	}
	if strings.Join(source.asked, ",") != "secret_access_key" {
		t.Fatalf("the host source was asked for %q, want only the declared secret", source.asked)
	}
}

func TestBuildLetsAnInstanceReplaceOnlyItsDeclaredSecrets(t *testing.T) {
	source := &recordingSecrets{}
	lent := capturedSecrets(t, standardConnector(), source)
	rotated, err := NewConnectorSecret("rotated")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := lent.Replace(ctx, "secret_access_key", rotated); err != nil {
		t.Errorf("declared secret: Replace = %v", err)
	}
	for _, key := range []string{"access_key_id", "session_token", ConnectorAccessToken} {
		if err := lent.Replace(ctx, key, rotated); !errors.Is(err, ErrUndeclaredSecret) {
			t.Errorf("Replace(%q) = %v, want ErrUndeclaredSecret", key, err)
		}
	}
	if err := lent.Replace(ctx, "secret_access_key", ConnectorSecret{}); !errors.Is(err, ErrInvalidConnectorSecret) {
		t.Errorf("Replace with the zero secret = %v, want ErrInvalidConnectorSecret", err)
	}
	if strings.Join(source.replaced, ",") != "secret_access_key" {
		t.Fatalf("the host store received %q, want only the declared secret", source.replaced)
	}
}

func TestBuildNeverLetsAnOAuthInstanceReplaceItsAccessToken(t *testing.T) {
	oauth := ConnectorKind{Name: "s3", Help: "h", SignIn: SignInOAuth, OAuth: OAuthEndpoint{
		AuthURL: "https://auth.example/a", TokenURL: "https://auth.example/t", ClientID: "id", PublicClientSecret: "public",
	}}
	connector := NewConnector(testFamily, []ConnectorKind{oauth}, newTestBucket, NewOperation(readSpec(), streaming("")))
	source := &recordingSecrets{}
	lent := capturedSecrets(t, connector, source)
	if _, err := lent.Secret(context.Background(), ConnectorAccessToken); err != nil {
		t.Errorf("Secret(access token) = %v", err)
	}
	rotated, err := NewConnectorSecret("rotated")
	if err != nil {
		t.Fatal(err)
	}
	if err := lent.Replace(context.Background(), ConnectorAccessToken, rotated); !errors.Is(err, ErrUndeclaredSecret) || len(source.replaced) > 0 {
		t.Fatalf("Replace(access token) = %v, reached %q, want ErrUndeclaredSecret and nothing stored", err, source.replaced)
	}
}

func TestValidateFamilyKeepsTheHostAndTheFirstConnector(t *testing.T) {
	reserved := []string{"session", "approve"}
	registered := []string{"drive"}
	cases := map[string]error{"bucket": nil, "session": ErrReservedFamily, "drive": ErrFamilyTaken, "Drive": ErrInvalidConnectorWord, "": ErrInvalidConnectorWord}
	for family, want := range cases {
		if err := ValidateFamily(family, reserved, registered); !errors.Is(err, want) || (want == nil && err != nil) {
			t.Errorf("ValidateFamily(%q) = %v, want %v", family, err, want)
		}
	}
}

func TestSubjectNeverReadsTwoLongValuesTheSame(t *testing.T) {
	connector := standardConnector()
	prefix := strings.Repeat("é", 250)
	subjects := make([]string, 0, 2)
	for _, ending := range []string{"a", "b"} {
		words, err := connector.Subject("put", map[string]string{"bucket": "assets", "key": "k", "class": prefix + ending})
		if err != nil {
			t.Fatal(err)
		}
		value := words[len(words)-1]
		if !strings.HasPrefix(value, strings.Repeat("é", 120)+"…sha256:") || len([]rune(value)) != 120+len([]rune("…sha256:"))+16 {
			t.Fatalf("long value reads %q, want 120 runes, …sha256: and 16 hex digits", value)
		}
		subjects = append(subjects, strings.Join(words, " "))
	}
	if subjects[0] == subjects[1] {
		t.Fatal("two long values differing at the end read the same")
	}
	short, err := connector.Subject("put", map[string]string{"bucket": "assets", "key": "k", "class": strings.Repeat("é", 200)})
	if err != nil || short[len(short)-1] != strings.Repeat("é", 200) {
		t.Fatalf("a value of 200 runes reads %q, %v, want it whole", short[len(short)-1], err)
	}
}

func TestRunEncodesDataOnceWithinItsCap(t *testing.T) {
	spec := readSpec()
	spec.Stream, spec.MaxBytes, spec.MaxDataBytes = false, 0, 16
	connector := testConnector(map[string]OperationSpec{"get": spec}, map[string]runFunc{"get": func(_ context.Context, _ *testBucket, call OperationCall) (OperationOutput, error) {
		text, _ := call.Value("text")
		return OperationOutput{Data: text}, nil
	}})
	instance := buildTest(t, connector, nil)
	ctx := context.Background()
	output, err := instance.Run(ctx, "get", OperationCall{Target: instance.Name(), Values: map[string]string{"text": "short"}})
	if raw, encoded := output.Data.(json.RawMessage); err != nil || !encoded || string(raw) != `"short"` {
		t.Fatalf("Run = %v, %v, want the JSON encoding of the data", output.Data, err)
	}
	output, err = instance.Run(ctx, "get", OperationCall{Target: instance.Name(), Values: map[string]string{"text": strings.Repeat("x", 15)}})
	if !errors.Is(err, ErrConnectorTooLarge) || output.Data != nil {
		t.Fatalf("data past its cap: Run = %v, %v, want ErrConnectorTooLarge and no data", output.Data, err)
	}
	spec.MaxDataBytes = -1
	if err := testConnector(map[string]OperationSpec{"get": spec}, map[string]runFunc{"get": streaming("")}).Validate(); !errors.Is(err, ErrInvalidDataCap) {
		t.Fatalf("negative data cap: Validate = %v, want ErrInvalidDataCap", err)
	}
}

func TestRunCapsDataAtOneMebibyteByDefault(t *testing.T) {
	spec := readSpec()
	spec.Stream, spec.MaxBytes = false, 0
	connector := testConnector(map[string]OperationSpec{"get": spec}, map[string]runFunc{"get": func(context.Context, *testBucket, OperationCall) (OperationOutput, error) {
		return OperationOutput{Data: strings.Repeat("x", DefaultMaxDataBytes)}, nil
	}})
	instance := buildTest(t, connector, nil)
	if _, err := instance.Run(context.Background(), "get", OperationCall{Target: instance.Name()}); !errors.Is(err, ErrConnectorTooLarge) {
		t.Fatalf("data past 1 MiB: Run = %v, want ErrConnectorTooLarge", err)
	}
}

func capturedSecrets(t *testing.T, connector *Connector, source ConnectorSecrets) ConnectorSecrets {
	t.Helper()
	var lent ConnectorSecrets
	capture := NewConnector(connector.Family(), connector.Kinds(),
		func(_ context.Context, _ ConnectorConfig, secrets ConnectorSecrets) (*testBucket, error) {
			lent = secrets
			return &testBucket{}, nil
		}, NewOperation(readSpec(), streaming("")))
	buildTest(t, capture, source)
	return lent
}

func TestBuildRefusesWhatItCannotBuild(t *testing.T) {
	connector := standardConnector()
	ctx := context.Background()
	if _, err := connector.Build(ctx, ConnectorConfig{Kind: "s3"}, nil); !errors.Is(err, ErrInvalidConnectorWord) {
		t.Errorf("zero instance: %v, want ErrInvalidConnectorWord", err)
	}
	if _, err := connector.Build(ctx, ConnectorConfig{Instance: testInstance(t), Kind: "gcs"}, nil); !errors.Is(err, ErrUnknownConnectorKind) {
		t.Errorf("unknown kind: %v, want ErrUnknownConnectorKind", err)
	}
	broken := testConnector(map[string]OperationSpec{"get": readSpec()}, nil)
	if _, err := broken.Build(ctx, ConnectorConfig{Instance: testInstance(t), Kind: "s3"}, nil); !errors.Is(err, ErrMissingRun) {
		t.Errorf("invalid declaration: %v, want ErrMissingRun", err)
	}
}

func TestRunRefusesACallItWasNotBuiltFor(t *testing.T) {
	instance := buildTest(t, standardConnector(), nil)
	other, err := ParseConnectorName("other")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	cases := []struct {
		name      string
		operation string
		call      OperationCall
		want      error
	}{
		{"undeclared operation", "drop", OperationCall{Target: instance.Name()}, ErrUnknownOperation},
		{"another target", "get", OperationCall{Target: other, MaxBytes: 8}, ErrWrongInstance},
		{"no cap", "get", OperationCall{Target: instance.Name()}, ErrConnectorTooLarge},
		{"cap above the declared one", "get", OperationCall{Target: instance.Name(), MaxBytes: 9}, ErrConnectorTooLarge},
	}
	for _, tc := range cases {
		if _, err := instance.Run(ctx, tc.operation, tc.call); !errors.Is(err, tc.want) {
			t.Errorf("%s: Run = %v, want %v", tc.name, err, tc.want)
		}
	}
}

type closeRecorder struct {
	io.Reader

	closed bool
}

func (c *closeRecorder) Close() error {
	c.closed = true
	return nil
}

func TestRunClosesAndRefusesAnUndeclaredStream(t *testing.T) {
	stream := &closeRecorder{Reader: strings.NewReader("data")}
	spec := writeSpec()
	connector := testConnector(map[string]OperationSpec{"put": spec}, map[string]runFunc{"put": func(context.Context, *testBucket, OperationCall) (OperationOutput, error) {
		return OperationOutput{Stream: stream}, nil
	}})
	output, err := buildTest(t, connector, nil).Run(context.Background(), "put", OperationCall{Target: testInstance(t), MaxBytes: 8})
	if !errors.Is(err, ErrUndeclaredStream) || output.Stream != nil || !stream.closed {
		t.Fatalf("Run = %v, %v, closed %v, want ErrUndeclaredStream with the stream closed", output.Stream, err, stream.closed)
	}
}

func TestRunBoundsTheStreamAndTheSourcesToTheCallCap(t *testing.T) {
	connector := testConnector(
		map[string]OperationSpec{"get": readSpec(), "put": writeSpec()},
		map[string]runFunc{"get": streaming("0123456789"), "put": func(_ context.Context, _ *testBucket, call OperationCall) (OperationOutput, error) {
			source, _ := call.Source("from")
			_, err := io.ReadAll(source)
			return OperationOutput{}, err
		}},
	)
	instance := buildTest(t, connector, nil)
	ctx := context.Background()
	output, err := instance.Run(ctx, "get", OperationCall{Target: instance.Name(), MaxBytes: 4})
	if err != nil {
		t.Fatal(err)
	}
	read, err := io.ReadAll(output.Stream)
	if string(read) != "0123" || !errors.Is(err, ErrConnectorTooLarge) {
		t.Errorf("stream past the call cap = %q, %v, want 4 bytes then ErrConnectorTooLarge", read, err)
	}
	call := OperationCall{Target: instance.Name(), MaxBytes: 8, Sources: map[string]io.Reader{"from": strings.NewReader("0123456789")}}
	if _, err := instance.Run(ctx, "put", call); !errors.Is(err, ErrConnectorTooLarge) {
		t.Errorf("source past the cap: Run = %v, want ErrConnectorTooLarge", err)
	}
	call.Sources["from"] = strings.NewReader("01234567")
	if _, err := instance.Run(ctx, "put", call); err != nil {
		t.Errorf("source at the cap: Run = %v, want nil", err)
	}
}

type blockingStream struct {
	closed chan struct{}
}

func (b *blockingStream) Read([]byte) (int, error) {
	<-b.closed
	return 0, io.ErrClosedPipe
}

func (b *blockingStream) Close() error {
	close(b.closed)
	return nil
}

func TestBoundStreamUnblocksAReadWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stream := BoundStream(ctx, &blockingStream{closed: make(chan struct{})}, 8)
	done := make(chan error, 1)
	go func() {
		_, err := stream.Read(make([]byte, 4))
		done <- err
	}()
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("Read after cancel = %v, want context.Canceled", err)
	}
	if err := stream.Close(); err != nil {
		t.Fatalf("Close after the context closed the stream: %v", err)
	}
}

func TestConnectorSecretNeverPrints(t *testing.T) {
	secret, err := NewConnectorSecret("s3cr3t-value")
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(struct {
		Secret ConnectorSecret `json:"secret"`
	}{secret})
	if err != nil {
		t.Fatal(err)
	}
	for _, shown := range []string{fmt.Sprintf("%v %+v %#v %s %q", secret, secret, secret, secret, secret), string(encoded)} {
		if strings.Contains(shown, "s3cr3t") {
			t.Errorf("secret printed: %s", shown)
		}
	}
	if secret.Reveal() != "s3cr3t-value" {
		t.Fatal("Reveal returns the secret")
	}
	for _, refused := range []string{"", "line\nbreak"} {
		if _, err := NewConnectorSecret(refused); !errors.Is(err, ErrInvalidConnectorSecret) {
			t.Errorf("NewConnectorSecret(%q) = %v, want ErrInvalidConnectorSecret", refused, err)
		}
	}
}
