package contracts

import (
	"slices"
	"testing"
)

func TestRegistrySecretShapesCollectsEveryPluginInOrder(t *testing.T) {
	var registry Registry
	registry.Register(Plugin{Manifest: Manifest{Kind: "first"}, SecretShapes: []SecretShape{{Prefix: "aaa_"}}})
	registry.Register(Plugin{Manifest: Manifest{Kind: "bare"}})
	registry.Register(Plugin{Manifest: Manifest{Kind: "second"}, SecretShapes: []SecretShape{{Prefix: "bbb_"}, {Prefix: "ccc-"}}})

	want := []SecretShape{{Prefix: "aaa_"}, {Prefix: "bbb_"}, {Prefix: "ccc-"}}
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
