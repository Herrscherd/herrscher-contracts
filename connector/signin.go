package connector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// ErrNoRenewal reports a renewal asked of a kind whose tokens the host never renews.
var ErrNoRenewal = errors.New("the kind of this instance renews no token")

// SignIn is how the operator connects an instance of a [Kind].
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
		return "none"
	case SignInKeys:
		return "keys"
	case SignInOAuth:
		return "oauth"
	case SignInInteractive:
		return "interactive"
	}
	return fmt.Sprintf("SignIn(%d)", int(s))
}

// Setting is one setting an instance of a kind takes when the operator adds it.
type Setting struct {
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
	Config   Config
	Secrets  map[string]Secret
	Terminal SignInTerminal
	Link     func(link, note string)
	Claim    func() error
	Text     func(key string, params map[string]any) string
}

// Linked reports whether the daemon runs this sign in, with links in place of a terminal.
func (r *SignInRun) Linked() bool { return r.Link != nil }

// Tokens are the tokens of a renewing kind: the access token the plugin is lent, the refresh token only the host keeps, and the expiry of the access token.
type Tokens struct {
	AccessToken  Secret
	RefreshToken Secret
	Expiry       time.Time
}

// Grant is what an interactive sign in hands to the host: the secrets its kind stores, and the tokens of a kind that renews them.
type Grant struct {
	Secrets map[string]Secret
	Tokens  *Tokens
}

// InteractiveSignIn runs the sign in of a [SignInInteractive] kind.
type InteractiveSignIn func(ctx context.Context, run SignInRun) (Grant, error)

// Pages are the web pages an interactive kind names for the host to show as given: the page where its app is installed and the page where its grants are revoked.
type Pages struct {
	Install string
	Revoke  string
}

// Kind is one service a connector reaches, one of the services a connector family reaches, with the sign in and the settings an instance of it takes.
type Kind struct {
	Name        string
	Help        string
	SignIn      SignIn
	Settings    []Setting
	OAuth       OAuthEndpoint
	Renewal     OAuthEndpoint
	HostSetting string
	DefaultHost string
	Pages       Pages
	Interactive InteractiveSignIn
	Linked      bool
}

// ForgeHostOf is the forge host an instance of this kind reaches: the host setting when the instance sets one, else the default host of the kind.
func (k *Kind) ForgeHostOf(settings map[string]string) (contracts.ForgeHost, error) {
	text := k.DefaultHost
	if k.HostSetting != "" {
		if set := strings.TrimSpace(settings[k.HostSetting]); set != "" {
			text = set
		}
	}
	if text == "" {
		return contracts.ForgeHost{}, contracts.ErrInvalidForgeHost
	}
	return contracts.ParseForgeHost(text)
}

// RenewsTokens reports whether the host renews the tokens of this interactive kind at Renewal, so the access token is lent and the refresh token kept.
func (k *Kind) RenewsTokens() bool {
	return k.SignIn == SignInInteractive && k.Renewal.TokenURL != ""
}

// RenewalEndpoint is the endpoint the host renews the tokens of this kind at for an instance with settings: the forge host setting, when set, replaces the host of the token URL, and the client ID setting resolves to its value.
func (k *Kind) RenewalEndpoint(settings map[string]string) (OAuthEndpoint, error) {
	if !k.RenewsTokens() {
		return OAuthEndpoint{}, ErrNoRenewal
	}
	endpoint := k.Renewal
	if k.HostSetting != "" {
		if text := strings.TrimSpace(settings[k.HostSetting]); text != "" {
			host, err := contracts.ParseForgeHost(text)
			if err != nil {
				return OAuthEndpoint{}, err
			}
			endpoint.TokenURL = urlOnHost(endpoint.TokenURL, host)
		}
	}
	if endpoint.ClientIDSetting != "" {
		endpoint.ClientID = strings.TrimSpace(settings[endpoint.ClientIDSetting])
		endpoint.ClientIDSetting = ""
	}
	return endpoint, nil
}

func urlOnHost(raw string, host contracts.ForgeHost) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	parsed.Host = host.String()
	return parsed.String()
}

func (k *Kind) lentSecrets(source Secrets) declaredSecrets {
	writable := make(map[string]bool)
	readable := make(map[string]bool)
	for index := range k.Settings {
		if k.Settings[index].Secret && !k.Settings[index].SignInOnly {
			writable[k.Settings[index].Key] = true
			readable[k.Settings[index].Key] = true
		}
	}
	if k.SignIn == SignInOAuth || k.RenewsTokens() {
		readable[AccessToken] = true
	}
	return declaredSecrets{source: source, readable: readable, writable: writable}
}
