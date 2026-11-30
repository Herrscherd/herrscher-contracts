package contracts

import (
	"context"
	"errors"
	"strings"
	"unicode"
)

const redactedConnectorSecret = "[redacted]"

// ConnectorAccessToken is the key under which [ConnectorSecrets] hands an
// instance of a [SignInOAuth] kind its current access token. The host ran the
// sign in, keeps the refresh token and refreshes the access token itself, so
// the plugin never holds a refresh token.
const ConnectorAccessToken = "access_token"

var (
	// ErrInvalidConnectorSecret reports a secret that is empty or holds a
	// control character. The refusal does not repeat the secret.
	ErrInvalidConnectorSecret = errors.New("a connector secret is not empty and holds no control character")
	// ErrConnectorSecretMissing reports a declared secret the host does not
	// hold for the instance: the operator signs in again.
	ErrConnectorSecretMissing = errors.New("the host holds no such secret for this instance: sign in again")
	// ErrUndeclaredSecret reports a request for a secret the kind of the
	// instance does not declare. The host never answers it.
	ErrUndeclaredSecret = errors.New("the kind of this instance declares no such secret")
)

// ConnectorSecret is one secret of a connector instance. The value is
// unexported and reached only through [ConnectorSecret.Reveal]. It never
// prints through fmt or JSON: the text verbs and %#v print [redacted], and
// the JSON form is the string "[redacted]", or null for the zero value. Build
// one with [NewConnectorSecret].
type ConnectorSecret struct {
	value *string
}

// NewConnectorSecret builds a secret. An empty value, or one holding a
// control character, returns an error matching [ErrInvalidConnectorSecret].
func NewConnectorSecret(value string) (ConnectorSecret, error) {
	if value == "" || strings.ContainsFunc(value, unicode.IsControl) {
		return ConnectorSecret{}, ErrInvalidConnectorSecret
	}
	return ConnectorSecret{value: &value}, nil
}

// Reveal is the secret itself, for the one request that sends it. Never put
// its result on argv, in a log, in an error or in any output, and never store
// it: a child process receives it through its environment or its stdin, never
// its arguments. It is empty for the zero value.
func (s ConnectorSecret) Reveal() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

// Valid reports whether the secret holds a value. It is false for the zero
// value.
func (s ConnectorSecret) Valid() bool { return s.value != nil }

// String renders a placeholder in place of the secret.
func (ConnectorSecret) String() string { return redactedConnectorSecret }

// GoString renders a placeholder in place of the secret for %#v.
func (ConnectorSecret) GoString() string { return redactedConnectorSecret }

// MarshalJSON writes "[redacted]", or null for the zero value.
func (s ConnectorSecret) MarshalJSON() ([]byte, error) {
	if !s.Valid() {
		return []byte("null"), nil
	}
	return []byte(`"` + redactedConnectorSecret + `"`), nil
}

// ConnectorSecrets is the port the host implements and hands to a connector
// when it builds an instance. The host ran the sign in and stores every
// secret; a plugin asks for one by the key its [ConnectorKind] declares, at
// build time or on each call, and stores none. A key the kind does not declare
// returns an error matching [ErrUndeclaredSecret], and a declared key the host
// does not hold one matching [ErrConnectorSecretMissing].
//
// Replace writes back a secret the service rotated, such as a refresh token a
// vendor command renewed, so the host keeps the one that works. It accepts only
// a key the kind declares as a secret setting, never [ConnectorAccessToken],
// which the host refreshes itself; any other key returns an error matching
// [ErrUndeclaredSecret] and never reaches the host's store. A plugin never
// returns or prints the secret it replaces.
type ConnectorSecrets interface {
	Secret(ctx context.Context, key string) (ConnectorSecret, error)
	Replace(ctx context.Context, key string, secret ConnectorSecret) error
}

type declaredSecrets struct {
	source   ConnectorSecrets
	readable map[string]bool
	writable map[string]bool
}

func (d declaredSecrets) Secret(ctx context.Context, key string) (ConnectorSecret, error) {
	if !d.readable[key] {
		return ConnectorSecret{}, ErrUndeclaredSecret
	}
	if d.source == nil {
		return ConnectorSecret{}, ErrConnectorSecretMissing
	}
	return d.source.Secret(ctx, key)
}

func (d declaredSecrets) Replace(ctx context.Context, key string, secret ConnectorSecret) error {
	if !d.writable[key] {
		return ErrUndeclaredSecret
	}
	if !secret.Valid() {
		return ErrInvalidConnectorSecret
	}
	if d.source == nil {
		return ErrConnectorSecretMissing
	}
	return d.source.Replace(ctx, key, secret)
}
