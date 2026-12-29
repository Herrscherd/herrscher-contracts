package command

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func nodeName(t *testing.T, text string) Name {
	t.Helper()
	name, err := ParseName(text)
	if err != nil {
		t.Fatalf("ParseName(%q): %v", text, err)
	}
	return name
}

func nop(context.Context, Input) (contracts.Result, error) { return contracts.Result{}, nil }

func mountErr(t *testing.T, root Root, node TreeNode) error {
	t.Helper()
	var tree Tree
	return tree.Insert(root, node)
}

func mountOne(t *testing.T, root Root, node TreeNode, path ...string) MountedLeaf {
	t.Helper()
	var tree Tree
	if err := tree.Insert(root, node); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	leaf, rest, ok := tree.Lookup(path)
	if !ok || len(rest) != 0 {
		t.Fatalf("Lookup(%v) = %v, %v, %v", path, leaf, rest, ok)
	}
	return leaf
}

func TestTreeRefusesAMalformedShape(t *testing.T) {
	root := Native()
	role := contracts.RoleOperator
	cases := []struct {
		name string
		node TreeNode
	}{
		{"family without command", Family(nodeName(t, "a"), role)},
		{"group without subcommand", Family(nodeName(t, "a"), role, Group(nodeName(t, "g")))},
		{"leaf without handler", Family(nodeName(t, "a"), role, Group(nodeName(t, "g"), Leaf(nodeName(t, "b"), contracts.EffectRead, nil)))},
		{"top leaf without handler", Leaf(nodeName(t, "b"), contracts.EffectRead, nil)},
		{"zero name", Leaf(Name{}, contracts.EffectRead, nop)},
	}
	for _, tc := range cases {
		if err := mountErr(t, root, tc.node); !errors.Is(err, ErrShape) {
			t.Errorf("%s: Insert error = %v, want ErrShape", tc.name, err)
		}
	}
}

func TestTopLeafWithARoleMounts(t *testing.T) {
	leaf := Leaf(nodeName(t, "whoami"), contracts.EffectRead, nop).Role(contracts.RoleViewer)
	if err := mountErr(t, Native(), leaf); err != nil {
		t.Fatalf("valid top leaf refused: %v", err)
	}
}

func TestEffectiveRoleMustBeSetAndNotNone(t *testing.T) {
	noRole := Leaf(nodeName(t, "b"), contracts.EffectRead, nop)
	if err := mountErr(t, Native(), noRole); !errors.Is(err, ErrNoRole) {
		t.Errorf("leaf without any role: %v, want ErrNoRole", err)
	}
	none := Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Role(contracts.RoleNone)
	if err := mountErr(t, Native(), none); !errors.Is(err, ErrNoRole) {
		t.Errorf("leaf with RoleNone: %v, want ErrNoRole", err)
	}
	family := Family(nodeName(t, "a"), contracts.RoleNone, Leaf(nodeName(t, "b"), contracts.EffectRead, nop))
	if err := mountErr(t, Native(), family); !errors.Is(err, ErrNoRole) {
		t.Errorf("family with RoleNone: %v, want ErrNoRole", err)
	}
}

func TestChildRedefinesItsRoleAndInheritsWhenItSetsNone(t *testing.T) {
	tree := Family(
		nodeName(t, "ui"), contracts.RoleViewer,
		Group(
			nodeName(t, "prefs"),
			Leaf(nodeName(t, "get"), contracts.EffectRead, nop),
			Leaf(nodeName(t, "set"), contracts.EffectWrite, nop).Role(contracts.RoleMember),
		),
	)
	var mounted Tree
	if err := mounted.Insert(Native(), tree); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	get, _, _ := mounted.Lookup([]string{"ui", "prefs", "get"})
	set, _, _ := mounted.Lookup([]string{"ui", "prefs", "set"})
	if got := get.Facts().Role; got != contracts.RoleViewer {
		t.Errorf("child that sets nothing has role %v, want viewer", got)
	}
	if got := set.Facts().Role; got != contracts.RoleMember {
		t.Errorf("redefined child has role %v, want member", got)
	}
}

func TestRedefinitionOutsideItsClosedTypeIsRefused(t *testing.T) {
	cases := map[string]contracts.Role{
		"zero role":        contracts.Role(0),
		"role above range": contracts.Role(9),
	}
	for name, role := range cases {
		leaf := Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Role(role)
		if err := mountErr(t, Native(), leaf); !errors.Is(err, ErrOverride) {
			t.Errorf("%s: %v, want ErrOverride", name, err)
		}
	}
	badSessions := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Sessions(SessionAccess(0)))
	if err := mountErr(t, Native(), badSessions); !errors.Is(err, ErrOverride) {
		t.Errorf("zero sessions access: %v, want ErrOverride", err)
	}
	badDaemon := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Daemon(Daemon(9)))
	if err := mountErr(t, Native(), badDaemon); !errors.Is(err, ErrOverride) {
		t.Errorf("daemon outside its type: %v, want ErrOverride", err)
	}
}

