package contracts

import (
	"context"
	"fmt"
	"io"
)

// SignIn is how the operator connects an instance of a [ConnectorKind].
type SignIn int

const (
	// SignInNone is the zero value: the kind needs no secret.
	SignInNone SignIn = iota
	// SignInKeys is a kind reached with keys: the host asks the operator for each secret setting without echo, or reads it from an environment variable the operator names, never from a flag.
	SignInKeys
	// SignInOAuth is a kind reached through a browser sign in that the host runs against the kind's [OAuthEndpoint], with PKCE and a loopback redirect.
	SignInOAuth
	// SignInInteractive is a kind whose sign in only the plugin knows, such as a vendor command that opens the browser itself.
	SignInInteractive
)

// String renders the sign in as its short name.
func (s SignIn) String() string {
	switch s {
	case SignInNone:
		return noneName
	case SignInKeys:
		return "keys"
	case SignInOAuth:
		return "oauth"
	case SignInInteractive:
		return "interactive"
	}
	return fmt.Sprintf("SignIn(%d)", int(s))
}

// ConnectorSetting is one setting an instance of a kind takes when the operator adds it.
type ConnectorSetting struct {
	Key        string
	Help       string
	Required   bool
	Secret     bool
	SignInOnly bool
}

// OAuthEndpoint is what the host needs to run the browser sign in of a [SignInOAuth] kind.
type OAuthEndpoint struct {
	AuthURL            string
	TokenURL           string
	ClientID           string
	ClientIDSetting    string
	PublicClientSecret string
	RevocationURL      string
	Scopes             []string
}

// SignInTerminal is the operator's terminal, lent to an [InteractiveSignIn] for the length of the sign in.
type SignInTerminal struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

// SignInRun is one sign in of a [SignInInteractive] kind as the host hands it to the plugin.
type SignInRun struct {
	Config   ConnectorConfig
	Secrets  map[string]ConnectorSecret
	Terminal SignInTerminal
	Link     func(link, note string)
	Claim    func() error
	Text     func(key string, params map[string]any) string
}

// Linked reports whether the daemon runs this sign in, with links in place of a terminal.
func (r *SignInRun) Linked() bool { return r.Link != nil }

// InteractiveSignIn runs the sign in of a [SignInInteractive] kind.
type InteractiveSignIn func(ctx context.Context, run SignInRun) (map[string]ConnectorSecret, error)

// ConnectorKind is one service a connector reaches, one of the services a connector family reaches, with the sign in and the settings an instance of it takes.
type ConnectorKind struct {
	Name        string
	Help        string
	SignIn      SignIn
	Settings    []ConnectorSetting
	OAuth       OAuthEndpoint
	Interactive InteractiveSignIn
	Linked      bool
}

func (k *ConnectorKind) lentSecrets(source ConnectorSecrets) declaredSecrets {
	writable := make(map[string]bool)
	readable := make(map[string]bool)
	for index := range k.Settings {
		if k.Settings[index].Secret && !k.Settings[index].SignInOnly {
			writable[k.Settings[index].Key] = true
			readable[k.Settings[index].Key] = true
		}
	}
	if k.SignIn == SignInOAuth {
		readable[ConnectorAccessToken] = true
	}
	return declaredSecrets{source: source, readable: readable, writable: writable}
}
