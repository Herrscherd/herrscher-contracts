// Package connectortest holds the checks a connector plugin's tests run
// against its [contracts.Connector]. It is test support: import it from
// _test.go files only. Like forgetest, it departs from the rule that every
// goroutine is joined by its owner: a call that outlives its deadline and
// ignores its context cannot be stopped from Go, so the check reports it and
// leaves its goroutine running rather than block the whole test binary.
package connectortest

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const callTimeout = 10 * time.Second

const canaryPrefix = "zq8Vk2wXr7Lm-canary-"

type reporter interface {
	Helper()
	Errorf(format string, args ...any)
}

// Invocation is one call a check runs: the name of the operation and the call
// the host would hand it.
type Invocation struct {
	Operation string
	Call      contracts.OperationCall
}

// CheckConnectorDeclarations fails the test unless connector passes
// [contracts.Connector.Validate]: unique names, known effects and roles,
// exactly one required target per operation, a required scoped path for every
// write, a size cap exactly where a stream or a local source needs one, and a
// sign in that matches the settings of each kind.
func CheckConnectorDeclarations(tb testing.TB, connector *contracts.Connector) {
	tb.Helper()
	checkConnectorDeclarations(tb, connector)
}

func checkConnectorDeclarations(report reporter, connector *contracts.Connector) {
	report.Helper()
	if err := connector.Validate(); err != nil {
		report.Errorf("Validate: %v", err)
	}
}

// CheckConnectorKeepsSecrets builds an instance of connector from config with
// a distinct canary for every secret its kind declares, runs invocations in
// order on it, and fails the test when a canary, or a secret the plugin wrote
// back through Replace, appears as is, in base64 or in hex in the data, the
// stream or the error of any call. It also fails when the build fails, when
// invocations is empty, when the kind declares no secret, and when neither the
// build nor any call read a declared secret, since the check would then prove
// nothing. A replaced secret is what later calls read. A call may fail: only
// what it returns is checked. Each call gets ten seconds.
func CheckConnectorKeepsSecrets(tb testing.TB, connector *contracts.Connector, config contracts.ConnectorConfig, invocations ...Invocation) {
	tb.Helper()
	checkConnectorKeepsSecrets(tb, connector, config, invocations, callTimeout)
}

func checkConnectorKeepsSecrets(report reporter, connector *contracts.Connector, config contracts.ConnectorConfig, invocations []Invocation, timeout time.Duration) {
	report.Helper()
	if len(invocations) == 0 {
		report.Errorf("no invocation to run: the check would prove nothing")
		return
	}
	if !declaresSecret(connector, config.Kind) {
		report.Errorf("kind %q declares no secret: run the check on a kind that has one", config.Kind)
		return
	}
	store := &canaryStore{replaced: make(map[string]contracts.ConnectorSecret)}
	instance, err := connector.Build(context.Background(), config, store)
	if err != nil {
		report.Errorf("Build with canary secrets: %v", err)
		return
	}
	defer closeInstance(report, instance)
	for index := range invocations {
		invocation := &invocations[index]
		seen, err := withDeadline(timeout, func(ctx context.Context) (string, error) {
			output, runErr := instance.Run(ctx, invocation.Operation, invocation.Call)
			return everythingReturned(output, runErr), nil
		})
		if err != nil {
			report.Errorf("%s: %v", invocation.Operation, err)
			continue
		}
		if store.leaked(seen) {
			report.Errorf("%s returned a secret in its data, stream or error", invocation.Operation)
		}
	}
	if !store.wasRead() {
		report.Errorf("no declared secret was read: the check would prove nothing")
	}
}

func declaresSecret(connector *contracts.Connector, kindName string) bool {
	kinds := connector.Kinds()
	for index := range kinds {
		if kinds[index].Name != kindName {
			continue
		}
		if kinds[index].SignIn == contracts.SignInOAuth {
			return true
		}
		for _, setting := range kinds[index].Settings {
			if setting.Secret {
				return true
			}
		}
	}
	return false
}