func TestDepthThreeInheritanceResolvesAtMount(t *testing.T) {
	root := Native()
	fam := Family(
		nodeName(t, "session"), contracts.RoleOperator,
		Group(
			nodeName(t, "gw"),
			Leaf(nodeName(t, "inherit"), contracts.EffectRead, nop),
			Leaf(nodeName(t, "own"), contracts.EffectRead, nop).Role(contracts.RoleViewer).Sessions(SessionReads),
		).Sessions(SessionAll).Access(contracts.ResourceConnection),
	).Sessions(SessionNever).Daemon(DaemonIfRunning)
	var tree Tree
	if err := tree.Insert(root, fam); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	inherit, _, _ := tree.Lookup([]string{"session", "gw", "inherit"})
	got := inherit.Facts()
	if got.Role != contracts.RoleOperator || got.Sessions != SessionAll || got.Daemon != DaemonIfRunning || got.Resource != contracts.ResourceConnection {
		t.Errorf("inherited facts = %+v", got)
	}
	own, _, _ := tree.Lookup([]string{"session", "gw", "own"})
	if own.Facts().Role != contracts.RoleViewer || own.Facts().Sessions != SessionReads {
		t.Errorf("leaf overrides = %+v", own.Facts())
	}
}

func TestPluginFloorIsOperator(t *testing.T) {
	member := Family(nodeName(t, "box"), contracts.RoleMember, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop))
	if err := mountErr(t, PluginRoot(), member); !errors.Is(err, ErrPluginRole) {
		t.Errorf("plugin family at member: %v, want ErrPluginRole", err)
	}
	viewerLeaf := Family(nodeName(t, "box"), contracts.RoleOperator, Group(nodeName(t, "g"), Leaf(nodeName(t, "get"), contracts.EffectRead, nop).Role(contracts.RoleViewer))).Access(contracts.ResourceConnection)
	if err := mountErr(t, PluginRoot(), viewerLeaf); !errors.Is(err, ErrPluginRole) {
		t.Errorf("plugin leaf redefined to viewer: %v, want ErrPluginRole", err)
	}
	owner := Family(nodeName(t, "box"), contracts.RoleOwner, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	if err := mountErr(t, PluginRoot(), owner); err != nil {
		t.Errorf("plugin owner refused: %v", err)
	}
}

func TestPluginRefusesHostPropertiesOnFamilyGroupAndLeaf(t *testing.T) {
	leaf := Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)
	cases := map[string]TreeNode{
		"family daemon":   Family(nodeName(t, "box"), contracts.RoleOperator, leaf).Daemon(DaemonRequired),
		"group tool":      Family(nodeName(t, "box"), contracts.RoleOperator, Group(nodeName(t, "g"), leaf).Tool(true)),
		"leaf state lock": Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop).StateLocked(true)),
		"leaf reconciled": Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop).Reconciled(true)),
		"leaf announced":  Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop).Announced(false)),
		"leaf core":       Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop).Core(true)),
	}
	for name, node := range cases {
		if err := mountErr(t, PluginRoot(), node); !errors.Is(err, ErrPluginProperty) {
			t.Errorf("%s: %v, want ErrPluginProperty", name, err)
		}
	}
}

func TestWideningLeafPropertiesAreHostOnly(t *testing.T) {
	cases := []struct {
		name   string
		leaf   LeafNode
		native contracts.Role
	}{
		{"core", Leaf(nodeName(t, "put"), contracts.EffectWrite, nop).Core(true), contracts.RoleOperator},
		{"self", Leaf(nodeName(t, "put"), contracts.EffectRead, nop).Self(true), contracts.RoleViewer},
		{"acrossPersons", Leaf(nodeName(t, "put"), contracts.EffectWrite, nop).AcrossPersons(true), contracts.RoleOperator},
	}
	for _, tc := range cases {
		plugin := Family(nodeName(t, "box"), contracts.RoleOperator, tc.leaf).Access(contracts.ResourceConnection)
		if err := mountErr(t, PluginRoot(), plugin); !errors.Is(err, ErrPluginProperty) || !strings.Contains(err.Error(), tc.name) {
			t.Errorf("%s on a plugin leaf: %v, want ErrPluginProperty naming it", tc.name, err)
		}
		native := Family(nodeName(t, "box"), tc.native, tc.leaf)
		if err := mountErr(t, Native(), native); err != nil {
			t.Errorf("%s on a native leaf refused: %v", tc.name, err)
		}
	}
}

func TestContributedFactsCarryThePluginRootValues(t *testing.T) {
	put := Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)
	fam := Family(nodeName(t, "box"), contracts.RoleOperator, put).Access(contracts.ResourceConnection)
	var tree Tree
	if err := tree.Insert(PluginRoot(), fam); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	leaf, _, _ := tree.Lookup([]string{"box", "put"})
	f := leaf.Facts()
	if !f.Contributed || f.Daemon != DaemonNone || f.StateLocked || f.Tool || f.Core || f.Reconciled || !f.Announced {
		t.Errorf("plugin facts = %+v", f)
	}
	if f.Sessions != SessionAll || f.Stewards != SessionAll || f.Role != contracts.RoleOperator {
		t.Errorf("plugin sessions and role = %v, %v, %v", f.Sessions, f.Stewards, f.Role)
	}
}

func TestNativeFactsAreNotContributed(t *testing.T) {
	leaf := mountOne(t, Native(), Leaf(nodeName(t, "whoami"), contracts.EffectRead, nop).Role(contracts.RoleViewer), "whoami")
	f := leaf.Facts()
	if f.Contributed || f.Sessions != SessionAsks || f.Stewards != SessionAll || f.Daemon != DaemonNone || !f.Reconciled {
		t.Errorf("native facts = %+v", f)
	}
}

