// Package plugin declares what a plugin is, the registry it joins, and the checks of what it declares.
package plugin

import (
	"context"
	"errors"
	"io/fs"
	"slices"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
	"github.com/Herrscherd/herrscher-contracts/command"
	"github.com/Herrscherd/herrscher-contracts/connector"
	"github.com/Herrscherd/herrscher-contracts/forge"
	"github.com/Herrscherd/herrscher-contracts/gateway"
	"github.com/Herrscherd/herrscher-contracts/memory"
)

// GatewaySet is the coherent channel a gateway plugin provides to the host: the outbound messaging port plus every port the daemon and bridge loops need, all built from one PluginConfig.
type GatewaySet struct {
	Gateway gateway.Gateway
	Reader  gateway.ChannelReader
	Admin   gateway.ChannelAdmin
	Prober  gateway.Prober
}

type (
	// GatewayFactory builds a live gateway from runtime config.
	GatewayFactory func(ctx context.Context, cfg contracts.PluginConfig) (GatewaySet, error)
	// BackendFactory builds a live backend from runtime config, registered the same way as a GatewayFactory.
	BackendFactory func(ctx context.Context, cfg contracts.PluginConfig) (backend.Backend, error)
	// MemoryFactory builds a live memory from runtime config, registered the same way as a GatewayFactory.
	MemoryFactory func(ctx context.Context, cfg contracts.PluginConfig) (memory.Memory, error)
	// OrchestratorFactory builds a session-scoped Orchestrator.
	OrchestratorFactory func(ctx context.Context, cfg contracts.PluginConfig, mem memory.Memory) (memory.Orchestrator, error)
	// SkillsFactory produces the plugin's playbook tree, one directory per skill.
	SkillsFactory func(ctx context.Context, cfg contracts.PluginConfig) (fs.FS, error)
	// CompactorFactory builds a compaction stage from runtime config, registered the same way as a GatewayFactory.
	CompactorFactory func(ctx context.Context, cfg contracts.PluginConfig) (backend.Compactor, error)
	// ForgeFactory builds the live forge of one forge host, registered the same way as a GatewayFactory.
	ForgeFactory func(ctx context.Context, cfg contracts.PluginConfig, host contracts.ForgeHost, creds forge.Credentials) (forge.Forge, error)
)

// Plugin is what a plugin declares about itself. UI is the plugin's own ui folder, nil when the plugin adds nothing to a client's interface: it holds [ui.DeclarationFile] and the [ui.IconDir] folder, and [LoadUI] reads it.
type Plugin struct {
	Manifest         contracts.Manifest
	Gateway          GatewayFactory
	Backend          BackendFactory
	Memory           MemoryFactory
	Orchestrator     OrchestratorFactory
	Compactor        CompactorFactory
	Forge            ForgeFactory
	ForgeDeclaration *forge.Declaration
	SecretShapes     []SecretShape
	Connector        *connector.Connector
	Declaration      *backend.Declaration
	Skills           SkillsFactory
	Discover         ModelDiscoverer
	Probe            contracts.HealthProber
	Limits           contracts.LimitReader
	Catalog          fs.FS
	MemoryCommands   MemoryCommands
	Setup            *SetupDeclaration
	UI               fs.FS
}

// CommandSource is an optional capability of a live plugin instance: the verbs it contributes to the daemon's own command registry.
type CommandSource interface {
	Commands() ([]command.Command, error)
}

// Registry collects plugins and queries them by category.
type Registry struct {
	plugins  []Plugin
	refusals []Refusal
}

// Refusal records a plugin Register refused, with the environment prefix it declared and the rule that prefix breaks.
type Refusal struct {
	Kind   string
	Prefix string
	Rule   EnvPrefixRule
}

// Register adds p to the registry, after the plugins registered before it.
func (r *Registry) Register(plugin Plugin) {
	for _, prefix := range plugin.Manifest.EnvPrefixes {
		var refused *EnvPrefixError
		if errors.As(ValidEnvPrefix(prefix), &refused) {
			r.refusals = append(r.refusals, Refusal{Kind: plugin.Manifest.Kind, Prefix: refused.Prefix, Rule: refused.Rule})
			return
		}
	}
	r.plugins = append(r.plugins, plugin)
}

// Refusals returns the plugins Register refused, so the host fails to start rather than run without them.
func (r *Registry) Refusals() []Refusal { return slices.Clone(r.refusals) }

// PreferBackend moves the backend plugins whose Manifest Kind is kind ahead of the others, keeping the registration order within each group.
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
	if plugin.Manifest.Category == contracts.CategoryBackend && plugin.Manifest.Kind == kind {
		return 0
	}
	return 1
}

// Plugins returns every registered plugin, in registration order as reordered by PreferBackend.
func (r *Registry) Plugins() []Plugin { return slices.Clone(r.plugins) }

func (r *Registry) byCategory(category contracts.Category) []Plugin {
	var out []Plugin
	for index := range r.plugins {
		if r.plugins[index].Manifest.Category == category {
			out = append(out, r.plugins[index])
		}
	}
	return out
}

// Gateways returns the registered plugins of the gateway category.
func (r *Registry) Gateways() []Plugin { return r.byCategory(contracts.CategoryGateway) }

// Backends returns the registered plugins of the backend category.
func (r *Registry) Backends() []Plugin { return r.byCategory(contracts.CategoryBackend) }

// Memories returns the registered plugins of the memory category.
func (r *Registry) Memories() []Plugin { return r.byCategory(contracts.CategoryMemory) }

// Orchestrators returns the registered plugins of the orchestrator category.
func (r *Registry) Orchestrators() []Plugin { return r.byCategory(contracts.CategoryOrchestrator) }

// Skills returns the plugins whose whole contribution is playbooks.
func (r *Registry) Skills() []Plugin { return r.byCategory(contracts.CategorySkills) }

// Compactors returns the registered plugins of the compactor category.
func (r *Registry) Compactors() []Plugin { return r.byCategory(contracts.CategoryCompactor) }

// Forges returns the registered plugins of the forge category.
func (r *Registry) Forges() []Plugin { return r.byCategory(contracts.CategoryForge) }

// SecretShapes returns the token forms every registered plugin declares, in registration order.
func (r *Registry) SecretShapes() []SecretShape {
	var out []SecretShape
	for index := range r.plugins {
		out = append(out, r.plugins[index].SecretShapes...)
	}
	return out
}

// Connectors returns the registered plugins that declare a connector family, whatever their category.
func (r *Registry) Connectors() []Plugin {
	var out []Plugin
	for index := range r.plugins {
		if r.plugins[index].Connector != nil {
			out = append(out, r.plugins[index])
		}
	}
	return out
}

// Default is the global registry plugins self-register into via init().
var Default Registry

// Register adds a plugin to the Default registry.
func Register(p Plugin) { Default.Register(p) }
