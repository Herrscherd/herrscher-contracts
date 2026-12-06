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
	// SignInOnly marks a secret of a [SignInInteractive] kind that the host
	// asks the operator for and hands to the sign in alone, through
	// [SignInRun.Secrets], and never stores, such as a password a vendor
	// command trades for a session it keeps itself. It is set only with
	// Secret.
	SignInOnly bool
}

// OAuthEndpoint is what the host needs to run the browser sign in of a
// [SignInOAuth] kind. Both URLs are https. The client registration belongs to
// the plugin: ClientID is the plugin's own application, and
// PublicClientSecret is the secret of an installed application when the
// provider requires one. That secret is public by design (Google documents
// installed application secrets as not confidential), so it ships in the
// plugin's source and is never treated as a secret of the operator.
// ClientIDSetting instead names a setting of the kind that holds the client
// ID of the instance, which the operator provides: the setting must be
// declared, required and not secret. It is set in place of ClientID, never
// with it. RevocationURL, when set, is the https endpoint where the provider
// revokes a token (RFC 7009): the host calls it when the operator removes the
// instance, before it erases the tokens it holds.
type OAuthEndpoint struct {
	AuthURL  string
	TokenURL string
	ClientID string
	// ClientIDSetting names the required, non-secret setting that holds the instance's client ID, set in place of ClientID.
	ClientIDSetting    string
	PublicClientSecret string
	RevocationURL      string
	Scopes             []string
}

// SignInTerminal is the operator's terminal, lent to an [InteractiveSignIn]
// for the length of the sign in.
type SignInTerminal struct {
	In  io.Reader
	Out io.Writer
	// Err is where a vendor command the sign in runs reports its progress,
	// the terminal's error stream. Nil sends it to Out.
	Err io.Writer
}

// SignInRun is one sign in of a [SignInInteractive] kind as the host hands
// it to the plugin.
//
// Config names the instance, its kind, its non-secret settings and the
// directory the connector keeps its own files in. Secrets holds the
// [ConnectorSetting.SignInOnly] secrets the operator typed, by key, never
// stored by the host.
//
// Terminal is the operator's terminal when the operator runs the sign in.
// Link is set instead when the daemon runs it for a session, on a
// [ConnectorKind.Linked] kind: the terminal is then zero, and the plugin hands
// each link the operator must open to Link, with note, the text, rendered by
// Text, of what the operator needs to open it, such as a tunnel to a port.
// The host posts both to the operator alone and never to a session.
//
// Claim refuses an instance name taken while the sign in waited for the
// operator. The plugin calls it right before it writes anything that names
// the instance, under its own lock when it keeps one, and stops with its
// error.
//
// Text renders a key of the plugin's own catalog in the operator's language,
// for what the plugin writes on the terminal.
type SignInRun struct {
	Config   ConnectorConfig
	Secrets  map[string]ConnectorSecret
	Terminal SignInTerminal
	Link     func(link, note string)
	Claim    func() error
	Text     func(key string, params map[string]any) string
}

// Linked reports whether the daemon runs this sign in, with links in place
// of a terminal.
func (r *SignInRun) Linked() bool { return r.Link != nil }

// InteractiveSignIn runs the sign in of a [SignInInteractive] kind. It
// returns the secrets to store, by the keys the kind declares secret and not
// [ConnectorSetting.SignInOnly]; the host refuses any other key. A kind whose
// credential the plugin keeps in [ConnectorConfig.Dir], as a vendor command
// does, returns none. It never writes a secret to the terminal nor hands one
// to Link.
type InteractiveSignIn func(ctx context.Context, run SignInRun) (map[string]ConnectorSecret, error)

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
	// declares none secret and a [SignInKeys] kind at least one. A
	// [SignInInteractive] kind may declare none, when the plugin keeps the
	// credential its sign in yields.
	Settings []ConnectorSetting
	// OAuth is set for a [SignInOAuth] kind and only for it.
	OAuth OAuthEndpoint
	// Interactive is set for a [SignInInteractive] kind and only for it.
	Interactive InteractiveSignIn
	// Linked declares that the Interactive sign in also runs in the daemon,
	// with no terminal and every link handed to [SignInRun.Link], so a
	// session may ask the operator for an instance of this kind. A linked
	// kind declares no secret setting, since the daemon has no terminal to
	// ask one on.
	Linked bool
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