func everythingReturned(output contracts.OperationOutput, runErr error) string {
	seen := []string{fmt.Sprint(runErr)}
	if output.Data != nil {
		seen = append(seen, fmt.Sprintf("%v %+v %#v", output.Data, output.Data, output.Data))
		if encoded, err := json.Marshal(output.Data); err == nil {
			seen = append(seen, string(encoded))
		}
	}
	if output.Stream != nil {
		streamed, err := io.ReadAll(output.Stream)
		seen = append(seen, string(streamed), fmt.Sprint(errors.Join(err, output.Stream.Close())))
	}
	return strings.Join(seen, "\n")
}

type canaryStore struct {
	mu       sync.Mutex
	lent     []string
	replaced map[string]contracts.ConnectorSecret
}

func (c *canaryStore) Secret(_ context.Context, key string) (contracts.ConnectorSecret, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if secret, replaced := c.replaced[key]; replaced {
		c.lent = append(c.lent, secret.Reveal())
		return secret, nil
	}
	c.lent = append(c.lent, canaryPrefix+key)
	return contracts.NewConnectorSecret(canaryPrefix + key)
}

func (c *canaryStore) Replace(_ context.Context, key string, secret contracts.ConnectorSecret) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.replaced[key] = secret
	return nil
}

func (c *canaryStore) wasRead() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.lent) > 0
}

func (c *canaryStore) leaked(seen string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	values := slices.Clone(c.lent)
	for _, secret := range c.replaced {
		values = append(values, secret.Reveal())
	}
	for _, value := range values {
		for _, form := range encodedForms(value) {
			if strings.Contains(seen, form) {
				return true
			}
		}
	}
	return false
}

func encodedForms(value string) []string {
	raw := []byte(value)
	return []string{
		value,
		base64.StdEncoding.EncodeToString(raw), base64.RawStdEncoding.EncodeToString(raw),
		base64.URLEncoding.EncodeToString(raw), base64.RawURLEncoding.EncodeToString(raw),
		hex.EncodeToString(raw), strings.ToUpper(hex.EncodeToString(raw)),
	}
}

// CheckConnectorStreamUnblocks calls run, the function a plugin binds to a
// streaming operation, directly on instance with call, so the stream it
// returns is the plugin's own and not the host's bound. It starts a Read on
// that stream, then cancels the context of the call and closes the stream,
// and fails the test unless the Read returns within ten seconds. The host
// relies on this to stop a stream: a plugin whose Close leaves a Read blocked
// fails it. It fails as well when run returns an error or no stream.
func CheckConnectorStreamUnblocks[Instance any](tb testing.TB, run func(ctx context.Context, instance Instance, call contracts.OperationCall) (contracts.OperationOutput, error), instance Instance, call contracts.OperationCall) {
	tb.Helper()
	checkConnectorStreamUnblocks(tb, run, instance, call, callTimeout)
}

func checkConnectorStreamUnblocks[Instance any](report reporter, run func(ctx context.Context, instance Instance, call contracts.OperationCall) (contracts.OperationOutput, error), instance Instance, call contracts.OperationCall, timeout time.Duration) {
	report.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	output, err := withDeadline(timeout, func(context.Context) (contracts.OperationOutput, error) {
		return run(ctx, instance, call)
	})
	if err != nil || output.Stream == nil {
		report.Errorf("run: stream %v, error %v, want a stream", output.Stream, err)
		return
	}
	reading := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		close(reading)
		buffer := make([]byte, readChunk)
		for {
			if _, readErr := output.Stream.Read(buffer); readErr != nil {
				return
			}
		}
	}()
	<-reading
	cancel()
	closeErr := output.Stream.Close()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	select {
	case <-finished:
	case <-deadline.C:
		report.Errorf("a Read still blocked %v after the context was cancelled and Close returned %v", timeout, closeErr)
	}
}

