package plugin

import (
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestRegistrySecretShapesCollectsEveryPluginInOrder(t *testing.T) {
	var registry Registry
	registry.Register(Plugin{Manifest: contracts.Manifest{Kind: "first"}, SecretShapes: []contracts.SecretShape{{Prefix: "aaa_"}}})
	registry.Register(Plugin{Manifest: contracts.Manifest{Kind: "bare"}})
	registry.Register(Plugin{Manifest: contracts.Manifest{Kind: "second"}, SecretShapes: []contracts.SecretShape{{Prefix: "bbb_"}, {Prefix: "ccc-"}}})

	want := []contracts.SecretShape{{Prefix: "aaa_"}, {Prefix: "bbb_"}, {Prefix: "ccc-"}}
	if got := registry.SecretShapes(); !slices.Equal(got, want) {
		t.Fatalf("SecretShapes() = %v, want %v", got, want)
	}
}

func TestRegistrySecretShapesIsEmptyWithoutPlugins(t *testing.T) {
	var registry Registry
	if got := registry.SecretShapes(); len(got) != 0 {
		t.Fatalf("SecretShapes() = %v, want none", got)
	}
}
