package contracts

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
	// CategorySkills is a plugin that contributes only playbooks. It has no port
	// to build, so it declares no port factory. What it adds to a build is what
	// the agent is told it can do, which is worth being a plugin like the others:
	// installed, listed, versioned and removable by the same commands.
	CategorySkills Category = "skills"
	// CategoryCompactor is a plugin that offers a compaction stage, built by a
	// [CompactorFactory] and run by the host in the order its configuration lists
	// it. It is not a backend: it answers no prompt and is never a session vendor.
	CategoryCompactor Category = "compactor"
	// CategoryForge is a plugin that connects a code forge (GitHub, GitLab, Forgejo),
	// built by a [ForgeFactory] with the host's credentials and driven through [Forge].
	CategoryForge Category = "forge"
	// CategoryConnector is a plugin that connects an external capability an
	// agent reads from or acts on (a drive, a bucket, a calendar), declared by
	// a [Connector] whose operations the host turns into verbs, self tools,
	// access checks, approvals and journal entries.
	CategoryConnector Category = "connector"
)

// GateGrain is how finely a backend can enforce an approval policy on its own
// tool calls. It is declarative, and it sits on the manifest rather than behind
// a method because the host reads it before any backend exists: a session's
// gate has to be described to the operator at create time, and instantiating a
// backend to ask would mean spawning a vendor CLI to answer a question about a
// session that does not exist yet. Models is on the manifest for that same
// reason.
type GateGrain string

const (
	// GrainNone is the zero value: this backend enforces nothing. A session on
	// it runs ungated whatever the approval rules say, which is why the host
	// warns instead of pretending.
	GrainNone GateGrain = ""
	// GrainTool gates every tool call individually, which is the granularity
	// the approval rules are written against.
	GrainTool GateGrain = "tool"
)

// Capabilities are announced by a plugin. The degrading decorator reads them to
// fall back from unsupported actions. This is the single source of truth (no separate
// Capabilities() method on the port).
type Capabilities struct {
	Reactions   bool
	SelectMenus bool
	Replies     bool
	// Gate is how finely this backend enforces approvals. The zero value is
	// GrainNone, so every manifest that predates this field stays correct as
	// written: they enforce nothing, and that is the truth about them.
	Gate GateGrain
	// GateWhy is the one line an operator reads when Gate is GrainNone and they
	// asked for approvals anyway. It belongs to the plugin because the plugin is
	// what knows the reason. Empty for a backend that does gate.
	GateWhy string
	// Compactor is true when the live instance implements [Compactor], and it must
	// match that implementation. The host reads it before instantiating the plugin,
	// so a stage can be named and checked in a configuration without starting a
	// backend to ask. The host must report a plugin that declares it without
	// implementing Compactor, never ignore the mismatch silently.
	Compactor bool
	// HistoryEditor is true when the live instance implements [HistoryEditor], and
	// it must match that implementation, as Compactor does. The host reads it to
	// hand a compaction stage the session's history, and to know ahead of time that
	// a stage which edits the history has nothing to work on for this backend.
	HistoryEditor bool
	// DeferredTools is true when the backend can load its tool definitions on
	// demand through a tool search instead of sending every schema on each turn,
	// so the host may offer that as a per-agent switch. The zero value is false:
	// a backend that predates this field, or does not offer it, sends every
	// schema as before.
	DeferredTools bool
}

// Status is a plugin's own claim about its maturity. It exists so maturity is
// declared at the source rather than inferred by a reader from test coverage or
// the presence of a CI file. Two signals that had drifted apart in practice.
type Status string

const (
	// StatusLive is the zero value: a plugin that declares nothing is assumed
	// ready to run, which is what every plugin predating this field was.
	StatusLive Status = ""
	// StatusWIP compiles and registers, but a port it advertises may be
	// unimplemented or unstable.
	StatusWIP Status = "wip"
	// StatusExperimental is complete but unproven. Its shape may still change.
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

// Manifest is what a plugin announces about itself. In Phase 1 this becomes the
// payload of the NATS self-registration; the shape stays identical.
type Manifest struct {
	Kind         string
	Category     Category
	Capabilities Capabilities
	// Status is the plugin's maturity claim. The zero value means live, so
	// adding this field left every existing manifest correct as written.
	Status Status
	// Config declares every setting the plugin reads, with the env var it binds
	// from and whether it is required. The host resolves a PluginConfig from this
	// (see Resolve). It never needs to know a plugin's keys itself.
	Config []Setting
	// Models declares the models this backend knows how to run. Empty for
	// non-backend plugins. The host aggregates this field across all compiled
	// backends to form the catalog offered to the user. Without ever
	// instantiating a backend, which the app needs before a session exists.
	Models []ModelSpec
	// AttachmentHosts are the hostnames this gateway's Attachment URLs may point
	// at. Its own CDN, and nothing else. The host downloads those URLs, so it
	// pins them to an allowlist rather than fetching whatever a remote author put
	// in a message; declaring the list here is how it gets one without knowing
	// what a "Discord CDN" is. Empty means the gateway hands over no https
	// attachments, which is the safe default: nothing is downloaded.
	AttachmentHosts []string
}
