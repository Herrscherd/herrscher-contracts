package contracts

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"
)

var errStubFactory = errors.New("stub factory is never invoked by this test")

func TestRegistryFiltersByCategory(t *testing.T) {
	var r Registry
	if len(r.Plugins()) != 0 {
		t.Fatalf("fresh registry should be empty")
	}
	r.Register(Plugin{
		Manifest: Manifest{Kind: "discord", Category: CategoryGateway},
		Gateway:  func(context.Context, PluginConfig) (GatewaySet, error) { return GatewaySet{}, nil },
	})
	r.Register(Plugin{
		Manifest: Manifest{Kind: "alpha", Category: CategoryBackend},
		Backend:  func(context.Context, PluginConfig) (Backend, error) { return nil, errStubFactory },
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
	Register(Plugin{Manifest: Manifest{Kind: "x", Category: CategoryGateway}})
	if len(Default.Plugins()) != before+1 {
		t.Fatalf("Register did not append to Default")
	}
}

func TestPluginConfigGet(t *testing.T) {
	var zero PluginConfig
	if zero.Get("missing") != "" {
		t.Fatalf("nil-map Get should be empty")
	}
	c := PluginConfig{Settings: map[string]string{"token": "abc"}}
	if c.Get("token") != "abc" {
		t.Fatalf("Get returned wrong value")
	}
}

func TestRegistryIsolatesMemory(t *testing.T) {
	var r Registry
	r.Register(Plugin{
		Manifest: Manifest{Kind: "obsidian", Category: CategoryMemory},
		Memory:   func(context.Context, PluginConfig) (Memory, error) { return nil, errStubFactory },
	})
	r.Register(Plugin{
		Manifest: Manifest{Kind: "alpha", Category: CategoryBackend},
		Backend:  func(context.Context, PluginConfig) (Backend, error) { return nil, errStubFactory },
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
		Manifest: Manifest{Kind: "superset", Category: CategorySkills},
		Skills: func(context.Context, PluginConfig) (fs.FS, error) {
			return fstest.MapFS{"demo/SKILL.md": &fstest.MapFile{Data: []byte("# demo")}}, nil
		},
	})
	r.Register(Plugin{
		Manifest: Manifest{Kind: "alpha", Category: CategoryBackend},
		Backend:  func(context.Context, PluginConfig) (Backend, error) { return nil, errStubFactory },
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
		Manifest: Manifest{Kind: "chat", Category: CategoryGateway},
		Gateway:  func(context.Context, PluginConfig) (GatewaySet, error) { return GatewaySet{}, nil },
		Skills: func(context.Context, PluginConfig) (fs.FS, error) {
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
		Manifest: Manifest{Kind: "alpha", Category: CategoryBackend, Capabilities: Capabilities{Compactor: true}},
		Backend:  func(context.Context, PluginConfig) (Backend, error) { return nil, errStubFactory },
	})
	r.Register(Plugin{
		Manifest:  Manifest{Kind: "jev", Category: CategoryCompactor, Capabilities: Capabilities{Compactor: true}},
		Compactor: func(context.Context, PluginConfig) (Compactor, error) { return nil, errStubFactory },
	})
	if got := r.Compactors(); len(got) != 1 || got[0].Manifest.Kind != "jev" {
		t.Fatalf("Compactors() = %+v, want only the jev stage", got)
	}
	if got := r.Backends(); len(got) != 1 || got[0].Manifest.Kind != "alpha" {
		t.Fatalf("Backends() = %+v, want the stage left out of the vendors", got)
	}
}

type stubForgeCredentials struct{ name string }

func (*stubForgeCredentials) Token(context.Context, ForgeHost) (ForgeToken, error) {
	return ForgeToken{}, ErrForgeNotConnected
}

func (*stubForgeCredentials) Invalidate(context.Context, ForgeHost) {}

func TestRegistryIsolatesForges(t *testing.T) {
	var r Registry
	r.Register(Plugin{
		Manifest: Manifest{Kind: "github", Category: CategoryForge},
		Forge: func(context.Context, PluginConfig, ForgeHost, ForgeCredentials) (Forge, error) {
			return nil, errStubFactory
		},
	})
	r.Register(Plugin{
		Manifest: Manifest{Kind: "alpha", Category: CategoryBackend},
		Backend:  func(context.Context, PluginConfig) (Backend, error) { return nil, errStubFactory },
	})
	got := r.Forges()
	if len(got) != 1 || got[0].Manifest.Kind != "github" {
		t.Fatalf("Forges() = %+v, want only the github forge", got)
	}
}

func TestForgeFactoryReceivesTheHostCredentials(t *testing.T) {
	var received ForgeCredentials
	var receivedHost ForgeHost
	var r Registry
	r.Register(Plugin{
		Manifest: Manifest{Kind: "github", Category: CategoryForge},
		Forge: func(_ context.Context, _ PluginConfig, host ForgeHost, creds ForgeCredentials) (Forge, error) {
			receivedHost = host
			received = creds
			return nil, errStubFactory
		},
	})
	creds := &stubForgeCredentials{name: "host"}
	host := mustParseForgeHost(t, "github.com")
	if _, err := r.Forges()[0].Forge(context.Background(), PluginConfig{}, host, creds); !errors.Is(err, errStubFactory) {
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
		reg.Register(Plugin{Manifest: Manifest{Kind: kind, Category: CategoryBackend}})
	}
	reg.Register(Plugin{Manifest: Manifest{Kind: "terminal", Category: CategoryGateway}})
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
		reg.Register(Plugin{Manifest: Manifest{Kind: "b", Category: CategoryBackend}})
		reg.Register(Plugin{Manifest: Manifest{Kind: "a", Category: CategoryBackend}})
		reg.PreferBackend(kind)
		if first := reg.Backends()[0].Manifest.Kind; first != "b" {
			t.Fatalf("PreferBackend(%q) moved %q first", kind, first)
		}
	}
}

func TestPreferBackendNeverMovesAPluginOfAnotherCategory(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: Manifest{Kind: "discord", Category: CategoryGateway}})
	reg.Register(Plugin{Manifest: Manifest{Kind: "telegram", Category: CategoryGateway}})
	reg.PreferBackend("telegram")
	if first := reg.Gateways()[0].Manifest.Kind; first != "discord" {
		t.Fatalf("PreferBackend moved the gateway %q first", first)
	}
}

