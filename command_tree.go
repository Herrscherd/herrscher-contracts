package contracts

import (
	"context"
	"slices"
	"strings"
)

// Role is the lowest human role that may run a command, in increasing privilege. The zero value leaves the role to the ancestor.
type Role uint8

// The four human roles, from the least to the most privileged.
const (
	Viewer Role = iota + 1
	Member
	Operator
	Owner
)

// Valid reports whether the role is one of the four human roles.
func (r Role) Valid() bool {
	switch r {
	case Viewer, Member, Operator, Owner:
		return true
	}
	return false
}

// Agents is what an agent session may do with a command: run it, ask the steward or the operator first, or never.
type Agents uint8

// The three answers an agent session can get for a command.
const (
	AgentsRun Agents = iota + 1
	AgentsAsk
	AgentsNever
)

// Valid reports whether the answer is one of the three agent answers.
func (a Agents) Valid() bool {
	switch a {
	case AgentsRun, AgentsAsk, AgentsNever:
		return true
	}
	return false
}

// Reach is the set of plugin interfaces that may use a command. The zero value inherits it from the ancestor.
type Reach struct {
	choice reachChoice
	ui     UIReach
}

type reachChoice uint8

const (
	reachInherited reachChoice = iota
	reachOwner
	reachDeclared
)

// ReachOwner lets only the interface of the plugin that owns the command use it.
func ReachOwner() Reach { return Reach{choice: reachOwner} }

// ReachOf lets the interfaces that ui names use the command.
func ReachOf(ui UIReach) Reach { return Reach{choice: reachDeclared, ui: ui} }

func (r Reach) resolve(inherited UIReach) UIReach {
	switch r.choice {
	case reachOwner:
		return UIReach{}
	case reachDeclared:
		return r.ui
	case reachInherited:
		return inherited
	}
	return inherited
}

// Shared is a set of parameters that several commands take alike, declared once and added to each node that names it with Definition.Shared.
type Shared struct {
	params []Param
}

// Param adds a parameter to the set, with the catalog key of its help text and whether the caller must supply it.
func (s Shared) Param(name, helpKey string, required bool) Shared {
	s.params = append(slices.Clone(s.params), Param{Name: name, Help: helpKey, Required: required, ValueRequired: required})
	return s
}

type nodeKind uint8

const (
	kindFamily nodeKind = iota + 1
	kindCommand
	kindSub
)

func (k nodeKind) depth() int { return int(k) }

// Definition is one node of the command tree, built by Family, Command or Sub and owned by the caller until Build reads it; it is not safe for concurrent use.
type Definition struct {
	kind         nodeKind
	name         string
	help         string
	role         Role
	roleDeclared bool
	roleLowered  bool
	agents       Agents
	reach        Reach
	access       Access
	reads        bool
	params       []Param
	run          func(ctx context.Context, in Input) (Result, error)
	children     []*Definition
}

// Family starts the root of a command tree, a family such as ui or session.
func Family(name string) *Definition { return &Definition{kind: kindFamily, name: name} }

// Command starts a command, a child of a family.
func Command(name string) *Definition { return &Definition{kind: kindCommand, name: name} }

// Sub starts a subcommand, a child of a command, which has no children of its own.
func Sub(name string) *Definition { return &Definition{kind: kindSub, name: name} }

// Help sets the catalog key of the node's help text.
func (d *Definition) Help(key string) *Definition {
	d.help = key
	return d
}

// Role sets the lowest human role that may run the node, which may only raise the inherited role; use LowerRole to go lower.
func (d *Definition) Role(role Role) *Definition {
	d.role = role
	d.roleDeclared = true
	d.roleLowered = false
	return d
}

// LowerRole sets the role of the node even when it is below the inherited one, the one explicit way to lower a role.
func (d *Definition) LowerRole(role Role) *Definition {
	d.role = role
	d.roleDeclared = true
	d.roleLowered = true
	return d
}

// Agents sets what an agent session may do with the node.
func (d *Definition) Agents(agents Agents) *Definition {
	d.agents = agents
	return d
}

// Reach sets which plugin interfaces may use the node.
func (d *Definition) Reach(reach Reach) *Definition {
	d.reach = reach
	return d
}

