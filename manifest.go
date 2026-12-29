package contracts

import (
	"errors"
	"fmt"

	"github.com/Herrscherd/herrscher-contracts/internal/controlchar"
)

// Category names the role a plugin plays, and the registry queries plugins by it.
type Category string

const (
	// CategoryGateway is a plugin that connects a chat platform.
	CategoryGateway Category = "gateway"
	// CategoryBackend is a plugin that answers prompts with a model.
	CategoryBackend Category = "backend"
	// CategoryMemory is a plugin that stores and recalls memory nodes.
	CategoryMemory Category = "memory"
	// CategoryOrchestrator is a plugin that coordinates sessions and their subagents.
	CategoryOrchestrator Category = "orchestrator"
	// CategoryExtractor is a plugin that draws facts out of the turns an orchestrator observes.
	CategoryExtractor Category = "extractor"
	// CategorySkills is a plugin that contributes only playbooks.
	CategorySkills Category = "skills"
	// CategoryCompactor is a plugin that offers a compaction stage, built by a [plugin.CompactorFactory] and run by the host in the order its configuration lists it.
	CategoryCompactor Category = "compactor"
	// CategoryForge is a plugin that connects a code forge, built by a [plugin.ForgeFactory] with the host's credentials and driven through [forge.Forge].
	CategoryForge Category = "forge"
	// CategoryConnector is a plugin that connects an external capability an agent reads from or acts on, declared by a [connector.Connector] whose operations the host turns into verbs, self tools, access checks, approvals and journal entries.
	CategoryConnector Category = "connector"
)

// GateGrain is how finely a backend can enforce an approval policy on its own tool calls.
type GateGrain string

const (
	// GrainNone is the zero value: this backend enforces nothing.
	GrainNone GateGrain = ""
	// GrainTool gates every tool call individually, which is the granularity the approval rules are written against.
	GrainTool GateGrain = "tool"
)

// Capabilities are announced by a plugin.
type Capabilities struct {
	Reactions      bool
	SessionThreads bool
	SelectMenus    bool
	Replies        bool
	Gate           GateGrain
	GateWhy        string
	Compactor      bool
	HistoryEditor  bool
}

// Status is a plugin's own claim about its maturity.
type Status string

const (
	// StatusLive is the zero value: a plugin that declares nothing is assumed ready to run, which is what every plugin predating this field was.
	StatusLive Status = ""
	// StatusWIP compiles and registers, but a port it advertises may be unimplemented or unstable.
	StatusWIP Status = "wip"
	// StatusExperimental is complete but unproven.
	StatusExperimental Status = "experimental"
	// StatusDeprecated still works but is scheduled for removal.
	StatusDeprecated Status = "deprecated"
)

// String renders a Status for display, spelling out the zero value.
func (s Status) String() string {
	if s == StatusLive {
		return "live"
	}
	return string(s)
}

// Manifest is what a plugin announces about itself. DisplayName is the name a client shows for the plugin, such as Discord, ShortName is a shorter name for it, such as Claude for Claude Code, and Logo is the stable identifier of its logo, such as discord; each is empty when the plugin declares none, and the client then keeps its own fallback.
type Manifest struct {
	Kind            string
	DisplayName     string
	ShortName       string
	Logo            string
	Category        Category
	Capabilities    Capabilities
	Status          Status
	Config          []Setting
	AttachmentHosts []string
	EnvPrefixes     []string
	// Maker is the name of the publisher of the plugin, empty when it declares none.
	Maker string
	// Access is how the plugin's account is reached, empty when it declares none.
	Access AccessMode
}

// AccessMode is how a plugin's account is reached, closed to the values its constants name.
type AccessMode string

const (
	// AccessSubscription is an account signed in with a subscription.
	AccessSubscription AccessMode = "subscription"
	// AccessKey is an account reached with an API key.
	AccessKey AccessMode = "key"
	// AccessBoth is an account reached with either a subscription or an API key.
	AccessBoth AccessMode = "both"
)

// Errors returned by ValidateManifestFacts, matched with errors.Is.
var (
	ErrManifestAccess = errors.New("access is not subscription, key or both")
	ErrManifestMaker  = errors.New("maker contains a control character")
)

// ValidateManifestFacts checks the access mode and the maker a plugin declares, wrapping the matching sentinel error when one is refused.
func ValidateManifestFacts(manifest Manifest) error {
	switch manifest.Access {
	case "", AccessSubscription, AccessKey, AccessBoth:
	default:
		return fmt.Errorf("manifest %q, field Access: %w", manifest.Kind, ErrManifestAccess)
	}
	if controlchar.In(manifest.Maker) {
		return fmt.Errorf("manifest %q, field Maker: %w", manifest.Kind, ErrManifestMaker)
	}
	return nil
}