func TestPreferBackendLeavesAnEarlierPluginsSliceInItsOrder(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: Manifest{Kind: "delta", Category: CategoryBackend}})
	reg.Register(Plugin{Manifest: Manifest{Kind: "alpha", Category: CategoryBackend}})
	before := reg.Plugins()
	reg.PreferBackend("alpha")
	if before[0].Manifest.Kind != "delta" || reg.Plugins()[0].Manifest.Kind != "alpha" {
		t.Fatalf("earlier slice starts with %q and the registry with %q", before[0].Manifest.Kind, reg.Plugins()[0].Manifest.Kind)
	}
}

func TestConnectorsIncludeAFamilyDeclaredByAPluginOfAnotherCategory(t *testing.T) {
	var r Registry
	family := NewConnector("github", []ConnectorKind{{Name: "github"}}, func(context.Context, ConnectorConfig, ConnectorSecrets) (struct{}, error) {
		return struct{}{}, nil
	})
	r.Register(Plugin{Manifest: Manifest{Kind: "github", Category: CategoryForge}, Connector: family})
	r.Register(Plugin{Manifest: Manifest{Kind: "alpha", Category: CategoryBackend}})
	got := r.Connectors()
	if len(got) != 1 || got[0].Manifest.Kind != "github" {
		t.Fatalf("Connectors() = %+v, want only the github family", got)
	}
}

func TestRegistryPluginsReturnsACopy(t *testing.T) {
	var r Registry
	r.Register(Plugin{Manifest: Manifest{Kind: "discord", Category: CategoryGateway}})
	r.Register(Plugin{Manifest: Manifest{Kind: "alpha", Category: CategoryBackend}})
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
