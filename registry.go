package contracts

import (
	"context"
	"io/fs"
	"slices"
)

// PluginConfig is the neutral settings bag a factory receives at startup. The
// host fills it from env > config.json; a plugin reads only the keys it knows
// (a Discord gateway "token", a Claude backend "cmd"/"model", …).
type PluginConfig struct{ Settings map[string]string }

// Get returns a setting (empty if absent), nil-map safe.
func (c PluginConfig) Get(key string) string {
	if c.Settings == nil {
		return ""
	}
	return c.Settings[key]
}

// GatewaySet is the coherent channel a gateway plugin provides to the host: the
// outbound messaging port plus every port the daemon and bridge loops need,
// all built from one PluginConfig. Optional ports (Reader, Admin, Prober) may be
// nil; the host degrades. This is what lets "add a plugin = blank import +
// rebuild": the host instantiates a GatewaySet from the registry and drives it
// without any plugin-specific wiring.
type GatewaySet struct {
	Gateway Gateway
	Reader  ChannelReader
	Admin   ChannelAdmin
	Prober  Prober
}

type (
	// GatewayFactory builds a live gateway from runtime config. Registering a factory
	// (not an instance) is what lets a plugin announce itself in init() before any
	// token or command is known, the xcaddy pattern.
	GatewayFactory func(ctx context.Context, cfg PluginConfig) (GatewaySet, error)
	// BackendFactory builds a live backend from runtime config, registered the same way
	// as a GatewayFactory.
	BackendFactory func(ctx context.Context, cfg PluginConfig) (Backend, error)
	// MemoryFactory builds a live memory from runtime config, registered the same way
	// as a GatewayFactory.
	MemoryFactory func(ctx context.Context, cfg PluginConfig) (Memory, error)
	// OrchestratorFactory builds a session-scoped Orchestrator. Unlike the other
	// factories it also receives the Memory port it composes (nil when no memory
	// is wired); the session name arrives via cfg (key "session").
	OrchestratorFactory func(ctx context.Context, cfg PluginConfig, mem Memory) (Orchestrator, error)
	// SkillsFactory produces the plugin's playbook tree, one directory per skill.
	// A factory and not a fixed tree so a plugin can decline: a playbook for a
	// tool this machine does not have would sit in every agent's context forever,
	// and only the plugin knows whether the tool is there. Returning an error
	// installs nothing and is reported, never fatal.
	SkillsFactory func(ctx context.Context, cfg PluginConfig) (fs.FS, error)
	// CompactorFactory builds a compaction stage from runtime config, registered the
	// same way as a GatewayFactory. The host calls it once, when a configuration
	// names the plugin's Kind in its stack, and shares the stage across sessions.
	CompactorFactory func(ctx context.Context, cfg PluginConfig) (Compactor, error)
	// ForgeFactory builds the live forge of one forge host, registered the same way
	// as a GatewayFactory. The host is the one instance the plugin serves, and the
	// credentials are the host's port: the plugin asks it for the token of that host
	// and never reads a secret from its own settings.
	ForgeFactory func(ctx context.Context, cfg PluginConfig, host ForgeHost, creds ForgeCredentials) (Forge, error)
)

// Plugin is what a plugin declares about itself. Exactly one *port* factory is
// non-nil, consistent with Manifest.Category. Except for CategorySkills, which
// has no port and declares none. Skills is orthogonal to all of that: any plugin
// may carry playbooks alongside the port it builds.
type Plugin struct {
	Manifest     Manifest
	Gateway      GatewayFactory
	Backend      BackendFactory
	Memory       MemoryFactory
	Orchestrator OrchestratorFactory
	Compactor    CompactorFactory
	Forge        ForgeFactory
	// Connector declares the connector of a [CategoryConnector] plugin: its
	// family, kinds, factory and operations. Unlike the other factories it is
	// read before any instance exists, since the host builds verbs, self tools
	// and approvals from the declarations alone. Nil for every other category.
	Connector *Connector
	// Skills builds the playbooks teaching an agent to use what this plugin
	// contributes, installed by the host only when the plugin is in the build,
	// so a Discord playbook never sits in the context of a machine that has no
	// Discord. The host calls it on its own, never through the port factory: a
	// gateway missing its credentials never instantiates, and it must still ship
	// its playbook. Nil when a plugin contributes none.
	Skills SkillsFactory
	// Discover lists the models the vendor serves now, when it can. Nil when
	// the backend has no listing: its static Manifest.Models stands alone.
	Discover ModelDiscoverer
	// Probe checks the health of the service the plugin fronts, for one account.
	// The host calls it on its own, without a live instance. Nil when the plugin
	// offers no check. Any category may set it.
	Probe HealthProber
	// Limits reads the vendor usage limits of one account. The host calls it on
	// its own, without a live instance. Nil when the backend offers no reading.
	// Only a backend sets it.
	Limits  LimitReader
	Catalog fs.FS
}

