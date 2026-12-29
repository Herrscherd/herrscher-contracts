package connector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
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
	return OperationSpec{Name: "get", Help: "h", Resource: contracts.ResourceConnection, Effect: contracts.EffectRead, Params: []OperationParam{targetParam(), pathParam("key", true)}, Stream: true, MaxBytes: 8}
}

func writeSpec() OperationSpec {
	return OperationSpec{
		Name: "put", Help: "h", Resource: contracts.ResourceConnection, Effect: contracts.EffectWrite, MaxBytes: 8,
		Params: []OperationParam{
			{Name: "from", Help: "h", Role: ParamLocalSource, Required: true},
			{Name: "class", Help: "h", Role: ParamValue},
			pathParam("key", true),
			targetParam(),
		},
	}
}

func keysKind() Kind {
	return Kind{Name: "s3", Help: "h", SignIn: SignInKeys, Settings: []Setting{
		{Key: "access_key_id", Help: "h", Required: true},
		{Key: "secret_access_key", Help: "h", Required: true, Secret: true},
	}}
}

func newTestBucket(context.Context, Config, Secrets) (*testBucket, error) {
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
	return New(testFamily, []Kind{keysKind()},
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

func buildTest(t *testing.T, connector *Connector, secrets Secrets) *Instance {
	t.Helper()
	instance, err := connector.Build(context.Background(), Config{Instance: testInstance(t), Kind: "s3"}, secrets)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return instance
}

func testInstance(t *testing.T) contracts.ConnectorName {
	t.Helper()
	name, err := contracts.ParseConnectorName("assets")
	if err != nil {
		t.Fatal(err)
	}
	return name
}

func keyedCall(t *testing.T, maxBytes int64) OperationCall {
	t.Helper()
	key, err := ParseScopedPath("game/a.png")
	if err != nil {
		t.Fatal(err)
	}
	return OperationCall{Target: testInstance(t), Paths: map[string]ScopedPath{"key": key}, MaxBytes: maxBytes}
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
		{"operation name", withSpec(func(s *OperationSpec) { s.Name = "Put" }), "", contracts.ErrInvalidConnectorWord},
		{"operation named like a host verb", withSpec(func(s *OperationSpec) { s.Name = "grant" }), "", ErrReservedOperation},
		{"operation help", withSpec(func(s *OperationSpec) { s.Help = "" }), "", ErrMissingHelp},
		{"zero effect", withSpec(func(s *OperationSpec) { s.Effect = 0 }), "", contracts.ErrUnknownEffect},
		{"no resource", withSpec(func(s *OperationSpec) { s.Resource = "" }), "", ErrMissingResource},
		{"effect beyond the set", withSpec(func(s *OperationSpec) { s.Effect = contracts.EffectAdmin + 1 }), "", contracts.ErrUnknownEffect},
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
		{"read sending a local file", withSpec(func(s *OperationSpec) { s.Effect = contracts.EffectRead }), "", ErrReadWithLocalSource},
		{"cap above its ceiling", withSpec(func(s *OperationSpec) { s.MaxBytes = MaxOperationBytes + 1 }), "", ErrSizeCapTooLarge},
		{"data cap above its ceiling", withSpec(func(s *OperationSpec) { s.MaxDataBytes = MaxOperationDataBytes + 1 }), "", ErrSizeCapTooLarge},
		{"proposable read", withSpec(func(s *OperationSpec) { s.Proposable = true; s.Effect = contracts.EffectRead }), "", ErrProposableEffect},
		{"required param kept for the operator", withSpec(func(s *OperationSpec) {
			s.Params[1].Required, s.Params[1].OperatorOnly = true, true
		}), "class", ErrOperatorOnlyParam},
		{"local source kept for the operator", withSpec(func(s *OperationSpec) { s.Params[0].Required, s.Params[0].OperatorOnly = false, true }), "from", ErrOperatorOnlyParam},
		{"occupation bound that is a local source", withSpec(func(s *OperationSpec) { s.Occupations = &OccupationWindow{From: "from", To: "class"} }), "", ErrOccupationWindow},
		{"occupation bound not declared", withSpec(func(s *OperationSpec) { s.Occupations = &OccupationWindow{From: "class", To: "until"} }), "", ErrOccupationWindow},
	}
	for _, tc := range cases {
		err := testConnector(tc.specs, map[string]runFunc{"get": streaming(""), "put": streaming("")}).Validate()
		declaration, located := errors.AsType[*DeclarationError](err)
		if !errors.Is(err, tc.want) || !located || declaration.Param != tc.param {
			t.Errorf("%s: Validate = %v, want %v on param %q", tc.name, err, tc.want, tc.param)
		}
	}
}

func TestValidateAcceptsAnOptionalValueKeptForTheOperator(t *testing.T) {
	spec := writeSpec()
	spec.Params = append(spec.Params, OperationParam{Name: "author", Help: "h", Role: ParamValue, OperatorOnly: true})
	if err := testConnector(map[string]OperationSpec{"put": spec}, map[string]runFunc{"put": streaming("")}).Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestValidateAcceptsAProposableWriteWithAnOccupationWindow(t *testing.T) {
	spec := writeSpec()
	spec.Proposable = true
	spec.Params = append(
		spec.Params,
		OperationParam{Name: "start", Help: "h", Role: ParamValue},
		OperationParam{Name: "end", Help: "h", Role: ParamValue},
	)
	spec.Occupations = &OccupationWindow{From: "start", To: "end"}
	if err := testConnector(map[string]OperationSpec{"put": spec}, map[string]runFunc{"put": streaming("")}).Validate(); err != nil {
		t.Fatalf("a proposable write with an occupation window: Validate = %v", err)
	}
}

func TestASendNeedsNoScopedPath(t *testing.T) {
	spec := OperationSpec{
		Name: "put", Help: "h", Resource: contracts.ResourceConnection, Effect: contracts.EffectSend,
		Params: []OperationParam{{Name: "class", Help: "h", Role: ParamValue}, targetParam()},
	}
	if contracts.EffectSend.String() != "send" {
		t.Errorf("EffectSend renders as %q, want send", contracts.EffectSend.String())
	}
	if err := testConnector(map[string]OperationSpec{"put": spec}, map[string]runFunc{"put": streaming("")}).Validate(); err != nil {
		t.Fatalf("a send without a scoped path: Validate = %v", err)
	}
}

func TestValidateRefusesAnUnboundOperationAndADuplicate(t *testing.T) {
	unbound := testConnector(map[string]OperationSpec{"get": readSpec()}, nil)
	if err := unbound.Validate(); !errors.Is(err, ErrMissingRun) {
		t.Errorf("unbound operation: Validate = %v, want ErrMissingRun", err)
	}
	duplicate := New(testFamily, []Kind{keysKind()},
		newTestBucket,
		NewOperation(readSpec(), streaming("")), NewOperation(readSpec(), streaming("")))
	if err := duplicate.Validate(); !errors.Is(err, ErrDuplicateDeclaration) {
		t.Errorf("duplicate operation: Validate = %v, want ErrDuplicateDeclaration", err)
	}
	var factory Factory[*testBucket]
	if err := New(testFamily, []Kind{keysKind()}, factory).Validate(); !errors.Is(err, ErrMissingRun) {
		t.Errorf("nil factory: Validate = %v, want ErrMissingRun", err)
	}
}

func TestValidateMatchesEachSignInWithItsSettings(t *testing.T) {
	secret := []Setting{{Key: "token", Help: "h", Secret: true}}
	plain := []Setting{{Key: "region", Help: "h"}}
	endpoint := OAuthEndpoint{AuthURL: "https://auth.example/a", TokenURL: "https://auth.example/t", ClientID: "id"}
	withRevocation := endpoint
	withRevocation.RevocationURL = "https://auth.example/revoke"
	revocationOver := func(raw string) OAuthEndpoint {
		revoked := endpoint
		revoked.RevocationURL = raw
		return revoked
	}
	clientSetting := OAuthEndpoint{AuthURL: endpoint.AuthURL, TokenURL: endpoint.TokenURL, ClientIDSetting: "client_id"}
	withBoth := clientSetting
	withBoth.ClientID = "id"
	requiredClient := []Setting{{Key: "client_id", Help: "h", Required: true}}
	optionalClient := []Setting{{Key: "client_id", Help: "h"}}
	secretClient := []Setting{{Key: "client_id", Help: "h", Required: true, Secret: true}}
	interactive := func(context.Context, SignInRun) (Grant, error) {
		return Grant{}, nil
	}
	cases := []struct {
		name  string
		kind  Kind
		valid bool
	}{
		{"none without secret", Kind{SignIn: SignInNone, Settings: plain}, true},
		{"none with a secret", Kind{SignIn: SignInNone, Settings: secret}, false},
		{"keys with a secret", Kind{SignIn: SignInKeys, Settings: secret}, true},
		{"keys without secret", Kind{SignIn: SignInKeys, Settings: plain}, false},
		{"oauth with its endpoint", Kind{SignIn: SignInOAuth, OAuth: endpoint}, true},
		{"oauth with a revocation endpoint", Kind{SignIn: SignInOAuth, OAuth: withRevocation}, true},
		{"oauth with a revocation endpoint over http", Kind{SignIn: SignInOAuth, OAuth: revocationOver("http://auth.example/revoke")}, false},
		{"oauth with a revocation endpoint without host", Kind{SignIn: SignInOAuth, OAuth: revocationOver("https:///revoke")}, false},
		{"revocation endpoint without oauth", Kind{SignIn: SignInKeys, Settings: secret, OAuth: OAuthEndpoint{RevocationURL: "https://auth.example/revoke"}}, false},
		{"oauth over http", Kind{SignIn: SignInOAuth, OAuth: OAuthEndpoint{AuthURL: "http://a.example", TokenURL: endpoint.TokenURL, ClientID: "id"}}, false},
		{"oauth without client", Kind{SignIn: SignInOAuth, OAuth: OAuthEndpoint{AuthURL: endpoint.AuthURL, TokenURL: endpoint.TokenURL}}, false},
		{"oauth with a client id setting", Kind{SignIn: SignInOAuth, Settings: requiredClient, OAuth: clientSetting}, true},
		{"oauth with the client id and its setting", Kind{SignIn: SignInOAuth, Settings: requiredClient, OAuth: withBoth}, false},
		{"oauth with no client at all", Kind{SignIn: SignInOAuth, OAuth: OAuthEndpoint{AuthURL: endpoint.AuthURL, TokenURL: endpoint.TokenURL}}, false},
		{"oauth with an unknown client id setting", Kind{SignIn: SignInOAuth, Settings: plain, OAuth: clientSetting}, false},
		{"oauth with a client id setting not required", Kind{SignIn: SignInOAuth, Settings: optionalClient, OAuth: clientSetting}, false},
		{"oauth with a secret client id setting", Kind{SignIn: SignInOAuth, Settings: secretClient, OAuth: clientSetting}, false},
		{"oauth shadowing the token", Kind{SignIn: SignInOAuth, OAuth: endpoint, Settings: []Setting{{Key: AccessToken, Help: "h"}}}, false},
		{"interactive with its function", Kind{SignIn: SignInInteractive, Settings: secret, Interactive: interactive}, true},
		{"interactive without function", Kind{SignIn: SignInInteractive, Settings: secret}, false},
		{"interactive keeping its own credential", Kind{SignIn: SignInInteractive, Settings: plain, Interactive: interactive}, true},
		{"interactive with a sign in only secret", Kind{SignIn: SignInInteractive, Settings: []Setting{{Key: "password", Help: "h", Secret: true, SignInOnly: true}}, Interactive: interactive}, true},
		{"sign in only that is no secret", Kind{SignIn: SignInInteractive, Settings: []Setting{{Key: "password", Help: "h", SignInOnly: true}}, Interactive: interactive}, false},
		{"keys with a sign in only secret", Kind{SignIn: SignInKeys, Settings: []Setting{{Key: "password", Help: "h", Secret: true, SignInOnly: true}}}, false},
		{"linked interactive", Kind{SignIn: SignInInteractive, Settings: plain, Interactive: interactive, Linked: true}, true},
		{"linked with a secret to ask", Kind{SignIn: SignInInteractive, Settings: secret, Interactive: interactive, Linked: true}, false},
		{"linked keys", Kind{SignIn: SignInKeys, Settings: secret, Linked: true}, false},
		{"keys with an endpoint", Kind{SignIn: SignInKeys, Settings: secret, OAuth: endpoint}, false},
		{"unknown sign in", Kind{SignIn: SignIn(9)}, false},
	}
	for _, tc := range cases {
		tc.kind.Name, tc.kind.Help = "kind", "h"
		connector := New(testFamily, []Kind{tc.kind},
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

func (r *recordingSecrets) Replace(_ context.Context, key string, _ Secret) error {
	r.replaced = append(r.replaced, key)
	return nil
}

func (r *recordingSecrets) Secret(_ context.Context, key string) (Secret, error) {
	r.asked = append(r.asked, key)
	return NewSecret("value-of-" + key)
}

func TestBuildLendsOnlyTheSecretsTheKindDeclares(t *testing.T) {
	source := &recordingSecrets{}
	lent := capturedSecrets(t, standardConnector(), source)
	if _, err := lent.Secret(context.Background(), "secret_access_key"); err != nil {
		t.Errorf("declared secret: %v", err)
	}
	for _, key := range []string{"access_key_id", "session_token", AccessToken} {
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
	rotated, err := NewSecret("rotated")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := lent.Replace(ctx, "secret_access_key", rotated); err != nil {
		t.Errorf("declared secret: Replace = %v", err)
	}
	for _, key := range []string{"access_key_id", "session_token", AccessToken} {
		if err := lent.Replace(ctx, key, rotated); !errors.Is(err, ErrUndeclaredSecret) {
			t.Errorf("Replace(%q) = %v, want ErrUndeclaredSecret", key, err)
		}
	}
	if err := lent.Replace(ctx, "secret_access_key", Secret{}); !errors.Is(err, ErrInvalidSecret) {
		t.Errorf("Replace with the zero secret = %v, want ErrInvalidSecret", err)
	}
	if strings.Join(source.replaced, ",") != "secret_access_key" {
		t.Fatalf("the host store received %q, want only the declared secret", source.replaced)
	}
}

func TestBuildNeverLetsAnOAuthInstanceReplaceItsAccessToken(t *testing.T) {
	oauth := Kind{Name: "s3", Help: "h", SignIn: SignInOAuth, OAuth: OAuthEndpoint{
		AuthURL: "https://auth.example/a", TokenURL: "https://auth.example/t", ClientID: "id", PublicClientSecret: "public",
	}}
	connector := New(testFamily, []Kind{oauth}, newTestBucket, NewOperation(readSpec(), streaming("")))
	source := &recordingSecrets{}
	lent := capturedSecrets(t, connector, source)
	if _, err := lent.Secret(context.Background(), AccessToken); err != nil {
		t.Errorf("Secret(access token) = %v", err)
	}
	rotated, err := NewSecret("rotated")
	if err != nil {
		t.Fatal(err)
	}
	if err := lent.Replace(context.Background(), AccessToken, rotated); !errors.Is(err, ErrUndeclaredSecret) || len(source.replaced) > 0 {
		t.Fatalf("Replace(access token) = %v, reached %q, want ErrUndeclaredSecret and nothing stored", err, source.replaced)
	}
}

func TestValidateFamilyKeepsTheHostAndTheFirstConnector(t *testing.T) {
	reserved := []string{"session", "approve"}
	registered := []string{"drive"}
	cases := map[string]error{"bucket": nil, "session": ErrReservedFamily, "drive": ErrFamilyTaken, "Drive": contracts.ErrInvalidConnectorWord, "": contracts.ErrInvalidConnectorWord}
	for family, want := range cases {
		if err := ValidateFamily(family, reserved, registered); !errors.Is(err, want) || (want == nil && err != nil) {
			t.Errorf("ValidateFamily(%q) = %v, want %v", family, err, want)
		}
	}
}

func classOf(t *testing.T, class string) string {
	t.Helper()
	words, err := standardConnector().Subject("put", map[string]string{"bucket": "assets", "key": "k", "class": class})
	if err != nil {
		t.Fatal(err)
	}
	return words[len(words)-1]
}

func TestSubjectNeverReadsTwoValuesTheSame(t *testing.T) {
	prefix := strings.Repeat("é", 250)
	first, second := classOf(t, prefix+"a"), classOf(t, prefix+"b")
	if first == second {
		t.Fatal("two long values differing at the end read the same")
	}
	if !strings.HasPrefix(first, strings.Repeat("é", 120)+"…sha256:") || len([]rune(first)) != 120+len([]rune("…sha256:"))+16 {
		t.Fatalf("long value reads %q, want 120 runes, …sha256: and 16 hex digits", first)
	}
	if forged := classOf(t, first); forged == first {
		t.Fatalf("the literal %q reads as the digest form of another value", first)
	}
	if marked := classOf(t, "a…sha256:0123456789abcdef"); !strings.HasPrefix(marked, "a…sha256:0123456789abcdef…sha256:") {
		t.Fatalf("a short value holding the mark reads %q, want its digest form", marked)
	}
	if whole := strings.Repeat("é", 119); classOf(t, whole) != whole {
		t.Fatal("a value of 119 runes without the mark reads whole")
	}
	if atLimit := strings.Repeat("é", 120); classOf(t, atLimit) == atLimit {
		t.Fatal("a value of 120 runes reads in its digest form")
	}
}

func TestRunEncodesDataOnceWithinItsCap(t *testing.T) {
	spec := readSpec()
	spec.Stream, spec.MaxBytes, spec.MaxDataBytes = false, 0, 16
	spec.Params = append(spec.Params, OperationParam{Name: "text", Help: "h", Role: ParamValue})
	connector := testConnector(map[string]OperationSpec{"get": spec}, map[string]runFunc{"get": func(_ context.Context, _ *testBucket, call OperationCall) (OperationOutput, error) {
		text, _ := call.Value("text")
		return OperationOutput{Data: text}, nil
	}})
	instance := buildTest(t, connector, nil)
	ctx := context.Background()
	call := keyedCall(t, 0)
	call.Values = map[string]string{"text": "short"}
	output, err := instance.Run(ctx, "get", call)
	if raw, encoded := output.Data.(json.RawMessage); err != nil || !encoded || string(raw) != `"short"` {
		t.Fatalf("Run = %v, %v, want the JSON encoding of the data", output.Data, err)
	}
	call.Values = map[string]string{"text": strings.Repeat("x", 15)}
	output, err = instance.Run(ctx, "get", call)
	if !errors.Is(err, ErrTooLarge) || output.Data != nil {
		t.Fatalf("data past its cap: Run = %v, %v, want ErrTooLarge and no data", output.Data, err)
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
	if _, err := instance.Run(context.Background(), "get", keyedCall(t, 0)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("data past 1 MiB: Run = %v, want ErrTooLarge", err)
	}
}

func capturedSecrets(t *testing.T, connector *Connector, source Secrets) Secrets {
	t.Helper()
	var lent Secrets
	capture := New(connector.Family(), connector.Kinds(),
		func(_ context.Context, _ Config, secrets Secrets) (*testBucket, error) {
			lent = secrets
			return &testBucket{}, nil
		}, NewOperation(readSpec(), streaming("")))
	buildTest(t, capture, source)
	return lent
}

func TestBuildRefusesWhatItCannotBuild(t *testing.T) {
	connector := standardConnector()
	ctx := context.Background()
	if _, err := connector.Build(ctx, Config{Kind: "s3"}, nil); !errors.Is(err, contracts.ErrInvalidConnectorWord) {
		t.Errorf("zero instance: %v, want ErrInvalidConnectorWord", err)
	}
	if _, err := connector.Build(ctx, Config{Instance: testInstance(t), Kind: "gcs"}, nil); !errors.Is(err, ErrUnknownKind) {
		t.Errorf("unknown kind: %v, want ErrUnknownKind", err)
	}
	broken := testConnector(map[string]OperationSpec{"get": readSpec()}, nil)
	if _, err := broken.Build(ctx, Config{Instance: testInstance(t), Kind: "s3"}, nil); !errors.Is(err, ErrMissingRun) {
		t.Errorf("invalid declaration: %v, want ErrMissingRun", err)
	}
}

func TestRunRefusesACallItWasNotBuiltFor(t *testing.T) {
	instance := buildTest(t, standardConnector(), nil)
	keyed := keyedCall(t, 8)
	other, err := contracts.ParseConnectorName("other")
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
		{"another target", "get", OperationCall{Target: other, Paths: keyed.Paths, MaxBytes: 8}, ErrWrongInstance},
		{"no cap", "get", OperationCall{Target: instance.Name(), Paths: keyed.Paths}, ErrTooLarge},
		{"cap above the declared one", "get", OperationCall{Target: instance.Name(), Paths: keyed.Paths, MaxBytes: 9}, ErrTooLarge},
		{"required path missing", "get", OperationCall{Target: instance.Name(), MaxBytes: 8}, ErrMissingParam},
		{"required path at the root", "get", OperationCall{Target: instance.Name(), Paths: map[string]ScopedPath{"key": {}}, MaxBytes: 8}, ErrMissingParam},
		{"required source missing", "put", keyed, ErrMissingParam},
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
	call := keyedCall(t, 8)
	call.Sources = map[string]io.Reader{"from": strings.NewReader("data")}
	output, err := buildTest(t, connector, nil).Run(context.Background(), "put", call)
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
	output, err := instance.Run(ctx, "get", keyedCall(t, 4))
	if err != nil {
		t.Fatal(err)
	}
	read, err := io.ReadAll(output.Stream)
	if string(read) != "0123" || !errors.Is(err, ErrTooLarge) {
		t.Errorf("stream past the call cap = %q, %v, want 4 bytes then ErrTooLarge", read, err)
	}
	call := keyedCall(t, 4)
	call.Sources = map[string]io.Reader{"from": strings.NewReader("01234")}
	if _, err := instance.Run(ctx, "put", call); !errors.Is(err, ErrTooLarge) {
		t.Errorf("source past the call cap, within the declared one: Run = %v, want ErrTooLarge", err)
	}
	call.Sources["from"] = strings.NewReader("0123")
	if _, err := instance.Run(ctx, "put", call); err != nil {
		t.Errorf("source at the call cap: Run = %v, want nil", err)
	}
}

func TestRunHandsThePluginOnlyWhatTheOperationDeclares(t *testing.T) {
	var seen OperationCall
	connector := testConnector(map[string]OperationSpec{"put": writeSpec()}, map[string]runFunc{"put": func(_ context.Context, _ *testBucket, call OperationCall) (OperationOutput, error) {
		seen = call
		return OperationOutput{}, nil
	}})
	call := keyedCall(t, 8)
	call.Paths["to"] = ScopedPath{clean: "home/.ssh/id_ed25519"}
	call.Values = map[string]string{"class": "cold", "to": "/home/user/.ssh/id_ed25519", "key": "other"}
	call.Sources = map[string]io.Reader{"from": strings.NewReader("data"), "extra": strings.NewReader("x")}
	call.SourceSizes = map[string]int64{"from": 4, "extra": 1}
	if _, err := buildTest(t, connector, nil).Run(context.Background(), "put", call); err != nil {
		t.Fatal(err)
	}
	if len(seen.Paths) != 1 || seen.Path("key").String() != "game/a.png" {
		t.Errorf("plugin saw paths %v, want only key", seen.Paths)
	}
	if len(seen.Values) != 1 || seen.Values["class"] != "cold" {
		t.Errorf("plugin saw values %v, want only class", seen.Values)
	}
	if _, extra := seen.Source("extra"); extra || len(seen.Sources) != 1 {
		t.Errorf("plugin saw sources %v, want only from", seen.Sources)
	}
	if size, sized := seen.SourceSize("from"); !sized || size != 4 || len(seen.SourceSizes) != 1 {
		t.Errorf("plugin saw source sizes %v, want only from at 4", seen.SourceSizes)
	}
}

func TestRunHandsOccupationsOnlyToAnOperationThatDeclaresAWindow(t *testing.T) {
	declared := writeSpec()
	declared.Params = append(
		declared.Params,
		OperationParam{Name: "start", Help: "h", Role: ParamValue},
		OperationParam{Name: "end", Help: "h", Role: ParamValue},
	)
	declared.Occupations = &OccupationWindow{From: "start", To: "end"}
	cases := map[string]struct {
		spec     OperationSpec
		occupied int
		capped   bool
	}{
		"a declared window": {declared, 1, true},
		"no window":         {writeSpec(), 0, false},
	}
	for name, tc := range cases {
		var seen OperationCall
		connector := testConnector(map[string]OperationSpec{"put": tc.spec}, map[string]runFunc{"put": func(_ context.Context, _ *testBucket, call OperationCall) (OperationOutput, error) {
			seen = call
			return OperationOutput{}, nil
		}})
		call := keyedCall(t, 8)
		call.Values = map[string]string{"class": "cold", "start": "2026-12-07T09:00:00Z", "end": "2026-12-07T10:00:00Z"}
		call.Sources = map[string]io.Reader{"from": strings.NewReader("data")}
		call.SourceSizes = map[string]int64{"from": 4}
		call.Occupations = []Occupation{{Start: time.Date(2026, time.December, 7, 9, 30, 0, 0, time.UTC), Title: "t", Origin: OccupationOriginSchedule}}
		call.OccupationsCapped = true
		if _, err := buildTest(t, connector, nil).Run(context.Background(), "put", call); err != nil {
			t.Fatalf("%s: Run = %v", name, err)
		}
		if len(seen.Occupations) != tc.occupied || seen.OccupationsCapped != tc.capped {
			t.Errorf("%s: plugin saw %d occupations capped %v, want %d capped %v", name, len(seen.Occupations), seen.OccupationsCapped, tc.occupied, tc.capped)
		}
	}
}

func TestRunHandsThePluginAnNFDPathByteForByte(t *testing.T) {
	var seen string
	connector := testConnector(map[string]OperationSpec{"get": readSpec()}, map[string]runFunc{"get": func(_ context.Context, _ *testBucket, call OperationCall) (OperationOutput, error) {
		seen = call.Path("key").String()
		return OperationOutput{}, nil
	}})
	decomposed := "photos/cafe\u0301.jpg"
	key, err := ParseScopedPath(decomposed)
	if err != nil {
		t.Fatal(err)
	}
	call := OperationCall{Target: testInstance(t), Paths: map[string]ScopedPath{"key": key}, MaxBytes: 8}
	if _, err := buildTest(t, connector, nil).Run(context.Background(), "get", call); err != nil {
		t.Fatal(err)
	}
	if seen != decomposed {
		t.Fatalf("plugin saw %q, want the NFD bytes %q", seen, decomposed)
	}
}

func TestRunReturnsNothingButTheErrorWhenTheOperationFails(t *testing.T) {
	stream := &closeRecorder{Reader: strings.NewReader("data")}
	connector := testConnector(map[string]OperationSpec{"get": readSpec()}, map[string]runFunc{"get": func(context.Context, *testBucket, OperationCall) (OperationOutput, error) {
		return OperationOutput{Data: strings.Repeat("x", 4<<20), Stream: stream}, ErrNotFound
	}})
	output, err := buildTest(t, connector, nil).Run(context.Background(), "get", keyedCall(t, 8))
	if !errors.Is(err, ErrNotFound) || output.Data != nil || output.Stream != nil || !stream.closed {
		t.Fatalf("Run = data %d bytes, stream %v, %v, closed %v, want only the error and the stream closed", len(fmt.Sprint(output.Data)), output.Stream, err, stream.closed)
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
	secret, err := NewSecret("s3cr3t-value")
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(struct {
		Secret Secret `json:"secret"`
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
		if _, err := NewSecret(refused); !errors.Is(err, ErrInvalidSecret) {
			t.Errorf("NewSecret(%q) = %v, want ErrInvalidSecret", refused, err)
		}
	}
}