func TestSessionReadsOnlyAReadEffect(t *testing.T) {
	zero := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.Effect(0), nop))
	if err := mountErr(t, Native(), zero); !errors.Is(err, ErrEffect) {
		t.Errorf("zero effect: %v, want ErrEffect", err)
	}
	reads := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).Sessions(SessionReads))
	if err := mountErr(t, Native(), reads); !errors.Is(err, ErrSessionReads) {
		t.Errorf("session reads a write: %v, want ErrSessionReads", err)
	}
	ok := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Sessions(SessionReads))
	if err := mountErr(t, Native(), ok); err != nil {
		t.Errorf("session reads a read: %v", err)
	}
}

func TestEffectIsNotInheritedFromItsFamily(t *testing.T) {
	fam := Family(nodeName(t, "a"), contracts.RoleViewer, Group(nodeName(t, "g"), Leaf(nodeName(t, "b"), contracts.EffectWrite, nop)))
	var tree Tree
	if err := tree.Insert(Native(), fam); err != nil {
		t.Fatal(err)
	}
	got, _, _ := tree.Lookup([]string{"a", "g", "b"})
	if got.Facts().Effect != contracts.EffectWrite {
		t.Errorf("effect = %v, want its own write", got.Facts().Effect)
	}
}

func TestPluginAdminDerivesSessionsNever(t *testing.T) {
	fam := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "wipe"), contracts.EffectAdmin, nop)).Access(contracts.ResourceConnection)
	var tree Tree
	if err := tree.Insert(PluginRoot(), fam); err != nil {
		t.Fatal(err)
	}
	leaf, _, _ := tree.Lookup([]string{"box", "wipe"})
	if facts := leaf.Facts(); facts.Sessions != SessionNever || facts.Stewards != SessionNever {
		t.Errorf("plugin admin sessions and stewards = %v, %v, want never", facts.Sessions, facts.Stewards)
	}
	wipe := Leaf(nodeName(t, "wipe"), contracts.EffectAdmin, nop)
	for _, opened := range []LeafNode{wipe.Sessions(SessionAll), wipe.Stewards(SessionAll), wipe.Stewards(SessionAsks)} {
		explicit := Family(nodeName(t, "box"), contracts.RoleOperator, opened).Access(contracts.ResourceConnection)
		if err := mountErr(t, PluginRoot(), explicit); !errors.Is(err, ErrSession) {
			t.Errorf("plugin admin opened to a session: %v, want ErrSession", err)
		}
	}
	native := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "wipe"), contracts.EffectAdmin, nop))
	nativeLeaf := mountOne(t, Native(), native, "box", "wipe")
	if nativeLeaf.Facts().Sessions != SessionAsks {
		t.Errorf("native admin sessions = %v, want asks", nativeLeaf.Facts().Sessions)
	}
}

func TestIncompleteRootRefusesSessions(t *testing.T) {
	root := Root{origin: rootNative}
	fam := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectRead, nop))
	if err := mountErr(t, root, fam); !errors.Is(err, ErrSession) {
		t.Errorf("root without sessions: %v, want ErrSession", err)
	}
}

func TestSelfIsOnlyForViewers(t *testing.T) {
	member := Family(nodeName(t, "a"), contracts.RoleMember, Leaf(nodeName(t, "me"), contracts.EffectRead, nop).Self(true))
	if err := mountErr(t, Native(), member); !errors.Is(err, ErrSelf) {
		t.Errorf("self at member: %v, want ErrSelf", err)
	}
	viewer := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "me"), contracts.EffectRead, nop).Self(true))
	if err := mountErr(t, Native(), viewer); err != nil {
		t.Errorf("self at viewer refused: %v", err)
	}
}

func TestParamMarksNeedADeclaredParam(t *testing.T) {
	bare := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Secret())
	if err := mountErr(t, Native(), bare); !errors.Is(err, ErrParam) {
		t.Errorf("secret without param: %v, want ErrParam", err)
	}
	marked := Family(
		nodeName(t, "a"), contracts.RoleViewer,
		Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Param("token", "h", true).Param("name", "h", false).CredentialURL(),
	)
	if err := mountErr(t, Native(), marked); err != nil {
		t.Errorf("a mark after a declared param refused: %v", err)
	}
}

func TestSecretMarksOnlyTheLastParam(t *testing.T) {
	leaf := Leaf(nodeName(t, "login"), contracts.EffectWrite, nop).Role(contracts.RoleOperator).
		Param("user", "h", true).Param("token", "h", true).Secret()
	var tree Tree
	if err := tree.Insert(Native(), leaf); err != nil {
		t.Fatal(err)
	}
	specs := tree.Specs()
	if len(specs) != 1 || len(specs[0].Params) != 2 {
		t.Fatalf("specs = %+v", specs)
	}
	if specs[0].Params[0].Shown != ShownPlain || specs[0].Params[1].Shown != ShownSecret {
		t.Errorf("shown = %v, %v", specs[0].Params[0].Shown, specs[0].Params[1].Shown)
	}
}

