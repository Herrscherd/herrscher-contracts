package connector

import (
	"context"
	"errors"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const renewalTokenURL = "https://github.com/login/oauth/access_token"

func renewingKind(renewal OAuthEndpoint, hostSetting string, settings ...Setting) Kind {
	return Kind{
		Name:        "kind",
		Help:        "h",
		SignIn:      SignInInteractive,
		Interactive: testGrantingSignIn,
		Renewal:     renewal,
		HostSetting: hostSetting,
		Settings:    settings,
	}
}

func testGrantingSignIn(context.Context, SignInRun) (Grant, error) {
	return Grant{}, nil
}

func TestValidateMatchesARenewingInteractiveKind(t *testing.T) {
	plainHost := Setting{Key: "host", Help: "h"}
	secretHost := Setting{Key: "host", Help: "h", Secret: true}
	plainClient := Setting{Key: "client_id", Help: "h", Required: true}
	cases := []struct {
		name  string
		kind  Kind
		valid bool
	}{
		{"renewal with a token URL and a client", renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app"}, "", plainHost), true},
		{"renewal with the host setting", renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app"}, "host", plainHost), true},
		{"renewal with a client setting", renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientIDSetting: "client_id"}, "", plainClient), true},
		{"renewal over http", renewingKind(OAuthEndpoint{TokenURL: "http://github.com/x", ClientID: "app"}, "", plainHost), false},
		{"renewal with an authorisation URL", renewingKind(OAuthEndpoint{AuthURL: renewalTokenURL, TokenURL: renewalTokenURL, ClientID: "app"}, "", plainHost), false},
		{"renewal without a client", renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL}, "", plainHost), false},
		{"renewal with an undeclared client setting", renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientIDSetting: "client_id"}, "", plainHost), false},
		{"renewal with a public client secret", renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app", PublicClientSecret: "x"}, "", plainHost), false},
		{"renewal with revocation", renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app", RevocationURL: renewalTokenURL}, "", plainHost), false},
		{"host setting undeclared", renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app"}, "host"), false},
		{"host setting secret", renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app"}, "host", secretHost), false},
		{"host setting without renewal", Kind{SignIn: SignInInteractive, Interactive: testGrantingSignIn, Settings: []Setting{plainHost}, HostSetting: "host"}, false},
		{"renewal on keys", Kind{SignIn: SignInKeys, Settings: []Setting{{Key: "token", Help: "h", Secret: true}}, Renewal: OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app"}}, false},
		{"renewal on oauth", Kind{SignIn: SignInOAuth, OAuth: OAuthEndpoint{AuthURL: renewalTokenURL, TokenURL: renewalTokenURL, ClientID: "app"}, Renewal: OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app"}}, false},
	}
	for _, tc := range cases {
		tc.kind.Name, tc.kind.Help = "kind", "h"
		connector := New(testFamily, []Kind{tc.kind},
			newTestBucket,
			NewOperation(readSpec(), streaming("")))
		err := connector.Validate()
		if tc.valid != (err == nil) || (err != nil && !errors.Is(err, ErrSignInMismatch)) {
			t.Errorf("%s: Validate = %v, want valid %v", tc.name, err, tc.valid)
		}
	}
}

func TestRenewalEndpointFollowsTheHostSetting(t *testing.T) {
	kind := renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientIDSetting: "client_id"}, "host",
		Setting{Key: "host", Help: "h"},
		Setting{Key: "client_id", Help: "h", Required: true})
	cases := []struct {
		name    string
		host    string
		want    string
		refused bool
	}{
		{"default host keeps the token URL", "", renewalTokenURL, false},
		{"enterprise host with its port", "forge.example.com:8443", "https://forge.example.com:8443/login/oauth/access_token", false},
		{"case is folded", "GitHub.com", renewalTokenURL, false},
		{"port 443 is the same host", "github.com:443", renewalTokenURL, false},
		{"trailing dot refused", "github.com.", "", true},
		{"userinfo refused", "user@github.com", "", true},
		{"homograph refused", "gıthub.com", "", true},
		{"port zero refused", "github.com:0", "", true},
	}
	for _, tc := range cases {
		endpoint, err := kind.RenewalEndpoint(map[string]string{"host": tc.host, "client_id": " app "})
		if tc.refused {
			if !errors.Is(err, contracts.ErrInvalidForgeHost) {
				t.Errorf("%s: err = %v, want ErrInvalidForgeHost", tc.name, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: err = %v", tc.name, err)
		}
		if endpoint.TokenURL != tc.want || endpoint.ClientID != "app" || endpoint.ClientIDSetting != "" {
			t.Errorf("%s: endpoint = %+v, want token URL %q and client app", tc.name, endpoint, tc.want)
		}
	}
}

func TestRenewalEndpointRefusesAKindThatRenewsNothing(t *testing.T) {
	kind := Kind{SignIn: SignInKeys}
	if _, err := kind.RenewalEndpoint(nil); !errors.Is(err, ErrNoRenewal) {
		t.Fatalf("RenewalEndpoint = %v, want ErrNoRenewal", err)
	}
	if kind.RenewsTokens() {
		t.Fatal("a keys kind reports that it renews its tokens")
	}
}
