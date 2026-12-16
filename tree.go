package contracts

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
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
	Role           Role
	Sessions       SessionAccess
	Stewards       SessionAccess
	Effect         Effect
	Resource       Resource
	Reach          UIReach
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
	Answers        bool
	Wait           time.Duration
	ExitIsVerdict  bool
	SessionRefusal string
	RoleRefusal    string
	humanDecides   func([]string) bool
}

// HumanDecides reports whether a human must confirm the command for the given arguments.
func (f Facts) HumanDecides(args []string) bool {
	return f.humanDecides != nil && f.humanDecides(args)
}

// Insert mounts a family or a leaf under the root, applying the tree rules, and leaves the tree unchanged when one of them fails.
func (t *Tree) Insert(root Root, node interface{ node() }) error {
	if root.origin == 0 {
		return ErrShape
	}
	var (
		mounted []mountedLeaf
		err     error
	)
	switch n := node.(type) {
	case FamilyNode:
		mounted, err = root.mountFamily(n)
	case LeafNode:
		var one mountedLeaf
		one, err = root.mountLeaf([]string{n.name.text}, n, nil)
		mounted = []mountedLeaf{one}
	default:
		return ErrShape
	}
	if err != nil {
		return err
	}
	for i, m := range mounted {
		if err := t.admit(m, mounted[:i]); err != nil {
			return fmt.Errorf("command %s: %w", strings.Join(m.path, " "), err)
		}
	}
	t.leaves = append(t.leaves, mounted...)
	if f, ok := node.(FamilyNode); ok && root.origin == rootNative {
		t.recordFamily(f, root)
	}
	return nil
}

// Lookup returns the mounted command with the longest path that starts the arguments, and the arguments that follow it.
func (t *Tree) Lookup(args []string) (MountedLeaf, []string, bool) {
	var best *mountedLeaf
	for i := range t.leaves {
		path := t.leaves[i].path
		if len(path) > len(args) || (best != nil && len(path) <= len(best.path)) {
			continue
		}
		if slices.Equal(args[:len(path)], path) {
			best = &t.leaves[i]
		}
	}
	if best == nil {
		return MountedLeaf{}, nil, false
	}
	return MountedLeaf{mounted: *best}, args[len(best.path):], true
}