func TestOperandMarksOnlyTheLastParam(t *testing.T) {
	base := Leaf(nodeName(t, "create"), contracts.EffectRead, nop).Role(contracts.RoleViewer).Param("tags", "h", false).Param("name", "h", true)
	var tree Tree
	if err := tree.Insert(Native(), base.Operand()); err != nil {
		t.Fatal(err)
	}
	params := tree.Specs()[0].Params
	if len(params) != 2 || params[0].Operand || !params[1].Operand || params[1].Shown != ShownPlain {
		t.Errorf("params = %+v, want only name as a plain operand", params)
	}
	if base.params.list[1].Operand {
		t.Error("the mark reached the leaf it was made from")
	}
	leaf, _, _ := tree.Lookup([]string{"create"})
	if facts := leaf.Facts(); !facts.Params[1].Operand {
		t.Errorf("facts params = %+v, want name as an operand", facts.Params)
	}
	bare := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Operand())
	if err := mountErr(t, Native(), bare); !errors.Is(err, ErrParam) {
		t.Errorf("operand without param: %v, want ErrParam", err)
	}
}

func TestPluginPathTakenWhenTwoContributionsClash(t *testing.T) {
	var tree Tree
	first := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), first); err != nil {
		t.Fatal(err)
	}
	again := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), again); !errors.Is(err, ErrPluginPathTaken) {
		t.Errorf("same contributed path: %v, want ErrPluginPathTaken", err)
	}
}

func TestNativePathTaken(t *testing.T) {
	var tree Tree
	first := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectRead, nop))
	if err := tree.Insert(Native(), first); err != nil {
		t.Fatal(err)
	}
	again := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectRead, nop))
	err := tree.Insert(Native(), again)
	if !errors.Is(err, ErrPathTaken) {
		t.Errorf("same native path: %v, want ErrPathTaken", err)
	}
	if !strings.Contains(fmt.Sprint(err), "command a b:") {
		t.Errorf("same native path: %v, want it to name the command a b", err)
	}
}

func TestContributedPathsOverlap(t *testing.T) {
	var tree Tree
	top := Leaf(nodeName(t, "box"), contracts.EffectRead, nop).Role(contracts.RoleOperator).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), top); err != nil {
		t.Fatal(err)
	}
	fam := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), fam); !errors.Is(err, ErrPathOverlap) {
		t.Errorf("contributed prefix overlap: %v, want ErrPathOverlap", err)
	}
}

func TestContributedLeafOverlapsAMountedFamily(t *testing.T) {
	var tree Tree
	fam := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), fam); err != nil {
		t.Fatal(err)
	}
	top := Leaf(nodeName(t, "box"), contracts.EffectRead, nop).Role(contracts.RoleOperator).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), top); !errors.Is(err, ErrPathOverlap) {
		t.Errorf("contributed leaf over a mounted family: %v, want ErrPathOverlap", err)
	}
}

func TestContributedPathOverlapsANativeCommand(t *testing.T) {
	var tree Tree
	native := Leaf(nodeName(t, "box"), contracts.EffectRead, nop).Role(contracts.RoleViewer)
	if err := tree.Insert(Native(), native); err != nil {
		t.Fatal(err)
	}
	fam := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), fam); !errors.Is(err, ErrPluginPathOverlap) {
		t.Errorf("contributed under a native leaf: %v, want ErrPluginPathOverlap", err)
	}
}

func TestContributionUnderAClosedNativeFamilyIsRefused(t *testing.T) {
	var tree Tree
	native := Family(nodeName(t, "agent"), contracts.RoleViewer, Leaf(nodeName(t, "list"), contracts.EffectRead, nop))
	if err := tree.Insert(Native(), native); err != nil {
		t.Fatal(err)
	}
	contrib := Family(nodeName(t, "agent"), contracts.RoleOperator, Group(nodeName(t, "g"), Leaf(nodeName(t, "put"), contracts.EffectWrite, nop))).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), contrib); !errors.Is(err, ErrPluginFamily) {
		t.Errorf("under closed family: %v, want ErrPluginFamily", err)
	}
	open := Family(nodeName(t, "memory"), contracts.RoleViewer, Leaf(nodeName(t, "list"), contracts.EffectRead, nop)).Plugins(true)
	if err := tree.Insert(Native(), open); err != nil {
		t.Fatal(err)
	}
	openContrib := Family(nodeName(t, "memory"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), openContrib); err != nil {
		t.Errorf("under open family: %v", err)
	}
}

func TestFailedInsertLeavesTheTreeUnchanged(t *testing.T) {
	var tree Tree
	good := Family(nodeName(t, "a"), contracts.RoleViewer, Leaf(nodeName(t, "b"), contracts.EffectRead, nop))
	if err := tree.Insert(Native(), good); err != nil {
		t.Fatal(err)
	}
	bad := Family(
		nodeName(t, "c"), contracts.RoleViewer,
		Leaf(nodeName(t, "x"), contracts.EffectRead, nop),
		Leaf(nodeName(t, "x"), contracts.EffectRead, nop),
	)
	if err := tree.Insert(Native(), bad); !errors.Is(err, ErrPathTaken) {
		t.Fatalf("duplicate inside one family: %v, want ErrPathTaken", err)
	}
	if _, _, ok := tree.Lookup([]string{"c", "x"}); ok {
		t.Error("a refused family left a leaf in the tree")
	}
}

func TestLookupReturnsTheCommandAndTheRestOfTheArguments(t *testing.T) {
	var tree Tree
	fam := Family(
		nodeName(t, "a"), contracts.RoleViewer,
		Group(nodeName(t, "g"), Leaf(nodeName(t, "b"), contracts.EffectRead, nop)),
		Leaf(nodeName(t, "c"), contracts.EffectRead, nop),
	)
	if err := tree.Insert(Native(), fam); err != nil {
		t.Fatal(err)
	}
	leaf, rest, ok := tree.Lookup([]string{"a", "g", "b", "extra", "more"})
	if !ok || leaf.Facts().Path[2] != "b" || len(rest) != 2 || rest[0] != "extra" {
		t.Errorf("Lookup = %v, %v, %v", leaf.Facts().Path, rest, ok)
	}
	if _, _, ok := tree.Lookup([]string{"a", "g"}); ok {
		t.Error("a group path is a command")
	}
	if _, _, ok := tree.Lookup([]string{"a"}); ok {
		t.Error("a family path is a command")
	}
}

