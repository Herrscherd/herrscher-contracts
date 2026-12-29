package plugin

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
	"github.com/Herrscherd/herrscher-contracts/connector"
	"github.com/Herrscherd/herrscher-contracts/forge"
	"github.com/Herrscherd/herrscher-contracts/memory"
)

var errStubFactory = errors.New("stub factory is never invoked by this test")

func TestRegistryFiltersByCategory(t *testing.T) {
	var r Registry
	if len(r.Plugins()) != 0 {
		t.Fatalf("fresh registry should be empty")
	}
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "discord", Category: contracts.CategoryGateway},
		Gateway:  func(context.Context, contracts.PluginConfig) (GatewaySet, error) { return GatewaySet{}, nil },
	})
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "alpha", Category: contracts.CategoryBackend},
		Backend:  func(context.Context, contracts.PluginConfig) (backend.Backend, error) { return nil, errStubFactory },
	})

	if got := r.Gateways(); len(got) != 1 || got[0].Manifest.Kind != "discord" {
		t.Fatalf("Gateways() did not isolate the gateway plugin: %+v", got)
	}
	if got := r.Backends(); len(got) != 1 || got[0].Manifest.Kind != "alpha" {
		t.Fatalf("Backends() did not isolate the backend plugin: %+v", got)
	}
}

func TestDefaultRegistryRegister(t *testing.T) {
	saved := Default
	t.Cleanup(func() { Default = saved })
	before := len(Default.Plugins())
	Register(Plugin{Manifest: contracts.Manifest{Kind: "x", Category: contracts.CategoryGateway}})
	if len(Default.Plugins()) != before+1 {
		t.Fatalf("Register did not append to Default")
	}
}

func TestRegistryIsolatesMemory(t *testing.T) {
	var r Registry
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "obsidian", Category: contracts.CategoryMemory},
		Memory:   func(context.Context, contracts.PluginConfig) (memory.Memory, error) { return nil, errStubFactory },
	})
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "alpha", Category: contracts.CategoryBackend},
		Backend:  func(context.Context, contracts.PluginConfig) (backend.Backend, error) { return nil, errStubFactory },
	})

	got := r.Memories()
	if len(got) != 1 || got[0].Manifest.Kind != "obsidian" {
		t.Fatalf("Memories() did not isolate the memory plugin: %+v", got)
	}
	if len(r.Backends()) != 1 {
		t.Fatalf("Backends() should still see exactly one backend")
	}
}

func TestRegistryIsolatesSkills(t *testing.T) {
	var r Registry
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "superset", Category: contracts.CategorySkills},
		Skills: func(context.Context, contracts.PluginConfig) (fs.FS, error) {
			return fstest.MapFS{"demo/SKILL.md": &fstest.MapFile{Data: []byte("# demo")}}, nil
		},
	})
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "alpha", Category: contracts.CategoryBackend},
		Backend:  func(context.Context, contracts.PluginConfig) (backend.Backend, error) { return nil, errStubFactory },
	})

	got := r.Skills()
	if len(got) != 1 || got[0].Manifest.Kind != "superset" {
		t.Fatalf("Skills() did not isolate the skills plugin: %+v", got)
	}
	if got[0].Gateway != nil || got[0].Backend != nil || got[0].Memory != nil || got[0].Orchestrator != nil {
		t.Error("a skills plugin sets no port factory")
	}
	if len(r.Backends()) != 1 {
		t.Fatalf("Backends() should still see exactly one backend")
	}
}

func TestAGatewayMayAlsoCarrySkills(t *testing.T) {
	var r Registry
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "chat", Category: contracts.CategoryGateway},
		Gateway:  func(context.Context, contracts.PluginConfig) (GatewaySet, error) { return GatewaySet{}, nil },
		Skills: func(context.Context, contracts.PluginConfig) (fs.FS, error) {
			return fstest.MapFS{"chat/SKILL.md": &fstest.MapFile{Data: []byte("# chat")}}, nil
		},
	})
	if len(r.Skills()) != 0 {
		t.Error("Skills() reports the skills category, not every plugin that carries a playbook")
	}
	gws := r.Gateways()
	if len(gws) != 1 || gws[0].Skills == nil {
		t.Fatalf("a gateway carrying skills is still a gateway that carries skills: %+v", gws)
	}
}

func TestRegistryIsolatesCompactors(t *testing.T) {
	var r Registry
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "alpha", Category: contracts.CategoryBackend, Capabilities: contracts.Capabilities{Compactor: true}},
		Backend:  func(context.Context, contracts.PluginConfig) (backend.Backend, error) { return nil, errStubFactory },
	})
	r.Register(Plugin{
		Manifest:  contracts.Manifest{Kind: "jev", Category: contracts.CategoryCompactor, Capabilities: contracts.Capabilities{Compactor: true}},
		Compactor: func(context.Context, contracts.PluginConfig) (backend.Compactor, error) { return nil, errStubFactory },
	})
	if got := r.Compactors(); len(got) != 1 || got[0].Manifest.Kind != "jev" {
		t.Fatalf("Compactors() = %+v, want only the jev stage", got)
	}
	if got := r.Backends(); len(got) != 1 || got[0].Manifest.Kind != "alpha" {
		t.Fatalf("Backends() = %+v, want the stage left out of the vendors", got)
	}
}

type stubForgeCredentials struct{ name string }

func (*stubForgeCredentials) Token(context.Context, contracts.ForgeHost) (forge.Token, error) {
	return forge.Token{}, forge.ErrNotConnected
}

func (*stubForgeCredentials) Invalidate(context.Context, contracts.ForgeHost) {}

