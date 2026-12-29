package forge

import (
	"errors"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/echotest"
)

func TestRequireRepoHostRefusesAWrongHostWithoutEchoingTheRepository(t *testing.T) {
	host, err := contracts.ParseForgeHost("gitlab.example.com")
	if err != nil {
		t.Fatalf("ParseForgeHost: %v", err)
	}
	repo, err := ParseRepoRef("github.com/" + receivedProbe + "/hello")
	if err != nil {
		t.Fatalf("ParseRepoRef: %v", err)
	}
	err = RequireRepoHost(host, repo)
	if !errors.Is(err, ErrWrongHost) {
		t.Fatalf("error = %v, want ErrWrongHost", err)
	}
	echotest.RequireNoSecretFragment(t, err.Error(), receivedProbe)
}