func TestSpecsAreDerivedFromFacts(t *testing.T) {
	var tree Tree
	fam := Family(
		nodeName(t, "a"), contracts.RoleViewer,
		Group(
			nodeName(t, "g"),
			Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).Help("help.b").Param("name", "help.name", true).Access(contracts.ResourceFolder),
		),
	).Access(contracts.ResourceConnection).Tool(true)
	if err := tree.Insert(Native(), fam); err != nil {
		t.Fatal(err)
	}
	specs := tree.Specs()
	if len(specs) != 1 {
		t.Fatalf("specs = %d", len(specs))
	}
	spec := specs[0]
	if spec.Access == nil || spec.Access.Resource != contracts.ResourceFolder || spec.Access.Level != contracts.LevelWrite {
		t.Errorf("access = %+v", spec.Access)
	}
	if !spec.Tool || spec.Help != "help.b" || len(spec.Params) != 1 || !spec.Params[0].Required {
		t.Errorf("spec = %+v", spec)
	}
}

func TestMountedLeafExecRunsTheHandler(t *testing.T) {
	ran := false
	leaf := Leaf(nodeName(t, "b"), contracts.EffectRead, func(context.Context, Input) (contracts.Result, error) {
		ran = true
		return contracts.RenderedResult("ok"), nil
	}).Role(contracts.RoleViewer)
	mounted := mountOne(t, Native(), leaf, "b")
	res, err := mounted.Exec(context.Background(), Input{})
	if err != nil || !ran {
		t.Fatalf("Exec: %v, ran %v", err, ran)
	}
	if text, ok := res.Rendered(); !ok || text != "ok" {
		t.Errorf("rendered = %q, %v", text, ok)
	}
	if _, err := (MountedLeaf{}).Exec(context.Background(), Input{}); !errors.Is(err, ErrShape) {
		t.Errorf("zero MountedLeaf Exec: %v, want ErrShape", err)
	}
}

func TestHumanDecidesCallsThePredicate(t *testing.T) {
	leaf := Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).Role(contracts.RoleOperator).HumanDecides(func(args []string) bool {
		return len(args) > 0
	})
	facts := mountOne(t, Native(), leaf, "b").Facts()
	if facts.HumanDecides(nil) || !facts.HumanDecides([]string{"x"}) {
		t.Error("HumanDecides ignores its predicate")
	}
}

func TestWaitAndVerdictAreLeafProperties(t *testing.T) {
	leaf := Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Role(contracts.RoleViewer).Wait(15 * time.Minute).Bound(15 * time.Minute).ExitIsVerdict(true)
	facts := mountOne(t, Native(), leaf, "b").Facts()
	if facts.Wait != 15*time.Minute || !facts.ExitIsVerdict {
		t.Errorf("wait %v, verdict %v", facts.Wait, facts.ExitIsVerdict)
	}
}

func TestLeafBoundReachesFactsAndSpecs(t *testing.T) {
	cases := []struct {
		name string
		leaf LeafNode
		want time.Duration
	}{
		{"undeclared", Leaf(nodeName(t, "b"), contracts.EffectRead, nop), DefaultBound},
		{"declared", Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Bound(5 * time.Minute), 5 * time.Minute},
	}
	for _, tc := range cases {
		var tree Tree
		if err := tree.Insert(Native(), Family(nodeName(t, "a"), contracts.RoleViewer, tc.leaf)); err != nil {
			t.Fatalf("%s: Insert: %v", tc.name, err)
		}
		mounted, _, _ := tree.Lookup([]string{"a", "b"})
		if got := mounted.Facts().Bound; got != tc.want {
			t.Errorf("%s: Facts().Bound = %v, want %v", tc.name, got, tc.want)
		}
		if got := tree.Specs()[0].Bound; got != tc.want {
			t.Errorf("%s: Specs()[0].Bound = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestLeafBoundThatIsNotPositiveIsRefused(t *testing.T) {
	for _, bound := range []time.Duration{0, -time.Second} {
		leaf := Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Role(contracts.RoleViewer).Bound(bound)
		if err := mountErr(t, Native(), leaf); !errors.Is(err, ErrBound) {
			t.Errorf("Bound(%v): Insert error = %v, want ErrBound", bound, err)
		}
	}
}

func TestLeafBoundMustCoverItsWait(t *testing.T) {
	cases := []struct {
		name    string
		leaf    LeafNode
		refused bool
	}{
		{"wait beyond DefaultBound without bound", Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Wait(DefaultBound + time.Second), true},
		{"wait within DefaultBound without bound", Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Wait(DefaultBound), false},
		{"wait beyond the bound", Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Wait(15 * time.Minute).Bound(14 * time.Minute), true},
		{"wait equal to the bound", Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Wait(15 * time.Minute).Bound(15 * time.Minute), false},
		{"wait below the bound", Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Wait(5 * time.Minute).Bound(15 * time.Minute), false},
		{"bound without wait", Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Bound(time.Second), false},
	}
	for _, tc := range cases {
		err := mountErr(t, Native(), tc.leaf.Role(contracts.RoleViewer))
		if refused := errors.Is(err, ErrBound); refused != tc.refused || (!tc.refused && err != nil) {
			t.Errorf("%s: Insert error = %v, want refused %v", tc.name, err, tc.refused)
		}
	}
}

func TestLeafSessionParamReachesFacts(t *testing.T) {
	cases := []struct {
		name string
		leaf LeafNode
		want string
	}{
		{"undeclared", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).Param("session", "help.session", true), ""},
		{"declared on a param", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).Param("session", "help.session", true).SessionParam("session"), "session"},
		{"declared on a value param", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).SessionParam("session").ValueParam("session", "help.session", false), "session"},
	}
	for _, tc := range cases {
		facts := mountOne(t, Native(), tc.leaf.Role(contracts.RoleOperator), "b").Facts()
		if facts.SessionParam != tc.want {
			t.Errorf("%s: Facts().SessionParam = %q, want %q", tc.name, facts.SessionParam, tc.want)
		}
	}
}