func TestRegistryIsolatesForges(t *testing.T) {
	var r Registry
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "github", Category: contracts.CategoryForge},
		Forge: func(context.Context, contracts.PluginConfig, contracts.ForgeHost, forge.Credentials) (forge.Forge, error) {
			return nil, errStubFactory
		},
	})
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "alpha", Category: contracts.CategoryBackend},
		Backend:  func(context.Context, contracts.PluginConfig) (backend.Backend, error) { return nil, errStubFactory },
	})
	got := r.Forges()
	if len(got) != 1 || got[0].Manifest.Kind != "github" {
		t.Fatalf("Forges() = %+v, want only the github forge", got)
	}
}

func TestForgeFactoryReceivesTheHostCredentials(t *testing.T) {
	var received forge.Credentials
	var receivedHost contracts.ForgeHost
	var r Registry
	r.Register(Plugin{
		Manifest: contracts.Manifest{Kind: "github", Category: contracts.CategoryForge},
		Forge: func(_ context.Context, _ contracts.PluginConfig, host contracts.ForgeHost, creds forge.Credentials) (forge.Forge, error) {
			receivedHost = host
			received = creds
			return nil, errStubFactory
		},
	})
	creds := &stubForgeCredentials{name: "host"}
	host := mustParseForgeHost(t, "github.com")
	if _, err := r.Forges()[0].Forge(context.Background(), contracts.PluginConfig{}, host, creds); !errors.Is(err, errStubFactory) {
		t.Fatalf("factory error = %v, want the stub error", err)
	}
	if receivedHost != host {
		t.Fatalf("factory received host %q, want %q", receivedHost, host)
	}
	if received != creds {
		t.Fatalf("factory received %v, want the host credentials it was given", received)
	}
}

func TestPreferBackendPutsTheNamedBackendFirstAndKeepsTheRestInOrder(t *testing.T) {
	var reg Registry
	for _, kind := range []string{"delta", "alpha", "beta", "gamma"} {
		reg.Register(Plugin{Manifest: contracts.Manifest{Kind: kind, Category: contracts.CategoryBackend}})
	}
	reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "terminal", Category: contracts.CategoryGateway}})
	reg.PreferBackend("alpha")
	var kinds []string
	for _, plugin := range reg.Plugins() {
		kinds = append(kinds, plugin.Manifest.Kind)
	}
	if want := []string{"alpha", "delta", "beta", "gamma", "terminal"}; !slices.Equal(kinds, want) {
		t.Fatalf("order = %v, want %v", kinds, want)
	}
}

func TestPreferBackendWithAnUnknownOrEmptyKindKeepsTheOrder(t *testing.T) {
	for _, kind := range []string{"", "omega"} {
		var reg Registry
		reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "b", Category: contracts.CategoryBackend}})
		reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "a", Category: contracts.CategoryBackend}})
		reg.PreferBackend(kind)
		if first := reg.Backends()[0].Manifest.Kind; first != "b" {
			t.Fatalf("PreferBackend(%q) moved %q first", kind, first)
		}
	}
}

func TestPreferBackendNeverMovesAPluginOfAnotherCategory(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "discord", Category: contracts.CategoryGateway}})
	reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "telegram", Category: contracts.CategoryGateway}})
	reg.PreferBackend("telegram")
	if first := reg.Gateways()[0].Manifest.Kind; first != "discord" {
		t.Fatalf("PreferBackend moved the gateway %q first", first)
	}
}

func TestPreferBackendLeavesAnEarlierPluginsSliceInItsOrder(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "delta", Category: contracts.CategoryBackend}})
	reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "alpha", Category: contracts.CategoryBackend}})
	before := reg.Plugins()
	reg.PreferBackend("alpha")
	if before[0].Manifest.Kind != "delta" || reg.Plugins()[0].Manifest.Kind != "alpha" {
		t.Fatalf("earlier slice starts with %q and the registry with %q", before[0].Manifest.Kind, reg.Plugins()[0].Manifest.Kind)
	}
}

func TestConnectorsIncludeAFamilyDeclaredByAPluginOfAnotherCategory(t *testing.T) {
	var r Registry
	family := connector.New("github", []connector.Kind{{Name: "github"}}, func(context.Context, connector.Config, connector.Secrets) (struct{}, error) {
		return struct{}{}, nil
	})
	r.Register(Plugin{Manifest: contracts.Manifest{Kind: "github", Category: contracts.CategoryForge}, Connector: family})
	r.Register(Plugin{Manifest: contracts.Manifest{Kind: "alpha", Category: contracts.CategoryBackend}})
	got := r.Connectors()
	if len(got) != 1 || got[0].Manifest.Kind != "github" {
		t.Fatalf("Connectors() = %+v, want only the github family", got)
	}
}

func TestRegistryPluginsReturnsACopy(t *testing.T) {
	var r Registry
	r.Register(Plugin{Manifest: contracts.Manifest{Kind: "discord", Category: contracts.CategoryGateway}})
	r.Register(Plugin{Manifest: contracts.Manifest{Kind: "alpha", Category: contracts.CategoryBackend}})
	got := r.Plugins()
	got[0].Manifest.Kind = "changed"
	got[1] = Plugin{}
	if kind := r.Plugins()[0].Manifest.Kind; kind != "discord" {
		t.Fatalf("mutating Plugins() changed the registry: first kind is %q", kind)
	}
	if kind := r.Plugins()[1].Manifest.Kind; kind != "alpha" {
		t.Fatalf("replacing an entry of Plugins() changed the registry: second kind is %q", kind)
	}
}
