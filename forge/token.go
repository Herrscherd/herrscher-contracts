package forge

import (
	"encoding/json"
	"fmt"
)

const redactedForgeToken = "[redacted]"

// Token is the credential a host holds for one forge host, with the account it belongs to and where it came from.
type Token struct {
	secret *string
	login  string
	source TokenSource
}

// NewToken builds a token.
func NewToken(secret, login string, source TokenSource) (Token, error) {
	if secret == "" {
		return Token{}, ErrEmptyToken
	}
	if !source.known() {
		return Token{}, fmt.Errorf("token source %d: %w", int(source), ErrUnknownTokenSource)
	}
	return Token{secret: &secret, login: login, source: source}, nil
}

// Secret is the token itself, for the one request that sends it.
func (t Token) Secret() string {
	if t.secret == nil {
		return ""
	}
	return *t.secret
}

// Valid reports whether the token holds a secret.
func (t Token) Valid() bool { return t.secret != nil }

// Login is the account the token authenticates, as the forge names it.
func (t Token) Login() string { return t.login }

// Source is where the token came from.
func (t Token) Source() TokenSource { return t.source }

// String renders a placeholder in place of the secret.
func (t Token) String() string { return redactedForgeToken }

// GoString renders a placeholder in place of the secret for %#v.
func (t Token) GoString() string { return redactedForgeToken }

// MarshalJSON writes the account and the source of the token, never its secret, and writes null for the zero value, which holds no token.
func (t Token) MarshalJSON() ([]byte, error) {
	if !t.Valid() {
		return []byte("null"), nil
	}
	return json.Marshal(forgeTokenWire{Login: t.login, Source: t.source.String()})
}

type forgeTokenWire struct {
	Login  string `json:"login"`
	Source string `json:"source"`
}