func TestLeafAcrossPersonsReachesFacts(t *testing.T) {
	cases := []struct {
		name string
		leaf LeafNode
		want bool
	}{
		{"undeclared", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop), false},
		{"declared", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).AcrossPersons(true), true},
		{"declared false", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).AcrossPersons(false), false},
	}
	for _, tc := range cases {
		facts := mountOne(t, Native(), tc.leaf.Role(contracts.RoleOperator), "b").Facts()
		if facts.AcrossPersons != tc.want {
			t.Errorf("%s: Facts().AcrossPersons = %v, want %v", tc.name, facts.AcrossPersons, tc.want)
		}
	}
}

func TestLeafSessionParamMustNameADeclaredParam(t *testing.T) {
	cases := []struct {
		name string
		leaf LeafNode
	}{
		{"no param declared", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).SessionParam("session")},
		{"another param declared", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).Param("name", "help.name", true).SessionParam("session")},
		{"empty name", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).SessionParam("")},
		{"empty name with an empty param", Leaf(nodeName(t, "b"), contracts.EffectWrite, nop).Param("", "help.empty", false).SessionParam("")},
	}
	for _, tc := range cases {
		if err := mountErr(t, Native(), tc.leaf.Role(contracts.RoleOperator)); !errors.Is(err, ErrParam) {
			t.Errorf("%s: Insert error = %v, want ErrParam", tc.name, err)
		}
	}
}

func TestNameRefusesEmptyAndInvalidText(t *testing.T) {
	for _, text := range []string{"", "a b", "a*", "Caps"} {
		if _, err := ParseName(text); !errors.Is(err, ErrInvalidName) {
			t.Errorf("ParseName(%q) = %v, want ErrInvalidName", text, err)
		}
	}
	if name, err := ParseName("ok"); err != nil || name.String() != "ok" {
		t.Errorf("ParseName(ok) = %v, %v", name, err)
	}
}

func TestParamDeclarationsDoNotShareTheirSlice(t *testing.T) {
	base := Leaf(nodeName(t, "a"), contracts.EffectRead, nop)
	base.params.list = append(make([]Param, 0, 4), newParam("first", "h", false, false))
	left := base.Param("left", "h", false)
	right := base.ValueParam("right", "h", false)
	if len(base.params.list) != 1 || base.params.list[0].Name != "first" {
		t.Fatalf("base params = %+v, want only first", base.params.list)
	}
	if left.params.list[1].Name != "left" || right.params.list[1].Name != "right" || !right.params.list[1].ValueRequired {
		t.Errorf("left = %+v, right = %+v", left.params.list, right.params.list)
	}
}

func TestMarksDoNotWriteTheSharedDeclarations(t *testing.T) {
	marks := []struct {
		name string
		leaf func(LeafNode) LeafNode
		want Shown
	}{
		{"secret", LeafNode.Secret, ShownSecret},
		{"credential url", LeafNode.CredentialURL, ShownCredentialURL},
		{"command line", LeafNode.CommandLine, ShownCommand},
	}
	for _, mark := range marks {
		t.Run(mark.name, func(t *testing.T) {
			base := Leaf(nodeName(t, "a"), contracts.EffectRead, nop).Param("name", "h", true)
			marked := mark.leaf(base)
			if base.params.list[0].Shown != ShownPlain {
				t.Errorf("shared leaf base shown = %v, want plain", base.params.list[0].Shown)
			}
			if marked.params.list[0].Shown != mark.want {
				t.Errorf("marked leaf shown = %v, want %v", marked.params.list[0].Shown, mark.want)
			}
		})
	}
}

func TestShownOutsideItsClosedTypeIsRefused(t *testing.T) {
	for _, shown := range []Shown{0, 9} {
		leaf := Leaf(nodeName(t, "b"), contracts.EffectRead, nop).Role(contracts.RoleViewer).Param("name", "h", false)
		leaf.params.list[0].Shown = shown
		if err := mountErr(t, Native(), leaf); !errors.Is(err, ErrOverride) {
			t.Errorf("shown %d: %v, want ErrOverride", shown, err)
		}
	}
}