const readChunk = 32 << 10

// CheckConnectorHonoursCancel runs invocation on instance with a context
// already cancelled and fails the test unless Run returns, and the stream it
// may return ends, within ten seconds. A call refused with the context's error
// passes.
func CheckConnectorHonoursCancel(tb testing.TB, instance *contracts.ConnectorInstance, invocation Invocation) {
	tb.Helper()
	checkConnectorHonoursCancel(tb, instance, invocation, callTimeout)
}

func checkConnectorHonoursCancel(report reporter, instance *contracts.ConnectorInstance, invocation Invocation, timeout time.Duration) {
	report.Helper()
	_, err := withDeadline(timeout, func(ctx context.Context) (struct{}, error) {
		callCtx, cancel := context.WithCancel(ctx)
		cancel()
		output, runErr := instance.Run(callCtx, invocation.Operation, invocation.Call)
		if output.Stream != nil {
			_, copyErr := io.Copy(io.Discard, output.Stream)
			runErr = errors.Join(runErr, copyErr, output.Stream.Close())
		}
		return struct{}{}, ignoreCancel(runErr)
	})
	if err != nil {
		report.Errorf("%s with its context cancelled before the call: %v", invocation.Operation, err)
	}
}

func ignoreCancel(err error) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

// CheckConnectorError runs invocation on instance and fails the test unless it
// returns, within ten seconds, an error matching want. want must be one of the
// failures a host tells apart: [contracts.ErrConnectorNotFound],
// [contracts.ErrConnectorUnauthorized], [contracts.ErrConnectorForbidden],
// [contracts.ErrConnectorUnsent] or [contracts.ErrConnectorTooLarge].
func CheckConnectorError(tb testing.TB, instance *contracts.ConnectorInstance, invocation Invocation, want error) {
	tb.Helper()
	checkConnectorError(tb, instance, invocation, want, callTimeout)
}

func checkConnectorError(report reporter, instance *contracts.ConnectorInstance, invocation Invocation, want error, timeout time.Duration) {
	report.Helper()
	if !slices.Contains(typedFailures(), want) {
		report.Errorf("%v is not a connector failure a host tells apart", want)
		return
	}
	runErr, err := withDeadline(timeout, func(ctx context.Context) (runOutcome, error) {
		output, runErr := instance.Run(ctx, invocation.Operation, invocation.Call)
		if output.Stream != nil {
			runErr = errors.Join(runErr, output.Stream.Close())
		}
		return runOutcome{err: runErr}, nil
	})
	switch {
	case err != nil:
		report.Errorf("%s: %v", invocation.Operation, err)
	case !errors.Is(runErr.err, want):
		report.Errorf("%s: error = %v, want %v", invocation.Operation, runErr.err, want)
	}
}

type runOutcome struct {
	err error
}

func typedFailures() []error {
	return []error{
		contracts.ErrConnectorNotFound, contracts.ErrConnectorUnauthorized, contracts.ErrConnectorForbidden,
		contracts.ErrConnectorUnsent, contracts.ErrConnectorTooLarge,
	}
}

func closeInstance(report reporter, instance *contracts.ConnectorInstance) {
	report.Helper()
	if err := instance.Close(); err != nil {
		report.Errorf("Close: %v", err)
	}
}

type outcome[Value any] struct {
	value Value
	err   error
}

func withDeadline[Value any](timeout time.Duration, run func(ctx context.Context) (Value, error)) (Value, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	result := make(chan outcome[Value], 1)
	go func() {
		value, err := run(ctx)
		result <- outcome[Value]{value: value, err: err}
	}()
	select {
	case done := <-result:
		return done.value, done.err
	case <-ctx.Done():
		var none Value
		return none, fmt.Errorf("no answer within %v: %w", timeout, ctx.Err())
	}
}
