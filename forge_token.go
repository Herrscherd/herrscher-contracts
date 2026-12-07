package contracts

import (
	"encoding/json"
	"fmt"
)

const redactedForgeToken = "[redacted]"

// ForgeToken is the credential a host holds for one forge host, with the account it belongs to and where it came from.
type ForgeToken struct {
	secret *string
	login  string
	source TokenSource
}

// NewForgeToken builds a token.
func NewForgeToken(secret, login string, source TokenSource) (ForgeToken, error) {
	if secret == "" {
		return ForgeToken{}, ErrEmptyForgeToken
	}
	if !source.known() {
		return ForgeToken{}, fmt.Errorf("token source %d: %w", int(source), ErrUnknownTokenSource)
	}
	return ForgeToken{secret: &secret, login: login, source: source}, nil
}

// Secret is the token itself, for the one request that sends it.
func (t ForgeToken) Secret() string {
	if t.secret == nil {
		return ""
	}
	return *t.secret
}

// Valid reports whether the token holds a secret.
func (t ForgeToken) Valid() bool { return t.secret != nil }

// Login is the account the token authenticates, as the forge names it.
func (t ForgeToken) Login() string { return t.login }

// Source is where the token came from.
func (t ForgeToken) Source() TokenSource { return t.source }

// String renders a placeholder in place of the secret.
func (t ForgeToken) String() string { return redactedForgeToken }

// GoString renders a placeholder in place of the secret for %#v.
func (t ForgeToken) GoString() string { return redactedForgeToken }

// MarshalJSON writes the account and the source of the token, never its secret, and writes null for the zero value, which holds no token.
func (t ForgeToken) MarshalJSON() ([]byte, error) {
	if !t.Valid() {
		return []byte("null"), nil
	}
	return json.Marshal(forgeTokenWire{Login: t.login, Source: t.source.String()})
}

type forgeTokenWire struct {
	Login  string `json:"login"`
	Source string `json:"source"`
}