// Access declares the resource the node touches and the level it reaches.
func (d *Definition) Access(resource Resource, level Level) *Definition {
	d.access = Access{Resource: resource, Level: level}
	return d
}

// Reads declares that the node changes nothing; it is read on each command and never inherited.
func (d *Definition) Reads() *Definition {
	d.reads = true
	return d
}

// Param declares a parameter the node takes, with the catalog key of its help text and whether the caller must supply it.
func (d *Definition) Param(name, helpKey string, required bool) *Definition {
	d.params = append(d.params, Param{Name: name, Help: helpKey, Required: required, ValueRequired: required})
	return d
}

// ValueParam declares a parameter that needs a value whenever it is supplied.
func (d *Definition) ValueParam(name, helpKey string, required bool) *Definition {
	d.params = append(d.params, Param{Name: name, Help: helpKey, Required: required, ValueRequired: true})
	return d
}

// Shared adds the parameters of a shared set to the node, explicitly and at this node only.
func (d *Definition) Shared(block Shared) *Definition {
	d.params = append(d.params, block.params...)
	return d
}

// Run sets the handler of the node, which only a command without subcommands may have.
func (d *Definition) Run(run func(ctx context.Context, in Input) (Result, error)) *Definition {
	d.run = run
	return d
}

// Commands adds the commands of a family, in order.
func (d *Definition) Commands(children ...*Definition) *Definition {
	return d.addChildren(children)
}

// Subcommands adds the subcommands of a command, in order.
func (d *Definition) Subcommands(children ...*Definition) *Definition {
	return d.addChildren(children)
}

func (d *Definition) addChildren(children []*Definition) *Definition {
	d.children = append(d.children, children...)
	return d
}

// Leaf is a command of the tree with the values it resolves to, its own or the ones it inherits; only Build produces one.
type Leaf struct {
	path   []string
	help   string
	role   Role
	agents Agents
	reach  UIReach
	reads  bool
	access Access
	params []Param
	run    func(ctx context.Context, in Input) (Result, error)
}

// Path returns the names from the family down to the command.
func (l Leaf) Path() []string { return slices.Clone(l.path) }

// Help returns the catalog key of the command's help text.
func (l Leaf) Help() string { return l.help }

// Role returns the lowest human role that may run the command.
func (l Leaf) Role() Role { return l.role }

// Agents returns what an agent session may do with the command.
func (l Leaf) Agents() Agents { return l.agents }

// Reach returns which plugin interfaces may use the command.
func (l Leaf) Reach() UIReach { return l.reach }

// Reads reports whether the command changes nothing.
func (l Leaf) Reads() bool { return l.reads }

// Access returns the resource the command touches and the level it reaches.
func (l Leaf) Access() Access { return l.access }

// Params returns the parameters the command takes.
func (l Leaf) Params() []Param { return slices.Clone(l.params) }

// Run returns the handler of the command.
func (l Leaf) Run() func(ctx context.Context, in Input) (Result, error) { return l.run }

type inheritance struct {
	role   Role
	agents Agents
	reach  UIReach
	access Access
}

// Build checks the invariants of the command tree rooted at the given families and returns its commands with the values each resolves to, in declaration order.
//
// On the first broken invariant it returns a [*NodeError] naming the node and wrapping its sentinel: [ErrNilNode], [ErrDepth], [ErrName], [ErrDuplicatePath], [ErrDuplicateParam], [ErrRole], [ErrRoleLowered], [ErrAgents], [ErrAccess], [ErrEmptyFamily], [ErrBranchField], [ErrRunOnBranch], [ErrNoRun], [ErrNoRole] or [ErrReads].
func Build(families ...*Definition) ([]Leaf, error) {
	seen := make(map[string]struct{})
	var leaves []Leaf
	for _, family := range families {
		found, err := family.flatten(inheritance{agents: AgentsNever}, 0, nil, seen)
		if err != nil {
			return nil, err
		}
		leaves = append(leaves, found...)
	}
	return leaves, nil
}