// Specs returns the catalog of every mounted command, built from each command's facts.
func (t *Tree) Specs() []Spec {
	specs := make([]Spec, 0, len(t.leaves))
	for _, m := range t.leaves {
		facts := MountedLeaf{mounted: m}.Facts()
		spec := Spec{Path: facts.Path, Help: facts.Help, Effect: facts.Effect, Tool: facts.Tool}
		if facts.Resource != "" {
			spec.Access = &Access{Resource: facts.Resource, Level: facts.Effect.Level()}
		}
		for _, p := range facts.Params {
			spec.Params = append(spec.Params, SpecParam{Name: p.Name, Help: p.Help, Required: p.Required, Value: p.ValueRequired, Shown: p.Shown})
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
		Params:         slices.Clone(leaf.params),
		Self:           leaf.leaf.self.value,
		Lifecycle:      leaf.leaf.lifecycle.value,
		Unnamed:        leaf.leaf.unnamed.value,
		Restarts:       leaf.leaf.restarts.value,
		Answers:        leaf.leaf.answers.value,
		Wait:           leaf.leaf.wait.value,
		ExitIsVerdict:  leaf.leaf.exitIsVerdict.value,
		SessionRefusal: leaf.leaf.sessionRefusal.value,
		RoleRefusal:    def.roleRefusal.value,
		humanDecides:   leaf.leaf.humanDecides.value,
	}
}

// Exec runs the mounted command, the only way to run one.
func (m MountedLeaf) Exec(ctx context.Context, in Input) (Result, error) {
	if m.mounted.leaf.run == nil {
		return Result{}, ErrShape
	}
	return m.mounted.leaf.run(ctx, in)
}

func (r Root) mountFamily(f FamilyNode) ([]mountedLeaf, error) {
	if !f.name.valid() || len(f.commands) == 0 {
		return nil, ErrShape
	}
	var mounted []mountedLeaf
	for _, cmd := range f.commands {
		switch c := cmd.(type) {
		case LeafNode:
			m, err := r.mountLeaf([]string{f.name.text, c.name.text}, c, []Definition{f.def})
			if err != nil {
				return nil, err
			}
			mounted = append(mounted, m)
		case GroupNode:
			group, err := r.mountGroup(f, c)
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

func (r Root) mountGroup(f FamilyNode, g GroupNode) ([]mountedLeaf, error) {
	if !g.name.valid() || len(g.subs) == 0 {
		return nil, ErrShape
	}
	var mounted []mountedLeaf
	for _, sub := range g.subs {
		m, err := r.mountLeaf([]string{f.name.text, g.name.text, sub.name.text}, sub, []Definition{g.def, f.def})
		if err != nil {
			return nil, err
		}
		mounted = append(mounted, m)
	}
	return mounted, nil
}

func (r Root) mountLeaf(path []string, leaf LeafNode, ancestors []Definition) (mountedLeaf, error) {
	if !leaf.name.valid() || leaf.run == nil {
		return mountedLeaf{}, ErrShape
	}
	if !leaf.effect.Level().known() {
		return mountedLeaf{}, ErrEffect
	}
	if leaf.leaf.shownWithoutParam {
		return mountedLeaf{}, ErrParam
	}
	contributed := r.origin == rootPlugin
	if err := checkOwn(leaf.def, contributed); err != nil {
		return mountedLeaf{}, err
	}
	for _, a := range ancestors {
		if err := checkOwn(a, contributed); err != nil {
			return mountedLeaf{}, err
		}
	}
	if contributed && leaf.leaf.core.set {
		return mountedLeaf{}, fmt.Errorf("%w: core", ErrPluginProperty)
	}

	resolved := leaf.def
	for _, a := range ancestors {
		resolved = resolved.over(a)
	}
	if contributed && leaf.effect == EffectAdmin {
		if resolved.sessions.set && resolved.sessions.value != SessionNever {
			return mountedLeaf{}, ErrSession
		}
		resolved.sessions = some(SessionNever)
	}
	resolved = resolved.over(r.def)

	if !resolved.role.set || resolved.role.value == RoleNone {
		return mountedLeaf{}, ErrNoRole
	}
	if contributed && !resolved.role.value.Covers(RoleOperator) {
		return mountedLeaf{}, ErrPluginRole
	}
	if !resolved.sessions.set || !resolved.sessions.value.known() || !resolved.stewards.set || !resolved.stewards.value.known() {
		return mountedLeaf{}, ErrSession
	}
	if resolved.sessions.value == SessionReads && leaf.effect != EffectRead {
		return mountedLeaf{}, ErrSessionReads
	}
	if leaf.leaf.self.value && resolved.role.value != RoleViewer {
		return mountedLeaf{}, ErrSelf
	}

	leaf.def = resolved
	return mountedLeaf{path: slices.Clone(path), leaf: leaf, contributed: contributed}, nil
}

func (t *Tree) admit(m mountedLeaf, pending []mountedLeaf) error {
	if m.contributed && len(m.path) > 1 {
		if open, native := t.families[m.path[0]]; native && !open {
			return ErrPluginFamily
		}
	}
	for _, e := range slices.Concat(t.leaves, pending) {
		equal := slices.Equal(e.path, m.path)
		if equal || isPathPrefix(e.path, m.path) || isPathPrefix(m.path, e.path) {
			return collision(e, m, equal)
		}
	}
	return nil
}

func collision(existing, m mountedLeaf, equal bool) error {
	switch {
	case m.contributed && existing.contributed && equal:
		return ErrPluginPathTaken
	case m.contributed && existing.contributed:
		return ErrPathOverlap
	case m.contributed:
		return ErrPluginPathOverlap
	case equal:
		return ErrPathTaken
	}
	return ErrPathOverlap
}

func (t *Tree) recordFamily(f FamilyNode, root Root) {
	if t.families == nil {
		t.families = map[string]bool{}
	}
	t.families[f.name.text] = f.def.plugins.or(root.def.plugins).value
}

func isPathPrefix(prefix, path []string) bool {
	return len(prefix) < len(path) && slices.Equal(prefix, path[:len(prefix)])
}

func checkOwn(def Definition, contributed bool) error {
	if def.role.set && !def.role.value.known() {
		return fmt.Errorf("%w: role", ErrOverride)
	}
	if def.sessions.set && !def.sessions.value.known() {
		return fmt.Errorf("%w: sessions", ErrOverride)
	}
	if def.stewards.set && !def.stewards.value.known() {
		return fmt.Errorf("%w: stewards", ErrOverride)
	}
	if def.daemon.set && !def.daemon.value.known() {
		return fmt.Errorf("%w: daemon", ErrOverride)
	}
	if !contributed {
		return nil
	}
	hostOwned := map[string]bool{
		"daemon":      def.daemon.set,
		"stateLocked": def.stateLocked.set,
		"tool":        def.tool.set,
		"reconciled":  def.reconciled.set,
		"announced":   def.announced.set,
	}
	for _, name := range []string{"daemon", "stateLocked", "tool", "reconciled", "announced"} {
		if hostOwned[name] {
			return fmt.Errorf("%w: %s", ErrPluginProperty, name)
		}
	}
	return nil
}