// CommandSource is an optional capability of a live plugin instance: the verbs
// it contributes to the daemon's own command registry. The host namespaces them
// under the plugin's Manifest Kind, so two gateways declaring the same path do
// not collide. A Cmd's Run may close over anything the plugin holds. The
// registry only ever sees a Cmd, which is what keeps the core agnostic.
type CommandSource interface {
	Commands() []Cmd
}

// Registry collects plugins and queries them by category. Plugins self-register
// into Default from their init(); the host queries it at startup. In Phase 1 the
// in-process registration becomes NATS self-registration with the same Manifest
// and the same query surface.
type Registry struct{ plugins []Plugin }

// Register adds p to the registry, after the plugins registered before it.
func (r *Registry) Register(p Plugin) { r.plugins = append(r.plugins, p) }

// PreferBackend moves the backend plugins whose Manifest Kind is kind ahead of
// the others, keeping the registration order within each group. Go initialises
// the plugin packages in the order of their import paths, so a host calls
// PreferBackend once at startup, before any lookup that takes the first
// registered backend, to name the backend that lookup resolves to.
// A plugin of another category is never moved, and an unknown or empty kind
// changes nothing. It reorders a copy, so a slice an earlier Plugins call
// returned keeps its order.
func (r *Registry) PreferBackend(kind string) {
	if kind == "" {
		return
	}
	reordered := slices.Clone(r.plugins)
	slices.SortStableFunc(reordered, func(left, right Plugin) int {
		return preferenceRank(left, kind) - preferenceRank(right, kind)
	})
	r.plugins = reordered
}

func preferenceRank(plugin Plugin, kind string) int {
	if plugin.Manifest.Category == CategoryBackend && plugin.Manifest.Kind == kind {
		return 0
	}
	return 1
}

// Plugins returns every registered plugin, in registration order as reordered
// by PreferBackend.
func (r *Registry) Plugins() []Plugin { return r.plugins }

func (r *Registry) byCategory(category Category) []Plugin {
	var out []Plugin
	for index := range r.plugins {
		if r.plugins[index].Manifest.Category == category {
			out = append(out, r.plugins[index])
		}
	}
	return out
}

// Gateways returns the registered plugins of the gateway category.
func (r *Registry) Gateways() []Plugin { return r.byCategory(CategoryGateway) }

// Backends returns the registered plugins of the backend category.
func (r *Registry) Backends() []Plugin { return r.byCategory(CategoryBackend) }

// Memories returns the registered plugins of the memory category.
func (r *Registry) Memories() []Plugin { return r.byCategory(CategoryMemory) }

// Orchestrators returns the registered plugins of the orchestrator category.
func (r *Registry) Orchestrators() []Plugin { return r.byCategory(CategoryOrchestrator) }

// Skills returns the plugins whose whole contribution is playbooks. A gateway
// that also carries a playbook is not one of them. It is reported by Gateways,
// and the host installs from every plugin carrying a non-nil Skills whatever its
// category.
func (r *Registry) Skills() []Plugin { return r.byCategory(CategorySkills) }

// Compactors returns the registered plugins of the compactor category.
func (r *Registry) Compactors() []Plugin { return r.byCategory(CategoryCompactor) }

// Forges returns the registered plugins of the forge category.
func (r *Registry) Forges() []Plugin { return r.byCategory(CategoryForge) }

// Connectors returns the registered plugins of the connector category.
func (r *Registry) Connectors() []Plugin { return r.byCategory(CategoryConnector) }

// Default is the global registry plugins self-register into via init(). Precedent
// in the stdlib: image.RegisterFormat, database/sql.Register. A blank import of a
// plugin package (in the host's generated plugins.go) triggers its init().
var Default Registry

// Register adds a plugin to the Default registry.
func Register(p Plugin) { Default.Register(p) }
