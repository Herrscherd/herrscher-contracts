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

func TestTheRegistryCollectsTheMemoryVerbsItsPluginsDeclare(t *testing.T) {
	var reg Registry
	run := func(context.Context, Memory, Input) (Result, error) { return Result{}, nil }
	restore, err := New("restore").Access(ResourceFolder, LevelWrite).Do(nil)
	if err != nil {
		t.Fatal(err)
	}
	verb := MemoryVerb{Cmd: restore, Run: run}
	reg.Register(Plugin{Manifest: Manifest{Kind: "orch", Category: CategoryOrchestrator}, MemoryVerbs: []MemoryVerb{verb}})
	reg.Register(Plugin{Manifest: Manifest{Kind: "gw", Category: CategoryGateway}})
	got := reg.MemoryVerbs()
	if len(got) != 1 || got[0].Cmd.Path[0] != "restore" {
		t.Fatalf("MemoryVerbs() = %+v, want the one verb the orchestrator declares", got)
	}
}
