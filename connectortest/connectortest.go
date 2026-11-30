// Package connectortest holds the checks a connector plugin's tests run
// against its [contracts.Connector]. It is test support: import it from
// _test.go files only. Like forgetest, it departs from the rule that every
// goroutine is joined by its owner: a call that outlives its deadline and
// ignores its context cannot be stopped from Go, so the check reports it and
// leaves its goroutine running rather than block the whole test binary.
package connectortest

import (
	"context"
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
// back through Replace, appears in the data, the stream or the error of any
// call, when a Replace reaches the host's store under a key the kind does not
// declare as a secret setting, or when the build fails. A replaced secret is
// what later calls read. A call may fail: only what it returns is checked.
// Each call gets ten seconds.
func CheckConnectorKeepsSecrets(tb testing.TB, connector *contracts.Connector, config contracts.ConnectorConfig, invocations ...Invocation) {
	tb.Helper()
	checkConnectorKeepsSecrets(tb, connector, config, invocations, callTimeout)
}

func checkConnectorKeepsSecrets(report reporter, connector *contracts.Connector, config contracts.ConnectorConfig, invocations []Invocation, timeout time.Duration) {
	report.Helper()
	store := newCanaryStore(connector, config.Kind)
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
	for _, key := range store.undeclaredWrites() {
		report.Errorf("Replace reached the host's store under %q, which the kind declares no secret setting for", key)
	}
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
	mu         sync.Mutex
	writable   map[string]bool
	replaced   map[string]contracts.ConnectorSecret
	undeclared []string
}

func newCanaryStore(connector *contracts.Connector, kindName string) *canaryStore {
	store := &canaryStore{writable: make(map[string]bool), replaced: make(map[string]contracts.ConnectorSecret)}
	kinds := connector.Kinds()
	for index := range kinds {
		if kinds[index].Name != kindName {
			continue
		}
		for _, setting := range kinds[index].Settings {
			if setting.Secret {
				store.writable[setting.Key] = true
			}
		}
	}
	return store
}

func (c *canaryStore) Secret(_ context.Context, key string) (contracts.ConnectorSecret, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if secret, replaced := c.replaced[key]; replaced {
		return secret, nil
	}
	return contracts.NewConnectorSecret(canaryPrefix + key)
}

func (c *canaryStore) Replace(_ context.Context, key string, secret contracts.ConnectorSecret) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.writable[key] {
		c.undeclared = append(c.undeclared, key)
	}
	c.replaced[key] = secret
	return nil
}

func (c *canaryStore) leaked(seen string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if strings.Contains(seen, canaryPrefix) {
		return true
	}
	for _, secret := range c.replaced {
		if strings.Contains(seen, secret.Reveal()) {
			return true
		}
	}
	return false
}

func (c *canaryStore) undeclaredWrites() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.undeclared)
}

// CheckConnectorStream runs invocation on instance three times and fails the
// test unless its operation, which connector must declare with Stream:
//   - returns a stream of at most Call.MaxBytes bytes that ends cleanly or with
//     an error matching [contracts.ErrConnectorTooLarge];
//   - returns a stream whose Read fails with [context.Canceled] once the
//     context of the call is cancelled;
//   - returns within ten seconds when the context is cancelled before the call.
//
// Pick a call over an item larger than Call.MaxBytes to prove the cap.
func CheckConnectorStream(tb testing.TB, connector *contracts.Connector, instance *contracts.ConnectorInstance, invocation Invocation) {
	tb.Helper()
	checkConnectorStream(tb, connector, instance, invocation, callTimeout)
}

func checkConnectorStream(report reporter, connector *contracts.Connector, instance *contracts.ConnectorInstance, invocation Invocation, timeout time.Duration) {
	report.Helper()
	spec, declared := connector.Operation(invocation.Operation)
	if !declared || !spec.Stream {
		report.Errorf("%s declares no stream", invocation.Operation)
		return
	}
	checkStreamCap(report, instance, invocation, timeout)
	checkStreamCancel(report, instance, invocation, timeout)
	checkCancelledCall(report, instance, invocation, timeout)
}

type observed struct {
	bytes int64
	err   error
}

func checkStreamCap(report reporter, instance *contracts.ConnectorInstance, invocation Invocation, timeout time.Duration) {
	report.Helper()
	read, err := withDeadline(timeout, func(ctx context.Context) (observed, error) {
		output, runErr := instance.Run(ctx, invocation.Operation, invocation.Call)
		if runErr != nil {
			return observed{}, runErr
		}
		if output.Stream == nil {
			return observed{}, errNoStream
		}
		count, readErr := io.Copy(io.Discard, output.Stream)
		return observed{bytes: count, err: errors.Join(readErr, output.Stream.Close())}, nil
	})
	switch {
	case err != nil:
		report.Errorf("%s: %v", invocation.Operation, err)
	case read.bytes > invocation.Call.MaxBytes:
		report.Errorf("%s streamed %d bytes past its cap of %d", invocation.Operation, read.bytes, invocation.Call.MaxBytes)
	case read.err != nil && !errors.Is(read.err, contracts.ErrConnectorTooLarge):
		report.Errorf("%s stream ended with %v, want a clean end or ErrConnectorTooLarge", invocation.Operation, read.err)
	}
}

func checkStreamCancel(report reporter, instance *contracts.ConnectorInstance, invocation Invocation, timeout time.Duration) {
	report.Helper()
	read, err := withDeadline(timeout, func(ctx context.Context) (observed, error) {
		callCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		output, runErr := instance.Run(callCtx, invocation.Operation, invocation.Call)
		if runErr != nil {
			return observed{}, runErr
		}
		if output.Stream == nil {
			return observed{}, errNoStream
		}
		cancel()
		count, copyErr := io.Copy(io.Discard, output.Stream)
		return observed{bytes: count, err: errors.Join(copyErr, output.Stream.Close())}, nil
	})
	switch {
	case err != nil:
		report.Errorf("%s with its context cancelled while streaming: %v", invocation.Operation, err)
	case !errors.Is(read.err, context.Canceled):
		report.Errorf("%s stream read after its context was cancelled: error = %v, want context.Canceled", invocation.Operation, read.err)
	}
}

func checkCancelledCall(report reporter, instance *contracts.ConnectorInstance, invocation Invocation, timeout time.Duration) {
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
	ran, err := withDeadline(timeout, func(ctx context.Context) (observed, error) {
		output, runErr := instance.Run(ctx, invocation.Operation, invocation.Call)
		if output.Stream != nil {
			runErr = errors.Join(runErr, output.Stream.Close())
		}
		return observed{err: runErr}, nil
	})
	switch {
	case err != nil:
		report.Errorf("%s: %v", invocation.Operation, err)
	case !errors.Is(ran.err, want):
		report.Errorf("%s: error = %v, want %v", invocation.Operation, ran.err, want)
	}
}

func typedFailures() []error {
	return []error{
		contracts.ErrConnectorNotFound, contracts.ErrConnectorUnauthorized, contracts.ErrConnectorForbidden,
		contracts.ErrConnectorUnsent, contracts.ErrConnectorTooLarge,
	}
}

var errNoStream = errors.New("the operation declares a stream and returned none")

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