func (d *Definition) flatten(parent inheritance, parentDepth int, prefix []string, seen map[string]struct{}) ([]Leaf, error) {
	if d == nil {
		return nil, &NodeError{Path: slices.Clone(prefix), Err: ErrNilNode}
	}
	path := append(slices.Clone(prefix), d.name)
	effective, err := d.resolve(parent, parentDepth, path, seen)
	if err != nil {
		return nil, &NodeError{Path: path, Err: err}
	}
	if len(d.children) == 0 {
		return []Leaf{d.leaf(path, effective)}, nil
	}
	var leaves []Leaf
	for _, child := range d.children {
		found, childErr := child.flatten(effective, d.kind.depth(), path, seen)
		if childErr != nil {
			return nil, childErr
		}
		leaves = append(leaves, found...)
	}
	return leaves, nil
}

func (d *Definition) resolve(parent inheritance, parentDepth int, path []string, seen map[string]struct{}) (inheritance, error) {
	if err := d.checkPlace(parentDepth, path, seen); err != nil {
		return inheritance{}, err
	}
	if err := d.checkParams(); err != nil {
		return inheritance{}, err
	}
	if err := d.checkRole(parent.role); err != nil {
		return inheritance{}, err
	}
	if d.agents != 0 && !d.agents.Valid() {
		return inheritance{}, ErrAgents
	}
	declaresAccess := d.access != (Access{})
	if declaresAccess && !d.access.Valid() {
		return inheritance{}, ErrAccess
	}
	effective := d.effective(parent, declaresAccess)
	if err := d.checkShape(effective); err != nil {
		return inheritance{}, err
	}
	return effective, nil
}

func (d *Definition) checkPlace(parentDepth int, path []string, seen map[string]struct{}) error {
	if d.kind.depth() != parentDepth+1 {
		return ErrDepth
	}
	if !validSegment(d.name) {
		return ErrName
	}
	return claimPath(path, seen)
}

func claimPath(path []string, seen map[string]struct{}) error {
	key := strings.Join(path, " ")
	if _, taken := seen[key]; taken {
		return ErrDuplicatePath
	}
	seen[key] = struct{}{}
	return nil
}

func (d *Definition) checkShape(effective inheritance) error {
	if len(d.children) > 0 {
		return d.checkBranch()
	}
	if d.kind == kindFamily {
		return ErrEmptyFamily
	}
	if d.run == nil {
		return ErrNoRun
	}
	if effective.role == 0 {
		return ErrNoRole
	}
	if d.reads && effective.access.Level != "" && effective.access.Level != LevelRead {
		return ErrReads
	}
	return nil
}

func (d *Definition) checkBranch() error {
	if d.run != nil {
		return ErrRunOnBranch
	}
	if d.help != "" || d.reads || len(d.params) > 0 {
		return ErrBranchField
	}
	return nil
}

func (d *Definition) checkRole(inherited Role) error {
	if !d.roleDeclared {
		return nil
	}
	if !d.role.Valid() {
		return ErrRole
	}
	if !d.roleLowered && d.role < inherited {
		return ErrRoleLowered
	}
	return nil
}

func (d *Definition) checkParams() error {
	declared := make(map[string]struct{}, len(d.params))
	for _, param := range d.params {
		if !validSegment(param.Name) {
			return ErrName
		}
		if _, taken := declared[param.Name]; taken {
			return ErrDuplicateParam
		}
		declared[param.Name] = struct{}{}
	}
	return nil
}

func (d *Definition) effective(parent inheritance, declaresAccess bool) inheritance {
	values := parent
	if d.role != 0 {
		values.role = d.role
	}
	if d.agents != 0 {
		values.agents = d.agents
	}
	values.reach = d.reach.resolve(parent.reach)
	if declaresAccess {
		values.access = d.access
	}
	return values
}

func (d *Definition) leaf(path []string, effective inheritance) Leaf {
	return Leaf{
		path:   path,
		help:   d.help,
		role:   effective.role,
		agents: effective.agents,
		reach:  effective.reach,
		reads:  d.reads,
		access: effective.access,
		params: slices.Clone(d.params),
		run:    d.run,
	}
}

func validSegment(name string) bool {
	if name == "" || strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		return false
	}
	for _, r := range name {
		if !isSegmentRune(r) {
			return false
		}
	}
	return true
}

func isSegmentRune(r rune) bool {
	return r == '-' || ('a' <= r && r <= 'z') || ('0' <= r && r <= '9')
}
