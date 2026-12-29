// Package command declares the command tree of the host: the verbs, their parameters, and the rules a contributed verb obeys.
package command

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Tree holds the mounted commands, native and contributed. Its zero value is an empty tree.
type Tree struct {
	families map[string]bool
	leaves   []mountedLeaf
}

type mountedLeaf struct {
	path        []string
	leaf        LeafNode
	contributed bool
}

// MountedLeaf is a command the tree holds, with its properties resolved at mount time.
type MountedLeaf struct{ mounted mountedLeaf }

// Facts is the read-only view of a mounted command: its path, its resolved properties and its parameters.
type Facts struct {
	Path           []string
	Help           string
	Role           contracts.Role
	Sessions       SessionAccess
	Stewards       SessionAccess
	Effect         contracts.Effect
	Resource       contracts.Resource
	Reach          contracts.UIReach
	Daemon         Daemon
	StateLocked    bool
	Tool           bool
	Core           bool
	Reconciled     bool
	Announced      bool
	Plugins        bool
	Contributed    bool
	Params         []Param
	Self           bool
	Lifecycle      bool
	Unnamed        bool
	Restarts       bool
	AcrossPersons  bool
	Answers        bool
	Wait           time.Duration
	Bound          time.Duration
	ExitIsVerdict  bool
	SessionRefusal string
	RoleRefusal    string
	Identified     bool
	SessionParam   string
	humanDecides   func([]string) bool
}

// HumanDecides reports whether a human must confirm the command for the given arguments.
func (f Facts) HumanDecides(args []string) bool {
	return f.humanDecides != nil && f.humanDecides(args)
}

// Insert mounts a family or a leaf under the root, applying the tree rules, and leaves the tree unchanged when one of them fails.
func (t *Tree) Insert(root Root, node TreeNode) error {
	if !root.origin.known() {
		return ErrShape
	}
	var (
		mounted []mountedLeaf
		err     error
	)
	switch typed := node.(type) {
	case FamilyNode:
		mounted, err = root.mountFamily(typed)
	case LeafNode:
		var one mountedLeaf
		one, err = root.mountLeaf([]string{typed.name.text}, typed, nil)
		mounted = []mountedLeaf{one}
	default:
		return ErrShape
	}
	if err != nil {
		return err
	}
	for index := range mounted {
		if err := t.admit(mounted[index], mounted[:index]); err != nil {
			return commandError(mounted[index].path, err)
		}
	}
	if family, ok := node.(FamilyNode); ok && root.origin == rootNative {
		if err := t.admitNativeFamily(family, root); err != nil {
			return err
		}
	}
	t.leaves = slices.Concat(t.leaves, mounted)
	if family, ok := node.(FamilyNode); ok && root.origin == rootNative {
		t.recordFamily(family, root)
	}
	return nil
}

func (t *Tree) admitNativeFamily(family FamilyNode, root Root) error {
	if familyOpensToPlugins(family, root) {
		return nil
	}
	for index := range t.leaves {
		if t.leaves[index].contributed && t.leaves[index].path[0] == family.name.text {
			return commandError(t.leaves[index].path, ErrPluginFamily)
		}
	}
	return nil
}

func familyOpensToPlugins(family FamilyNode, root Root) bool {
	return family.def.plugins.or(root.def.plugins).value
}

// Lookup returns the mounted command whose path starts the arguments, and the arguments that follow it. No mounted path is a prefix of another, so at most one command matches.
func (t *Tree) Lookup(args []string) (MountedLeaf, []string, bool) {
	for index := range t.leaves {
		path := t.leaves[index].path
		if len(path) <= len(args) && slices.Equal(args[:len(path)], path) {
			return MountedLeaf{mounted: t.leaves[index]}, args[len(path):], true
		}
	}
	return MountedLeaf{}, nil, false
}

// Specs returns the catalog of every mounted command, built from each command's facts.
func (t *Tree) Specs() []Spec {
	specs := make([]Spec, 0, len(t.leaves))
	for index := range t.leaves {
		facts := MountedLeaf{mounted: t.leaves[index]}.Facts()
		spec := Spec{Path: facts.Path, Help: facts.Help, Effect: facts.Effect, Tool: facts.Tool, Bound: facts.Bound}
		if facts.Resource != "" {
			spec.Access = &contracts.Access{Resource: facts.Resource, Level: facts.Effect.Level()}
		}
		for _, param := range facts.Params {
			spec.Params = append(spec.Params, SpecParam{Name: param.Name, Help: param.Help, Required: param.Required, Value: param.ValueRequired, Operand: param.Operand, Shown: param.Shown})
		}
		specs = append(specs, spec)
	}
	return specs
}

