package forge

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestSSHPortIsDroppedAndTheWebPortKept(t *testing.T) {
	ssh, err := ParseRepoRef("ssh://git@github.com:22/octo/hello")
	if err != nil {
		t.Fatalf("ParseRepoRef(ssh with port) error = %v, want none", err)
	}
	if ssh.Host() != mustParseForgeHost(t, "github.com") {
		t.Fatalf("ssh host = %q, want github.com: the port is the SSH service's", ssh.Host())
	}
	web, err := ParseRepoRef("https://github.com:443/octo/hello")
	if err != nil {
		t.Fatalf("ParseRepoRef(https with default port) error = %v, want none", err)
	}
	if web.Host() != mustParseForgeHost(t, "github.com") {
		t.Fatalf("https host = %q, want github.com: 443 is the default port", web.Host())
	}
}

func TestPort443IsDroppedInEveryForm(t *testing.T) {
	for _, text := range []string{
		"github.com:443/octo/hello",
		"https://github.com:443/octo/hello",
		"ssh://git@github.com:443/octo/hello",
	} {
		ref, err := ParseRepoRef(text)
		if err != nil {
			t.Fatalf("ParseRepoRef(%q) error = %v, want none", text, err)
		}
		if ref.Host() != mustParseForgeHost(t, "github.com") {
			t.Fatalf("ParseRepoRef(%q) host = %q, want github.com", text, ref.Host())
		}
	}
}

func mustParseForgeHost(t *testing.T, text string) contracts.ForgeHost {
	t.Helper()
	host, err := contracts.ParseForgeHost(text)
	if err != nil {
		t.Fatalf("ParseForgeHost(%q) error = %v", text, err)
	}
	return host
}