func TestTreeCopiesDoNotShareTheirInsertions(t *testing.T) {
	var base Tree
	for _, name := range []string{"a", "b", "c"} {
		if err := base.Insert(Native(), Leaf(nodeName(t, name), contracts.EffectRead, nop).Role(contracts.RoleViewer)); err != nil {
			t.Fatal(err)
		}
	}
	original := base
	copied := base
	if err := original.Insert(Native(), Leaf(nodeName(t, "x"), contracts.EffectRead, nop).Role(contracts.RoleViewer)); err != nil {
		t.Fatal(err)
	}
	if err := copied.Insert(Native(), Leaf(nodeName(t, "y"), contracts.EffectRead, nop).Role(contracts.RoleViewer)); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := original.Lookup([]string{"x"}); !ok {
		t.Error("original lost its own leaf x after the copy inserted y")
	}
	if _, _, ok := original.Lookup([]string{"y"}); ok {
		t.Error("original sees leaf y inserted in its copy")
	}
	if _, _, ok := copied.Lookup([]string{"x"}); ok {
		t.Error("copy sees leaf x inserted in the original")
	}
}

func TestIdentifiedInheritsAndTheLeafOverrides(t *testing.T) {
	fam := Family(
		nodeName(t, "session"), contracts.RoleViewer,
		Group(
			nodeName(t, "gw"),
			Leaf(nodeName(t, "inherit"), contracts.EffectRead, nop),
			Leaf(nodeName(t, "own"), contracts.EffectRead, nop).Identified(false),
		).Identified(true),
		Leaf(nodeName(t, "plain"), contracts.EffectRead, nop),
		Group(nodeName(t, "off"), Leaf(nodeName(t, "shut"), contracts.EffectRead, nop)).Identified(false),
	).Identified(true)
	var tree Tree
	if err := tree.Insert(Native(), fam); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	inherit, _, _ := tree.Lookup([]string{"session", "gw", "inherit"})
	if !inherit.Facts().Identified {
		t.Errorf("leaf under an identified group: Identified = false, want true")
	}
	own, _, _ := tree.Lookup([]string{"session", "gw", "own"})
	if own.Facts().Identified {
		t.Errorf("leaf overriding its group: Identified = true, want false")
	}
	plain, _, _ := tree.Lookup([]string{"session", "plain"})
	if !plain.Facts().Identified {
		t.Errorf("leaf under an identified family: Identified = false, want true")
	}
	shut, _, _ := tree.Lookup([]string{"session", "off", "shut"})
	if shut.Facts().Identified {
		t.Errorf("leaf under a group that clears Identified: Identified = true, want false")
	}
}

func TestIdentifiedDefaultsToFalse(t *testing.T) {
	leaf := mountOne(t, Native(), Leaf(nodeName(t, "whoami"), contracts.EffectRead, nop).Role(contracts.RoleViewer), "whoami")
	if leaf.Facts().Identified {
		t.Errorf("unset Identified = true, want false")
	}
}

func TestPluginNodeMayRequireAnIdentity(t *testing.T) {
	fam := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "get"), contracts.EffectRead, nop)).Identified(true).Access(contracts.ResourceConnection)
	var tree Tree
	if err := tree.Insert(PluginRoot(), fam); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	leaf, _, _ := tree.Lookup([]string{"box", "get"})
	if !leaf.Facts().Identified || !leaf.Facts().Contributed {
		t.Errorf("plugin facts = %+v, want Identified and Contributed", leaf.Facts())
	}
}

func TestSessionOwnMountsOnlyWithATargetParam(t *testing.T) {
	named := Leaf(nodeName(t, "open"), contracts.EffectWrite, nop).Param("target", "cli.help.target", true).SessionParam("target")
	var tree Tree
	if err := tree.Insert(Native(), Family(nodeName(t, "box"), contracts.RoleMember, named).Sessions(SessionOwn)); err != nil {
		t.Fatalf("own leaf naming a session: %v", err)
	}
	leaf, _, _ := tree.Lookup([]string{"box", "open"})
	if leaf.Facts().Sessions != SessionOwn {
		t.Errorf("sessions = %v, want own", leaf.Facts().Sessions)
	}
	unnamed := Leaf(nodeName(t, "open"), contracts.EffectWrite, nop)
	if err := mountErr(t, Native(), Family(nodeName(t, "box"), contracts.RoleMember, unnamed).Sessions(SessionOwn)); !errors.Is(err, ErrSessionOwn) {
		t.Errorf("own leaf naming no session: %v, want ErrSessionOwn", err)
	}
	if err := mountErr(t, Native(), Family(nodeName(t, "box"), contracts.RoleMember, unnamed).Stewards(SessionOwn)); !errors.Is(err, ErrSessionOwn) {
		t.Errorf("steward own leaf naming no session: %v, want ErrSessionOwn", err)
	}
}

func TestClosedNativeFamilyRefusesAPluginContributionMountedBefore(t *testing.T) {
	var tree Tree
	contrib := Family(nodeName(t, "agent"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), contrib); err != nil {
		t.Fatal(err)
	}
	native := Family(nodeName(t, "agent"), contracts.RoleViewer, Leaf(nodeName(t, "list"), contracts.EffectRead, nop))
	if err := tree.Insert(Native(), native); !errors.Is(err, ErrPluginFamily) {
		t.Fatalf("closed native family after a plugin: %v, want ErrPluginFamily", err)
	}
	if _, _, ok := tree.Lookup([]string{"agent", "list"}); ok {
		t.Errorf("the refused native family left a leaf in the tree")
	}
	if _, _, ok := tree.Lookup([]string{"agent", "put"}); !ok {
		t.Errorf("the plugin command vanished after the refused native family")
	}
}

