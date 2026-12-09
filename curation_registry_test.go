package contracts

import (
	"context"
	"testing"
)

type stubCuration struct{}

func (stubCuration) Restore(context.Context, Memory, string, bool) (string, error) { return "", nil }
func (stubCuration) ApproveSkill(context.Context, Memory, string, bool) error      { return nil }
func (stubCuration) Approved(Node) bool                                            { return false }

func TestTheRegistryOffersTheCurationOfItsOrchestrator(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: Manifest{Kind: "memory", Category: CategoryMemory}})
	if _, ok := reg.CurationOf(); ok {
		t.Fatal("CurationOf() found a curation where no orchestrator declares one")
	}
	reg.Register(Plugin{Manifest: Manifest{Kind: "orch", Category: CategoryOrchestrator}, Curation: stubCuration{}})
	if _, ok := reg.CurationOf(); !ok {
		t.Fatal("CurationOf() = false, want the curation the orchestrator declares")
	}
}

func TestTheRegistryCollectsTheEnvPrefixesItsPluginsDeclare(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: Manifest{Kind: "obsidian", Category: CategoryMemory, EnvPrefixes: []string{"OBSIDIAN_"}}})
	reg.Register(Plugin{Manifest: Manifest{Kind: "jev", Category: CategoryCompactor, EnvPrefixes: []string{"JEV_"}}})
	reg.Register(Plugin{Manifest: Manifest{Kind: "gw", Category: CategoryGateway}})
	got := reg.EnvPrefixes()
	if len(got) != 2 || got[0] != "OBSIDIAN_" || got[1] != "JEV_" {
		t.Fatalf("EnvPrefixes() = %v, want the prefixes declared by the plugins in order", got)
	}
}
