package connector

import (
	"errors"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	testInstallPage = "https://github.com/apps/app/installations/new"
	testRevokePage  = "https://github.com/settings/connections/applications/app"
)

func pagedKind(pages Pages, defaultHost, hostSetting string) Kind {
	kind := renewingKind(OAuthEndpoint{TokenURL: renewalTokenURL, ClientID: "app"}, hostSetting, Setting{Key: "host", Help: "h"})
	kind.Pages = pages
	kind.DefaultHost = defaultHost
	return kind
}

func TestValidateMatchesThePagesAndTheDefaultHostOfAKind(t *testing.T) {
	cases := []struct {
		name  string
		kind  Kind
		valid bool
	}{
		{"pages on an interactive kind", pagedKind(Pages{Install: testInstallPage, Revoke: testRevokePage}, "", ""), true},
		{"a default host with its host setting", pagedKind(Pages{}, "github.com", "host"), true},
		{"pages over http", pagedKind(Pages{Install: "http://github.com/apps/app"}, "", ""), false},
		{"revoke page without a host", pagedKind(Pages{Revoke: "github.com/settings"}, "", ""), false},
		{"default host without a host setting", pagedKind(Pages{}, "github.com", ""), false},
		{"default host not a host", pagedKind(Pages{}, "github.com/x", "host"), false},
		{"pages on a keys kind", Kind{SignIn: SignInKeys, Settings: []Setting{{Key: "token", Help: "h", Secret: true}}, Pages: Pages{Install: testInstallPage}}, false},
	}
	for _, tc := range cases {
		tc.kind.Name, tc.kind.Help = "kind", "h"
		connector := New(testFamily, []Kind{tc.kind}, newTestBucket, NewOperation(readSpec(), streaming("")))
		err := connector.Validate()
		if tc.valid != (err == nil) || (err != nil && !errors.Is(err, ErrSignInMismatch)) {
			t.Errorf("%s: Validate = %v, want valid %v", tc.name, err, tc.valid)
		}
	}
}

func TestForgeHostOfFollowsTheSettingThenTheDefault(t *testing.T) {
	kind := pagedKind(Pages{}, "github.com", "host")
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
			if !errors.Is(err, contracts.ErrInvalidForgeHost) {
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
	kind := pagedKind(Pages{}, "", "host")
	if _, err := kind.ForgeHostOf(make(map[string]string)); !errors.Is(err, contracts.ErrInvalidForgeHost) {
		t.Fatalf("a kind with no default host and no setting: err = %v, want ErrInvalidForgeHost", err)
	}
}
