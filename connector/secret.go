package connector

import (
	"context"
	"errors"
	"strings"
	"unicode"
)

const redactedConnectorSecret = "[redacted]"

// AccessToken is the key under which [Secrets] hands an instance of a [SignInOAuth] kind its current access token.
const AccessToken = "access_token"

var (
	// ErrInvalidSecret reports a secret that is empty or holds a control character.
	ErrInvalidSecret = errors.New("a connector secret is not empty and holds no control character")
	// ErrSecretMissing reports a declared secret the host does not hold for the instance: the operator signs in again.
	ErrSecretMissing = errors.New("the host holds no such secret for this instance: sign in again")
	// ErrUndeclaredSecret reports a request for a secret the kind of the instance does not declare.
	ErrUndeclaredSecret = errors.New("the kind of this instance declares no such secret")
)

// Secret is one secret of a connector instance.
type Secret struct {
	value *string
}

// NewSecret builds a secret.
func NewSecret(value string) (Secret, error) {
	if value == "" || strings.ContainsFunc(value, unicode.IsControl) {
		return Secret{}, ErrInvalidSecret
	}
	return Secret{value: &value}, nil
}

// Reveal is the secret itself, for the one request that sends it.
func (s Secret) Reveal() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

// Valid reports whether the secret holds a value.
func (s Secret) Valid() bool { return s.value != nil }

// String renders a placeholder in place of the secret.
func (Secret) String() string { return redactedConnectorSecret }

// GoString renders a placeholder in place of the secret for %#v.
func (Secret) GoString() string { return redactedConnectorSecret }

// MarshalJSON writes "[redacted]", or null for the zero value.
func (s Secret) MarshalJSON() ([]byte, error) {
	if !s.Valid() {
		return []byte("null"), nil
	}
	return []byte(`"` + redactedConnectorSecret + `"`), nil
}

// Secrets is the port the host implements and hands to a connector when it builds an instance.
type Secrets interface {
	Secret(ctx context.Context, key string) (Secret, error)
	Replace(ctx context.Context, key string, secret Secret) error
}

type declaredSecrets struct {
	source   Secrets
	readable map[string]bool
	writable map[string]bool
}

func (d declaredSecrets) Secret(ctx context.Context, key string) (Secret, error) {
	if !d.readable[key] {
		return Secret{}, ErrUndeclaredSecret
	}
	if d.source == nil {
		return Secret{}, ErrSecretMissing
	}
	return d.source.Secret(ctx, key)
}

func (d declaredSecrets) Replace(ctx context.Context, key string, secret Secret) error {
	if !d.writable[key] {
		return ErrUndeclaredSecret
	}
	if !secret.Valid() {
		return ErrInvalidSecret
	}
	if d.source == nil {
		return ErrSecretMissing
	}
	return d.source.Replace(ctx, key, secret)
}
