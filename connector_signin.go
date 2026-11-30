package contracts

import (
	"context"
	"fmt"
	"io"
)

// SignIn is how the operator connects an instance of a [ConnectorKind]. The
// host runs every flow in the operator's own terminal, never in the daemon, and
// stores the secrets it yields; the plugin reads them only through
// [ConnectorSecrets].
type SignIn int

const (
	// SignInNone is the zero value: the kind needs no secret.
	SignInNone SignIn = iota
	// SignInKeys is a kind reached with keys: the host asks the operator for
	// each secret setting without echo, or reads it from an environment
	// variable the operator names, never from a flag.
	SignInKeys
	// SignInOAuth is a kind reached through a browser sign in that the host
	// runs against the kind's [OAuthEndpoint], with PKCE and a loopback
	// redirect. The plugin reads the access token under [ConnectorAccessToken].
	SignInOAuth
	// SignInInteractive is a kind whose sign in only the plugin knows, such as
	// a vendor command that opens the browser itself. The host runs the kind's
	// [InteractiveSignIn] attached to the operator's terminal and stores the
	// secrets it returns.
	SignInInteractive
)

// String renders the sign in as its short name. A value that names no sign in
// prints its raw number.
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

// ConnectorSetting is one setting an instance of a kind takes when the operator
// adds it. A non-secret setting reaches the plugin in [ConnectorConfig]. A
// secret one is asked by the host and reaches the plugin only through
// [ConnectorSecrets], under its Key.
type ConnectorSetting struct {
	// Key names the setting, as a connector word.
	Key string
	// Help is the catalog key of its help text.
	Help string
	// Required makes adding an instance without it a refusal.
	Required bool
	// Secret keeps the value out of flags, of the instance's listing, of
	// argv and of every output, and hands it to the plugin through
	// [ConnectorSecrets] alone.
	Secret bool
}

// OAuthEndpoint is what the host needs to run the browser sign in of a
// [SignInOAuth] kind. Both URLs are https. The client registration belongs to
// the plugin: ClientID is the plugin's own application, and
// PublicClientSecret is the secret of an installed application when the
// provider requires one. That secret is public by design (Google documents
// installed application secrets as not confidential), so it ships in the
// plugin's source and is never treated as a secret of the operator.
type OAuthEndpoint struct {
	AuthURL            string
	TokenURL           string
	ClientID           string
	PublicClientSecret string
	Scopes             []string
}

// SignInTerminal is the operator's terminal, lent to an [InteractiveSignIn]
// for the length of the sign in.
type SignInTerminal struct {
	In  io.Reader
	Out io.Writer
}

// InteractiveSignIn runs the sign in of a [SignInInteractive] kind for an
// instance with the given non-secret settings, attached to the operator's
// terminal. It returns the secrets to store, by the keys the kind declares
// secret; the host refuses any other key. It never writes a secret to the
// terminal.
type InteractiveSignIn func(ctx context.Context, settings PluginConfig, terminal SignInTerminal) (map[string]ConnectorSecret, error)

// ConnectorKind is one service a connector reaches, such as gdrive or s3 for a
// drive connector, with the sign in and the settings an instance of it takes.
type ConnectorKind struct {
	// Name is how the operator names the kind, as a connector word.
	Name string
	// Help is the catalog key of its help text.
	Help string
	// SignIn is how the operator connects an instance.
	SignIn SignIn
	// Settings are the settings an instance takes. A [SignInNone] kind
	// declares none secret, and a [SignInKeys] or [SignInInteractive] kind at
	// least one.
	Settings []ConnectorSetting
	// OAuth is set for a [SignInOAuth] kind and only for it.
	OAuth OAuthEndpoint
	// Interactive is set for a [SignInInteractive] kind and only for it.
	Interactive InteractiveSignIn
}

func (k *ConnectorKind) lentSecrets(source ConnectorSecrets) declaredSecrets {
	writable := make(map[string]bool)
	readable := make(map[string]bool)
	for index := range k.Settings {
		if k.Settings[index].Secret {
			writable[k.Settings[index].Key] = true
			readable[k.Settings[index].Key] = true
		}
	}
	if k.SignIn == SignInOAuth {
		readable[ConnectorAccessToken] = true
	}
	return declaredSecrets{source: source, readable: readable, writable: writable}
}
