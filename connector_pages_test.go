package contracts

import (
	"errors"
	"testing"
)

const (
	testInstallPage = "https://github.com/apps/app/installations/new"
	testRevokePage  = "https://github.com/settings/connections/applications/app"
)

func pagedKind(pages ConnectorPages, defaultHost, hostSetting string) ConnectorKind {
	kind := renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app"}, hostSetting, ConnectorSetting{Key: "host", Help: "h"})
	kind.Pages = pages
	kind.DefaultHost = defaultHost
	return kind
}

func TestValidateMatchesThePagesAndTheDefaultHostOfAKind(t *testing.T) {
	cases := []struct {
		name  string
		kind  ConnectorKind
		valid bool
	}{
		{"pages on an interactive kind", pagedKind(ConnectorPages{Install: testInstallPage, Revoke: testRevokePage}, "", ""), true},
		{"a default host with its host setting", pagedKind(ConnectorPages{}, "github.com", "host"), true},
		{"pages over http", pagedKind(ConnectorPages{Install: "http://github.com/apps/app"}, "", ""), false},
		{"revoke page without a host", pagedKind(ConnectorPages{Revoke: "github.com/settings"}, "", ""), false},
		{"default host without a host setting", pagedKind(ConnectorPages{}, "github.com", ""), false},
		{"default host not a host", pagedKind(ConnectorPages{}, "github.com/x", "host"), false},
		{"pages on a keys kind", ConnectorKind{SignIn: SignInKeys, Settings: []ConnectorSetting{{Key: "token", Help: "h", Secret: true}}, Pages: ConnectorPages{Install: testInstallPage}}, false},
	}
	for _, tc := range cases {
		tc.kind.Name, tc.kind.Help = "kind", "h"
		connector := NewConnector(testFamily, []ConnectorKind{tc.kind}, newTestBucket, NewOperation(readSpec(), streaming("")))
		err := connector.Validate()
		if tc.valid != (err == nil) || (err != nil && !errors.Is(err, ErrSignInMismatch)) {
			t.Errorf("%s: Validate = %v, want valid %v", tc.name, err, tc.valid)
		}
	}
}

func TestForgeHostOfFollowsTheSettingThenTheDefault(t *testing.T) {
	kind := pagedKind(ConnectorPages{}, "github.com", "host")
	cases := []struct {
		name     string
		settings map[string]string
		want     string
		refused  bool
	}{
		{"no setting takes the default", make(map[string]string), "github.com", false},
		{"blank setting takes the default", map[string]string{"host": "  "}, "github.com", false},
		{"enterprise setting replaces it", map[string]string{"host": "forge.example.com:8443"}, "forge.example.com:8443", false},
		{"a bad setting is refused", map[string]string{"host": "user@forge.example.com"}, "", true},
	}
	for _, tc := range cases {
		host, err := kind.ForgeHostOf(tc.settings)
		if tc.refused {
			if !errors.Is(err, ErrInvalidForgeHost) {
				t.Errorf("%s: err = %v, want ErrInvalidForgeHost", tc.name, err)
			}
			continue
		}
		if err != nil || host.String() != tc.want {
			t.Errorf("%s: host = %q, err = %v, want %q", tc.name, host.String(), err, tc.want)
		}
	}
}

func TestForgeHostOfRefusesAKindWithNoHost(t *testing.T) {
	kind := pagedKind(ConnectorPages{}, "", "host")
	if _, err := kind.ForgeHostOf(make(map[string]string)); !errors.Is(err, ErrInvalidForgeHost) {
		t.Fatalf("a kind with no default host and no setting: err = %v, want ErrInvalidForgeHost", err)
	}
}