func TestOpenNativeFamilyAcceptsAPluginContributionMountedBefore(t *testing.T) {
	var tree Tree
	contrib := Family(nodeName(t, "memory"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	if err := tree.Insert(PluginRoot(), contrib); err != nil {
		t.Fatal(err)
	}
	native := Family(nodeName(t, "memory"), contracts.RoleViewer, Leaf(nodeName(t, "list"), contracts.EffectRead, nop)).Plugins(true)
	if err := tree.Insert(Native(), native); err != nil {
		t.Fatalf("open native family after a plugin: %v", err)
	}
	for _, path := range [][]string{{"memory", "list"}, {"memory", "put"}} {
		if _, _, ok := tree.Lookup(path); !ok {
			t.Errorf("Lookup(%v) found nothing", path)
		}
	}
}

func TestGroupOpenDoesNotOpenAClosedNativeFamily(t *testing.T) {
	native := Family(nodeName(t, "agent"), contracts.RoleViewer, Group(nodeName(t, "g"), Leaf(nodeName(t, "list"), contracts.EffectRead, nop)).Plugins(true))
	contrib := Family(nodeName(t, "agent"), contracts.RoleOperator, Group(nodeName(t, "g"), Leaf(nodeName(t, "put"), contracts.EffectWrite, nop))).Access(contracts.ResourceConnection)

	var pluginFirst Tree
	if err := pluginFirst.Insert(PluginRoot(), contrib); err != nil {
		t.Fatal(err)
	}
	if err := pluginFirst.Insert(Native(), native); !errors.Is(err, ErrPluginFamily) {
		t.Errorf("plugin first, group-open native family: %v, want ErrPluginFamily", err)
	}

	var nativeFirst Tree
	if err := nativeFirst.Insert(Native(), native); err != nil {
		t.Fatal(err)
	}
	if err := nativeFirst.Insert(PluginRoot(), contrib); !errors.Is(err, ErrPluginFamily) {
		t.Errorf("native first, group-open native family: %v, want ErrPluginFamily", err)
	}
}

func TestPluginCommandWithoutAccessIsRefused(t *testing.T) {
	bare := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop))
	err := mountErr(t, PluginRoot(), bare)
	if !errors.Is(err, ErrPluginAccess) {
		t.Fatalf("plugin command without access: %v, want ErrPluginAccess", err)
	}
	if !strings.Contains(err.Error(), "box put") {
		t.Errorf("refusal %q does not name the command path", err)
	}
	owner := Family(nodeName(t, "box"), contracts.RoleOwner, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop))
	if err := mountErr(t, PluginRoot(), owner); !errors.Is(err, ErrPluginAccess) {
		t.Errorf("plugin owner command without access: %v, want ErrPluginAccess", err)
	}
	explicitEmpty := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop).Access(""))
	if err := mountErr(t, PluginRoot(), explicitEmpty); !errors.Is(err, ErrPluginAccess) {
		t.Errorf("plugin command with empty access: %v, want ErrPluginAccess", err)
	}
}

func TestPluginAccessMayBeDeclaredAtAnyLevel(t *testing.T) {
	cases := []struct {
		name string
		node TreeNode
		want contracts.Resource
		path []string
	}{
		{"family", Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection), contracts.ResourceConnection, []string{"box", "put"}},
		{"group", Family(nodeName(t, "box"), contracts.RoleOperator, Group(nodeName(t, "g"), Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceFolder)), contracts.ResourceFolder, []string{"box", "g", "put"}},
		{"leaf", Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop).Access(contracts.ResourceFolder)), contracts.ResourceFolder, []string{"box", "put"}},
	}
	for _, tc := range cases {
		var tree Tree
		if err := tree.Insert(PluginRoot(), tc.node); err != nil {
			t.Errorf("%s: plugin command with access refused: %v", tc.name, err)
			continue
		}
		leaf, _, ok := tree.Lookup(tc.path)
		if !ok || leaf.Facts().Resource != tc.want {
			t.Errorf("%s: mounted command %v resource = %q, want %q", tc.name, tc.path, leaf.Facts().Resource, tc.want)
		}
	}
}

func TestCopiedTreeDoesNotShareFamilies(t *testing.T) {
	var original Tree
	if err := original.Insert(Native(), Family(nodeName(t, "home"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop))); err != nil {
		t.Fatalf("native family refused: %v", err)
	}
	copied := original
	if err := copied.Insert(Native(), Family(nodeName(t, "vault"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop))); err != nil {
		t.Fatalf("native family in the copy refused: %v", err)
	}
	contribution := func() TreeNode {
		return Family(nodeName(t, "vault"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop)).Access(contracts.ResourceConnection)
	}
	if err := copied.Insert(PluginRoot(), contribution()); !errors.Is(err, ErrPluginFamily) {
		t.Errorf("contribution under a closed family of the copy: %v, want ErrPluginFamily", err)
	}
	if err := original.Insert(PluginRoot(), contribution()); err != nil {
		t.Errorf("contribution under a family only the copy declared refused in the original: %v", err)
	}
}

func TestNativeAccessStaysOptional(t *testing.T) {
	bare := Family(nodeName(t, "box"), contracts.RoleOperator, Leaf(nodeName(t, "put"), contracts.EffectWrite, nop))
	if err := mountErr(t, Native(), bare); err != nil {
		t.Errorf("native command without access refused: %v", err)
	}
}
