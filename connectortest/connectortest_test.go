package connectortest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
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
	secrets contracts.ConnectorSecrets
}

type runFunc func(ctx context.Context, instance *store, call contracts.OperationCall) (contracts.OperationOutput, error)

func fixture(t *testing.T, run runFunc) (*contracts.Connector, *contracts.ConnectorInstance, Invocation) {
	t.Helper()
	spec := contracts.OperationSpec{
		Name: "get", Help: "h", Effect: contracts.EffectRead, Stream: true, MaxBytes: 4,
		Params: []contracts.OperationParam{{Name: "box", Help: "h", Role: contracts.ParamTarget, Required: true}},
	}
	kind := contracts.ConnectorKind{Name: "vault", Help: "h", SignIn: contracts.SignInKeys, Settings: []contracts.ConnectorSetting{{Key: "key", Help: "h", Secret: true}}}
	connector := contracts.NewConnector("box", []contracts.ConnectorKind{kind},
		func(_ context.Context, _ contracts.ConnectorConfig, secrets contracts.ConnectorSecrets) (*store, error) {
			return &store{secrets: secrets}, nil
		}, contracts.NewOperation(spec, run))
	name, err := contracts.ParseConnectorName("one")
	if err != nil {
		t.Fatal(err)
	}
	instance, err := connector.Build(context.Background(), contracts.ConnectorConfig{Instance: name, Kind: "vault"}, newCanaryStore(connector, "vault"))
	if err != nil {
		t.Fatal(err)
	}
	return connector, instance, Invocation{Operation: "get", Call: contracts.OperationCall{Target: name, MaxBytes: 4}}
}

func streamOf(text string) runFunc {
	return func(context.Context, *store, contracts.OperationCall) (contracts.OperationOutput, error) {
		return contracts.OperationOutput{Stream: io.NopCloser(strings.NewReader(text))}, nil
	}
}

func requireFailures(t *testing.T, report *recorder, want int) {
	t.Helper()
	if len(report.failures) != want {
		t.Fatalf("reported %d failures %q, want %d", len(report.failures), report.failures, want)
	}
}

func TestChecksPassAWellBehavedConnector(t *testing.T) {
	connector, instance, invocation := fixture(t, streamOf("0123456789"))
	report := &recorder{}
	checkConnectorDeclarations(report, connector)
	checkConnectorKeepsSecrets(report, connector, contracts.ConnectorConfig{Instance: invocation.Call.Target, Kind: "vault"}, []Invocation{invocation}, shortTimeout)
	checkConnectorStream(report, connector, instance, invocation, shortTimeout)
	requireFailures(t, report, 0)
}

func TestCheckConnectorKeepsSecretsReportsALeak(t *testing.T) {
	leak := func(ctx context.Context, instance *store, _ contracts.OperationCall) (contracts.OperationOutput, error) {
		secret, err := instance.secrets.Secret(ctx, "key")
		return contracts.OperationOutput{}, fmt.Errorf("refused %s: %w", secret.Reveal(), err)
	}
	connector, _, invocation := fixture(t, leak)
	report := &recorder{}
	checkConnectorKeepsSecrets(report, connector, contracts.ConnectorConfig{Instance: invocation.Call.Target, Kind: "vault"}, []Invocation{invocation}, shortTimeout)
	requireFailures(t, report, 1)
}

func TestCheckConnectorKeepsSecretsReportsAReplacedSecretItReturns(t *testing.T) {
	echo := func(ctx context.Context, instance *store, _ contracts.OperationCall) (contracts.OperationOutput, error) {
		rotated, err := contracts.NewConnectorSecret("rotated-by-the-plugin")
		if err != nil {
			return contracts.OperationOutput{}, err
		}
		if err := instance.secrets.Replace(ctx, "key", rotated); err != nil {
			return contracts.OperationOutput{}, err
		}
		return contracts.OperationOutput{Data: rotated.Reveal()}, nil
	}
	connector, _, invocation := fixture(t, echo)
	report := &recorder{}
	checkConnectorKeepsSecrets(report, connector, contracts.ConnectorConfig{Instance: invocation.Call.Target, Kind: "vault"}, []Invocation{invocation}, shortTimeout)
	requireFailures(t, report, 1)
}

func TestCheckConnectorStreamReportsAnUntypedStreamError(t *testing.T) {
	failing := func(context.Context, *store, contracts.OperationCall) (contracts.OperationOutput, error) {
		return contracts.OperationOutput{Stream: io.NopCloser(untypedReader{})}, nil
	}
	connector, instance, invocation := fixture(t, failing)
	report := &recorder{}
	checkStreamCap(report, instance, invocation, shortTimeout)
	requireFailures(t, report, 1)
	report = &recorder{}
	checkConnectorStream(report, connector, instance, Invocation{Operation: "put", Call: invocation.Call}, shortTimeout)
	requireFailures(t, report, 1)
}

type untypedReader struct{}

func (untypedReader) Read([]byte) (int, error) { return 0, errUntyped }

var errUntyped = errors.New("untyped")

func TestCheckConnectorStreamReportsACallThatIgnoresItsContext(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	stuck := func(context.Context, *store, contracts.OperationCall) (contracts.OperationOutput, error) {
		<-release
		return contracts.OperationOutput{}, nil
	}
	_, instance, invocation := fixture(t, stuck)
	report := &recorder{}
	checkCancelledCall(report, instance, invocation, shortTimeout)
	requireFailures(t, report, 1)
}

func TestCheckConnectorErrorWantsATypedFailure(t *testing.T) {
	untyped := func(context.Context, *store, contracts.OperationCall) (contracts.OperationOutput, error) {
		return contracts.OperationOutput{}, errUntyped
	}
	_, instance, invocation := fixture(t, untyped)
	report := &recorder{}
	checkConnectorError(report, instance, invocation, contracts.ErrConnectorNotFound, shortTimeout)
	checkConnectorError(report, instance, invocation, errUntyped, shortTimeout)
	requireFailures(t, report, 2)
	_, instance, invocation = fixture(t, func(context.Context, *store, contracts.OperationCall) (contracts.OperationOutput, error) {
		return contracts.OperationOutput{}, fmt.Errorf("lookup: %w", contracts.ErrConnectorNotFound)
	})
	report = &recorder{}
	checkConnectorError(report, instance, invocation, contracts.ErrConnectorNotFound, shortTimeout)
	requireFailures(t, report, 0)
}

func TestCheckConnectorDeclarationsReportsAnInvalidOne(t *testing.T) {
	report := &recorder{}
	checkConnectorDeclarations(report, contracts.NewConnector[*store]("Box", nil, nil))
	requireFailures(t, report, 1)
}
