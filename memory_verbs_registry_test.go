package contracts

import (
	"context"
	"testing"
)

func TestTheRegistryCollectsTheEnvPrefixesItsPluginsDeclare(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: Manifest{Kind: "memory-a", Category: CategoryMemory, EnvPrefixes: []string{"OBSIDIAN_"}}})
	reg.Register(Plugin{Manifest: Manifest{Kind: "compactor-a", Category: CategoryCompactor, EnvPrefixes: []string{"JEV_"}}})
	reg.Register(Plugin{Manifest: Manifest{Kind: "gw", Category: CategoryGateway}})
	got := reg.EnvPrefixes()
	if len(got) != 2 || got[0] != "OBSIDIAN_" || got[1] != "JEV_" {
		t.Fatalf("EnvPrefixes() = %v, want the prefixes declared by the plugins in order", got)
	}
}

func TestTheRegistryCollectsTheMemoryCommandsItsPluginsDeclare(t *testing.T) {
	var reg Registry
	memory, err := ParseName("memory")
	if err != nil {
		t.Fatal(err)
	}
	factory := func(MemoryLender) ([]FamilyNode, error) {
		return []FamilyNode{Family(memory, RoleOperator)}, nil
	}
	reg.Register(Plugin{Manifest: Manifest{Kind: "orch", Category: CategoryOrchestrator}, MemoryCommands: factory})
	reg.Register(Plugin{Manifest: Manifest{Kind: "gw", Category: CategoryGateway}})
	got := reg.MemoryCommands()
	if len(got) != 1 {
		t.Fatalf("MemoryCommands() has %d factories, want the one the orchestrator declares", len(got))
	}
	families, err := got[0](func(context.Context, func(Memory) (Result, error)) (Result, error) { return Result{}, nil })
	if err != nil || len(families) != 1 || families[0].name.String() != "memory" {
		t.Fatalf("factory = %v, %v, want the memory family", families, err)
	}
}
