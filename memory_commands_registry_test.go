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

func TestTheRegistryKeepsTheMemoryCommandsInRegistrationOrder(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: Manifest{Kind: "orch", Category: CategoryOrchestrator}, MemoryCommands: memoryFactory(t, "memory")})
	reg.Register(Plugin{Manifest: Manifest{Kind: "gw", Category: CategoryGateway}})
	reg.Register(Plugin{Manifest: Manifest{Kind: "skills", Category: CategoryOrchestrator}, MemoryCommands: memoryFactory(t, "skill")})
	got := reg.MemoryCommands()
	if len(got) != 2 {
		t.Fatalf("MemoryCommands() has %d factories, want the two the plugins declare", len(got))
	}
	first := familyNamesOf(t, got[0])
	second := familyNamesOf(t, got[1])
	if len(first) != 1 || first[0] != "memory" || len(second) != 1 || second[0] != "skill" {
		t.Fatalf("factories answered %v then %v, want memory then skill in registration order", first, second)
	}
}

func TestTheRegistryHandsTheLenderToTheFactoryUnchanged(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: Manifest{Kind: "orch", Category: CategoryOrchestrator}, MemoryCommands: memoryFactory(t, "memory")})
	factory := reg.MemoryCommands()[0]
	calls := 0
	lend := func(_ context.Context, use func(Memory) (Result, error)) (Result, error) {
		calls++
		return use(nil)
	}
	if _, err := factory(lend); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("the lender was called %d times through the factory, want 1", calls)
	}
}

func memoryFactory(t *testing.T, family string) MemoryCommands {
	t.Helper()
	name := nodeName(t, family)
	return func(lend MemoryLender) ([]FamilyNode, error) {
		if _, err := lend(context.Background(), func(Memory) (Result, error) { return Result{}, nil }); err != nil {
			return nil, err
		}
		return []FamilyNode{Family(name, RoleOperator, Leaf(nodeName(t, "put"), EffectWrite, nop))}, nil
	}
}

func familyNamesOf(t *testing.T, factory MemoryCommands) []string {
	t.Helper()
	families, err := factory(func(_ context.Context, use func(Memory) (Result, error)) (Result, error) { return use(nil) })
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for index := range families {
		var tree Tree
		if err := tree.Insert(Native(), families[index]); err != nil {
			t.Fatal(err)
		}
		names = append(names, tree.Specs()[0].Path[0])
	}
	return names
}
