package plugin

import (
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestRegisteringAPluginRefusesAnEnvPrefixTyped(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "bad", Category: contracts.CategoryMemory, EnvPrefixes: []string{"HOME"}}})
	want := []Refusal{{Kind: "bad", Prefix: "HOME", Rule: contracts.EnvPrefixShape}}
	if got := reg.Refusals(); !slices.Equal(got, want) {
		t.Fatalf("Refusals() = %+v, want %+v", got, want)
	}
	if len(reg.Plugins()) != 0 {
		t.Fatal("a plugin with a refused prefix was registered anyway")
	}
}

func TestRegisteringAPluginWithValidPrefixesRefusesNothing(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "ok", Category: contracts.CategoryMemory, EnvPrefixes: []string{"OBSIDIAN_"}}})
	if got := reg.Refusals(); len(got) != 0 {
		t.Fatalf("Refusals() = %+v, want none", got)
	}
}
