package command

import (
	"context"
	"slices"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Definition holds the properties a node may set, each one recording whether the node set it so that an unset property is inherited.
type Definition struct {
	role        optional[contracts.Role]
	sessions    optional[SessionAccess]
	stewards    optional[SessionAccess]
	access      optional[contracts.Resource]
	reach       optional[contracts.UIReach]
	tool        optional[bool]
	plugins     optional[bool]
	daemon      optional[Daemon]
	stateLocked optional[bool]
	reconciled  optional[bool]
	announced   optional[bool]
	roleRefusal optional[string]
	identified  optional[bool]
}

func (d Definition) over(parent Definition) Definition {
	return Definition{
		role:        d.role.or(parent.role),
		sessions:    d.sessions.or(parent.sessions),
		stewards:    d.stewards.or(parent.stewards),
		access:      d.access.or(parent.access),
		reach:       d.reach.or(parent.reach),
		tool:        d.tool.or(parent.tool),
		plugins:     d.plugins.or(parent.plugins),
		daemon:      d.daemon.or(parent.daemon),
		stateLocked: d.stateLocked.or(parent.stateLocked),
		reconciled:  d.reconciled.or(parent.reconciled),
		announced:   d.announced.or(parent.announced),
		roleRefusal: d.roleRefusal.or(parent.roleRefusal),
		identified:  d.identified.or(parent.identified),
	}
}

type leafFacts struct {
	self           optional[bool]
	sessionRefusal optional[string]
	lifecycle      optional[bool]
	unnamed        optional[bool]
	restarts       optional[bool]
	acrossPersons  optional[bool]
	answers        optional[bool]
	wait           optional[time.Duration]
	bound          optional[time.Duration]
	exitIsVerdict  optional[bool]
	humanDecides   optional[func([]string) bool]
	core           optional[bool]
	sessionParam   optional[string]
}

func (f leafFacts) effectiveBound() time.Duration {
	return f.bound.or(some(DefaultBound)).value
}

// Command is a node a family takes as a child: a group or a leaf.
type Command interface{ command() }

// TreeNode is a node mounted at the top of a tree: a family or a leaf.
type TreeNode interface{ node() }

// FamilyNode is the top of a command tree: a family with a required role, whose commands are groups or leaves.
type FamilyNode struct {
	def      Definition
	name     Name
	commands []Command
}

// GroupNode is a second level of a command tree: a set of leaves under a name.
type GroupNode struct {
	def  Definition
	name Name
	subs []LeafNode
}

// LeafNode is an executable command with its effect, its handler and its parameters.
type LeafNode struct {
	def    Definition
	leaf   leafFacts
	name   Name
	effect contracts.Effect
	help   string
	params paramSet
	run    func(context.Context, Input) (contracts.Result, error)
}

func (FamilyNode) node() {}

func (LeafNode) node() {}

func (LeafNode) command() {}

func (GroupNode) command() {}

// Family returns a top-level family with its role and its commands, which must name at least one.
func Family(name Name, role contracts.Role, commands ...Command) FamilyNode {
	return FamilyNode{def: Definition{role: some(role)}, name: name, commands: slices.Clone(commands)}
}

// Group returns a second level group of leaves, which must name at least one.
func Group(name Name, subs ...LeafNode) GroupNode {
	return GroupNode{name: name, subs: slices.Clone(subs)}
}

// Leaf returns an executable command with its effect and its handler.
func Leaf(name Name, effect contracts.Effect, run func(context.Context, Input) (contracts.Result, error)) LeafNode {
	return LeafNode{name: name, effect: effect, run: run}
}

// Role sets the lowest role that may run the family's commands, inherited by those that set none.
func (f FamilyNode) Role(role contracts.Role) FamilyNode { f.def.role = some(role); return f }

// Sessions sets what agent sessions may do with the family's commands.
func (f FamilyNode) Sessions(access SessionAccess) FamilyNode {
	f.def.sessions = some(access)
	return f
}

// Stewards sets what steward sessions may do with the family's commands.
func (f FamilyNode) Stewards(access SessionAccess) FamilyNode {
	f.def.stewards = some(access)
	return f
}

// Access sets the resource the family's commands touch.
func (f FamilyNode) Access(resource contracts.Resource) FamilyNode {
	f.def.access = some(resource)
	return f
}

// Reach sets which plugin interfaces may use the family's commands.
func (f FamilyNode) Reach(reach contracts.UIReach) FamilyNode { f.def.reach = some(reach); return f }

// Tool sets whether the family's commands are offered to agents as tools.
func (f FamilyNode) Tool(tool bool) FamilyNode { f.def.tool = some(tool); return f }

// Plugins sets whether plugins may contribute commands under the family.
func (f FamilyNode) Plugins(open bool) FamilyNode { f.def.plugins = some(open); return f }

// Daemon sets where the family's commands run.
func (f FamilyNode) Daemon(daemon Daemon) FamilyNode { f.def.daemon = some(daemon); return f }

// StateLocked sets whether the family's commands wait for the state lock held by another process.
func (f FamilyNode) StateLocked(locked bool) FamilyNode { f.def.stateLocked = some(locked); return f }

// Reconciled sets whether the family's commands are reconciled with the state.
func (f FamilyNode) Reconciled(reconciled bool) FamilyNode {
	f.def.reconciled = some(reconciled)
	return f
}

// Announced sets whether the family's commands are announced to the session that runs them.
func (f FamilyNode) Announced(announced bool) FamilyNode { f.def.announced = some(announced); return f }

// RoleRefusal sets the catalog key of the refusal shown to a caller without a role.
func (f FamilyNode) RoleRefusal(key string) FamilyNode { f.def.roleRefusal = some(key); return f }

// Identified sets whether the family's commands refuse a caller that names no identity even when they only read. A command that writes always refuses one.
func (f FamilyNode) Identified(identified bool) FamilyNode {
	f.def.identified = some(identified)
	return f
}

// Role sets the lowest role that may run the group's leaves.
func (g GroupNode) Role(role contracts.Role) GroupNode { g.def.role = some(role); return g }

// Sessions sets what agent sessions may do with the group's leaves.
func (g GroupNode) Sessions(access SessionAccess) GroupNode { g.def.sessions = some(access); return g }

// Stewards sets what steward sessions may do with the group's leaves.
func (g GroupNode) Stewards(access SessionAccess) GroupNode { g.def.stewards = some(access); return g }

// Access sets the resource the group's leaves touch.
func (g GroupNode) Access(resource contracts.Resource) GroupNode {
	g.def.access = some(resource)
	return g
}

// Reach sets which plugin interfaces may use the group's leaves.
func (g GroupNode) Reach(reach contracts.UIReach) GroupNode { g.def.reach = some(reach); return g }

// Tool sets whether the group's leaves are offered to agents as tools.
func (g GroupNode) Tool(tool bool) GroupNode { g.def.tool = some(tool); return g }

// Plugins sets whether plugins may contribute commands under the group.
func (g GroupNode) Plugins(open bool) GroupNode { g.def.plugins = some(open); return g }

// Daemon sets where the group's leaves run.
func (g GroupNode) Daemon(daemon Daemon) GroupNode { g.def.daemon = some(daemon); return g }

// StateLocked sets whether the group's leaves wait for the state lock held by another process.
func (g GroupNode) StateLocked(locked bool) GroupNode { g.def.stateLocked = some(locked); return g }

// Reconciled sets whether the group's leaves are reconciled with the state.
func (g GroupNode) Reconciled(reconciled bool) GroupNode {
	g.def.reconciled = some(reconciled)
	return g
}

// Announced sets whether the group's leaves are announced to the session that runs them.
func (g GroupNode) Announced(announced bool) GroupNode { g.def.announced = some(announced); return g }

// RoleRefusal sets the catalog key of the refusal shown to a caller without a role.
func (g GroupNode) RoleRefusal(key string) GroupNode { g.def.roleRefusal = some(key); return g }

// Identified sets whether the group's leaves refuse a caller that names no identity even when they only read. A command that writes always refuses one.
func (g GroupNode) Identified(identified bool) GroupNode {
	g.def.identified = some(identified)
	return g
}

// Role sets the lowest role that may run the leaf.
func (l LeafNode) Role(role contracts.Role) LeafNode { l.def.role = some(role); return l }

// Sessions sets what agent sessions may do with the leaf.
func (l LeafNode) Sessions(access SessionAccess) LeafNode { l.def.sessions = some(access); return l }

// Stewards sets what steward sessions may do with the leaf.
func (l LeafNode) Stewards(access SessionAccess) LeafNode { l.def.stewards = some(access); return l }

// Access sets the resource the leaf touches.
func (l LeafNode) Access(resource contracts.Resource) LeafNode {
	l.def.access = some(resource)
	return l
}

// Reach sets which plugin interfaces may use the leaf.
func (l LeafNode) Reach(reach contracts.UIReach) LeafNode { l.def.reach = some(reach); return l }

// Tool sets whether the leaf is offered to agents as a tool.
func (l LeafNode) Tool(tool bool) LeafNode { l.def.tool = some(tool); return l }

// Plugins sets whether plugins may contribute commands under the leaf.
func (l LeafNode) Plugins(open bool) LeafNode { l.def.plugins = some(open); return l }

// Daemon sets where the leaf runs.
func (l LeafNode) Daemon(daemon Daemon) LeafNode { l.def.daemon = some(daemon); return l }

// StateLocked sets whether the leaf waits for the state lock held by another process.
func (l LeafNode) StateLocked(locked bool) LeafNode { l.def.stateLocked = some(locked); return l }

// Reconciled sets whether the leaf is reconciled with the state.
func (l LeafNode) Reconciled(reconciled bool) LeafNode { l.def.reconciled = some(reconciled); return l }

// Announced sets whether the leaf is announced to the session that runs it.
func (l LeafNode) Announced(announced bool) LeafNode { l.def.announced = some(announced); return l }

// RoleRefusal sets the catalog key of the refusal shown to a caller without a role.
func (l LeafNode) RoleRefusal(key string) LeafNode { l.def.roleRefusal = some(key); return l }

// Identified sets whether the leaf refuses a caller that names no identity even when it only reads. A leaf that writes always refuses one.
func (l LeafNode) Identified(identified bool) LeafNode { l.def.identified = some(identified); return l }

// Self marks a leaf that acts on the caller itself, which only a viewer may run.
func (l LeafNode) Self(self bool) LeafNode { l.leaf.self = some(self); return l }

// SessionRefusal sets the catalog key of the refusal shown to an agent or steward that may not run the leaf.
func (l LeafNode) SessionRefusal(key string) LeafNode { l.leaf.sessionRefusal = some(key); return l }

// Lifecycle marks a leaf that restarts or closes sessions.
func (l LeafNode) Lifecycle(lifecycle bool) LeafNode { l.leaf.lifecycle = some(lifecycle); return l }

// Unnamed marks a leaf that is refused when no session is named.
func (l LeafNode) Unnamed(unnamed bool) LeafNode { l.leaf.unnamed = some(unnamed); return l }

// Restarts marks a leaf that restarts the daemon.
func (l LeafNode) Restarts(restarts bool) LeafNode { l.leaf.restarts = some(restarts); return l }

// AcrossPersons marks a leaf the owner reaches on the session of another person.
func (l LeafNode) AcrossPersons(acrossPersons bool) LeafNode {
	l.leaf.acrossPersons = some(acrossPersons)
	return l
}

// Answers marks a leaf that answers a pending approval.
func (l LeafNode) Answers(answers bool) LeafNode { l.leaf.answers = some(answers); return l }

// Wait sets how long the child process of a host verb may run, which must not exceed the leaf's bound or DefaultBound when it sets none.
func (l LeafNode) Wait(wait time.Duration) LeafNode { l.leaf.wait = some(wait); return l }

// Bound sets the longest time the leaf may take to answer, which must be positive; a leaf that sets none takes DefaultBound.
func (l LeafNode) Bound(bound time.Duration) LeafNode { l.leaf.bound = some(bound); return l }

// ExitIsVerdict marks a leaf whose non zero exit with output is a verdict and not an error.
func (l LeafNode) ExitIsVerdict(verdict bool) LeafNode {
	l.leaf.exitIsVerdict = some(verdict)
	return l
}

// HumanDecides sets the predicate that tells whether a human must confirm the leaf when a Bash command runs it.
func (l LeafNode) HumanDecides(decides func([]string) bool) LeafNode {
	l.leaf.humanDecides = some(decides)
	return l
}

// SessionParam names the declared parameter that names the session the leaf targets.
func (l LeafNode) SessionParam(name string) LeafNode { l.leaf.sessionParam = some(name); return l }

// Core marks a leaf that a session sees under the core exposure.
func (l LeafNode) Core(core bool) LeafNode { l.leaf.core = some(core); return l }

// Help sets the catalog key of the leaf's help text.
func (l LeafNode) Help(key string) LeafNode { l.help = key; return l }

// Param declares a parameter the leaf accepts, with its catalog key and whether it is required.
func (l LeafNode) Param(name, helpKey string, required bool) LeafNode {
	l.params = l.params.with(newParam(name, helpKey, required, required))
	return l
}

// ValueParam declares a parameter that needs a value whenever it is supplied.
func (l LeafNode) ValueParam(name, helpKey string, required bool) LeafNode {
	l.params = l.params.with(newParam(name, helpKey, required, true))
	return l
}

// Operand lets the value of the last declared parameter be given by position, without its flag.
func (l LeafNode) Operand() LeafNode {
	l.params = l.params.operand()
	return l
}

// Secret hides the value of the last declared parameter from every output.
func (l LeafNode) Secret() LeafNode { return l.shown(ShownSecret) }

// CredentialURL shows the last declared parameter without the user and password of its URL.
func (l LeafNode) CredentialURL() LeafNode { return l.shown(ShownCredentialURL) }

// CommandLine shows the last declared parameter as a command line, with its secret forms masked.
func (l LeafNode) CommandLine() LeafNode { return l.shown(ShownCommand) }

func (l LeafNode) shown(shown Shown) LeafNode {
	l.params = l.params.mark(shown)
	return l
}