// Facts returns the resolved properties of the command, as copies the caller cannot use to change the tree.
func (m MountedLeaf) Facts() Facts {
	leaf := m.mounted.leaf
	def := leaf.def
	return Facts{
		Path:           slices.Clone(m.mounted.path),
		Help:           leaf.help,
		Role:           def.role.value,
		Sessions:       def.sessions.value,
		Stewards:       def.stewards.value,
		Effect:         leaf.effect,
		Resource:       def.access.value,
		Reach:          def.reach.value,
		Daemon:         def.daemon.value,
		StateLocked:    def.stateLocked.value,
		Tool:           def.tool.value,
		Core:           leaf.leaf.core.value,
		Reconciled:     def.reconciled.value,
		Announced:      def.announced.value,
		Plugins:        def.plugins.value,
		Contributed:    m.mounted.contributed,
		Params:         slices.Clone(leaf.params.list),
		Self:           leaf.leaf.self.value,
		Lifecycle:      leaf.leaf.lifecycle.value,
		Unnamed:        leaf.leaf.unnamed.value,
		Restarts:       leaf.leaf.restarts.value,
		AcrossPersons:  leaf.leaf.acrossPersons.value,
		Answers:        leaf.leaf.answers.value,
		Wait:           leaf.leaf.wait.value,
		Bound:          leaf.leaf.effectiveBound(),
		ExitIsVerdict:  leaf.leaf.exitIsVerdict.value,
		SessionRefusal: leaf.leaf.sessionRefusal.value,
		RoleRefusal:    def.roleRefusal.value,
		Identified:     def.identified.value,
		SessionParam:   leaf.leaf.sessionParam.value,
		humanDecides:   leaf.leaf.humanDecides.value,
	}
}

// Exec runs the mounted command, the only way to run one.
func (m MountedLeaf) Exec(ctx context.Context, input Input) (contracts.Result, error) {
	if m.mounted.leaf.run == nil {
		return contracts.Result{}, ErrShape
	}
	return m.mounted.leaf.run(ctx, input)
}

func (r Root) mountFamily(family FamilyNode) ([]mountedLeaf, error) {
	if !family.name.valid() || len(family.commands) == 0 {
		return nil, ErrShape
	}
	var mounted []mountedLeaf
	for _, command := range family.commands {
		switch typed := command.(type) {
		case LeafNode:
			leaf, err := r.mountLeaf([]string{family.name.text, typed.name.text}, typed, []Definition{family.def})
			if err != nil {
				return nil, err
			}
			mounted = append(mounted, leaf)
		case GroupNode:
			group, err := r.mountGroup(family, typed)
			if err != nil {
				return nil, err
			}
			mounted = append(mounted, group...)
		default:
			return nil, ErrShape
		}
	}
	return mounted, nil
}

func (r Root) mountGroup(family FamilyNode, group GroupNode) ([]mountedLeaf, error) {
	if !group.name.valid() || len(group.subs) == 0 {
		return nil, ErrShape
	}
	var mounted []mountedLeaf
	for index := range group.subs {
		path := []string{family.name.text, group.name.text, group.subs[index].name.text}
		leaf, err := r.mountLeaf(path, group.subs[index], []Definition{group.def, family.def})
		if err != nil {
			return nil, err
		}
		mounted = append(mounted, leaf)
	}
	return mounted, nil
}

func (r Root) mountLeaf(path []string, leaf LeafNode, ancestors []Definition) (mountedLeaf, error) {
	contributed := r.origin == rootPlugin
	resolved, err := r.checkLeaf(leaf, ancestors, contributed)
	if err != nil {
		return mountedLeaf{}, commandError(path, err)
	}
	leaf.def = resolved
	return mountedLeaf{path: slices.Clone(path), leaf: leaf, contributed: contributed}, nil
}

func (r Root) checkLeaf(leaf LeafNode, ancestors []Definition, contributed bool) (Definition, error) {
	if err := checkLeafShape(leaf); err != nil {
		return Definition{}, err
	}
	if err := checkLeafOwn(leaf, ancestors, contributed); err != nil {
		return Definition{}, err
	}
	resolved, err := r.resolve(leaf, ancestors, contributed)
	if err != nil {
		return Definition{}, err
	}
	if err := checkResolved(resolved, leaf, contributed); err != nil {
		return Definition{}, err
	}
	return resolved, nil
}

func checkLeafShape(leaf LeafNode) error {
	switch {
	case !leaf.name.valid() || leaf.run == nil:
		return ErrShape
	case leaf.effect.Level() == 0:
		return ErrEffect
	case leaf.params.markWithoutParam:
		return ErrParam
	case leaf.leaf.bound.set && leaf.leaf.bound.value <= 0:
		return ErrBound
	case leaf.leaf.wait.set && leaf.leaf.wait.value > leaf.leaf.effectiveBound():
		return ErrBound
	case leaf.leaf.sessionParam.set && !leaf.declaresSessionParam():
		return ErrParam
	}
	for _, param := range leaf.params.list {
		if !param.Shown.known() {
			return fmt.Errorf("%w: shown", ErrOverride)
		}
	}
	return nil
}

func (l LeafNode) declaresSessionParam() bool {
	name := l.leaf.sessionParam.value
	return name != "" && slices.ContainsFunc(l.params.list, func(param Param) bool { return param.Name == name })
}

