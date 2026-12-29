package plugin

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestStatusDoesNotAffectDiscovery(t *testing.T) {
	r := &Registry{}
	r.Register(Plugin{Manifest: contracts.Manifest{Kind: "a", Category: contracts.CategoryBackend}})
	r.Register(Plugin{Manifest: contracts.Manifest{Kind: "b", Category: contracts.CategoryBackend, Status: contracts.StatusWIP}})
	if got := len(r.Backends()); got != 2 {
		t.Fatalf("Backends() = %d, want 2", got)
	}
}