func checkLeafOwn(leaf LeafNode, ancestors []Definition, contributed bool) error {
	for _, def := range append([]Definition{leaf.def}, ancestors...) {
		if err := checkOwn(def, contributed); err != nil {
			return err
		}
	}
	if name, set := leaf.hostSet(); set && contributed {
		return hostPropertyError(name)
	}
	return nil
}

func (l LeafNode) hostSet() (string, bool) {
	switch {
	case l.leaf.core.set:
		return "core", true
	case l.leaf.self.set:
		return "self", true
	case l.leaf.acrossPersons.set:
		return "acrossPersons", true
	}
	return "", false
}

func (r Root) resolve(leaf LeafNode, ancestors []Definition, contributed bool) (Definition, error) {
	resolved := leaf.def
	for _, ancestor := range ancestors {
		resolved = resolved.over(ancestor)
	}
	if contributed && leaf.effect == contracts.EffectAdmin {
		for _, access := range []optional[SessionAccess]{resolved.sessions, resolved.stewards} {
			if access.set && access.value != SessionNever {
				return Definition{}, ErrSession
			}
		}
		resolved.sessions, resolved.stewards = some(SessionNever), some(SessionNever)
	}
	return resolved.over(r.def), nil
}

func checkResolved(resolved Definition, leaf LeafNode, contributed bool) error {
	switch {
	case !resolved.role.set || resolved.role.value == contracts.RoleNone:
		return ErrNoRole
	case contributed && !resolved.role.value.Covers(contracts.RoleOperator):
		return ErrPluginRole
	case contributed && resolved.access.value == "":
		return ErrPluginAccess
	case !resolved.sessions.set || !resolved.sessions.value.known() || !resolved.stewards.set || !resolved.stewards.value.known():
		return ErrSession
	case resolved.sessions.value == SessionReads && leaf.effect != contracts.EffectRead:
		return ErrSessionReads
	case (resolved.sessions.value == SessionOwn || resolved.stewards.value == SessionOwn) && !leaf.leaf.sessionParam.set:
		return ErrSessionOwn
	case leaf.leaf.self.value && resolved.role.value != contracts.RoleViewer:
		return ErrSelf
	}
	return nil
}

func (t *Tree) admit(candidate mountedLeaf, pending []mountedLeaf) error {
	if candidate.contributed && len(candidate.path) > 1 {
		if open, native := t.families[candidate.path[0]]; native && !open {
			return ErrPluginFamily
		}
	}
	existing := slices.Concat(t.leaves, pending)
	for index := range existing {
		equal := slices.Equal(existing[index].path, candidate.path)
		if equal || isPathPrefix(existing[index].path, candidate.path) || isPathPrefix(candidate.path, existing[index].path) {
			return collision(existing[index], candidate, equal)
		}
	}
	return nil
}

func collision(existing, candidate mountedLeaf, equal bool) error {
	switch {
	case candidate.contributed && existing.contributed && equal:
		return ErrPluginPathTaken
	case candidate.contributed && existing.contributed:
		return ErrPathOverlap
	case candidate.contributed:
		return ErrPluginPathOverlap
	case equal:
		return ErrPathTaken
	}
	return ErrPathOverlap
}

func (t *Tree) recordFamily(family FamilyNode, root Root) {
	families := maps.Clone(t.families)
	if families == nil {
		families = make(map[string]bool)
	}
	families[family.name.text] = familyOpensToPlugins(family, root)
	t.families = families
}

func isPathPrefix(prefix, path []string) bool {
	return len(prefix) < len(path) && slices.Equal(prefix, path[:len(prefix)])
}

func checkOwn(def Definition, contributed bool) error {
	if err := def.checkClosed(); err != nil {
		return err
	}
	if name, set := def.hostSet(); set && contributed {
		return hostPropertyError(name)
	}
	return nil
}

func hostPropertyError(name string) error {
	return fmt.Errorf("%w: %s", ErrPluginProperty, name)
}

func (d Definition) checkClosed() error {
	switch {
	case d.role.set && !slices.Contains(contracts.Roles(), d.role.value):
		return fmt.Errorf("%w: role", ErrOverride)
	case d.sessions.set && !d.sessions.value.known():
		return fmt.Errorf("%w: sessions", ErrOverride)
	case d.stewards.set && !d.stewards.value.known():
		return fmt.Errorf("%w: stewards", ErrOverride)
	case d.daemon.set && !d.daemon.value.known():
		return fmt.Errorf("%w: daemon", ErrOverride)
	}
	return nil
}

func (d Definition) hostSet() (string, bool) {
	switch {
	case d.daemon.set:
		return "daemon", true
	case d.stateLocked.set:
		return "stateLocked", true
	case d.tool.set:
		return "tool", true
	case d.reconciled.set:
		return "reconciled", true
	case d.announced.set:
		return "announced", true
	}
	return "", false
}
