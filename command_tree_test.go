package contracts

import (
	"context"
	"errors"
	"slices"
	"testing"
)

const (
	familyUI       = "ui"
	familySession  = "session"
	commandCatalog = "catalog"
	commandSave    = "save"
	commandPrefs   = "prefs"
	commandSet     = "set"
	paramProfile   = "profile"
	paramValue     = "value"
	helpKey        = "help"
	pluginA        = "pluginA"
	coreOwner      = "core"
)

func handler(context.Context, Input) (Result, error) { return Result{}, nil }

func buildWant(t *testing.T, want error, families ...*Definition) []Leaf {
	t.Helper()
	leaves, err := Build(families...)
	if !errors.Is(err, want) {
		t.Fatalf("Build error = %v, want %v", err, want)
	}
	return leaves
}

func TestBuildGivesEachLeafTheValuesItInherits(t *testing.T) {
	leaves := buildWant(
		t, nil,
		Family(familyUI).
			Role(Viewer).
			Agents(AgentsRun).
			Reach(ReachOf(UIReachAll())).
			Access(ResourceFolder, LevelRead).
			Commands(
				Command(commandCatalog).Reads().Run(handler),
				Command(commandPrefs).Role(Member).Agents(AgentsNever).Subcommands(
					Sub(commandSet).Param(paramProfile, helpKey, true).Run(handler),
				),
			),
	)
	if len(leaves) != 2 {
		t.Fatalf("leaves = %d, want 2", len(leaves))
	}
	catalog, set := leaves[0], leaves[1]
	if catalog.Role() != Viewer || catalog.Agents() != AgentsRun || !catalog.Reads() || !catalog.Reach().All() {
		t.Fatalf("catalog = %+v", catalog)
	}
	if catalog.Access() != (Access{Resource: ResourceFolder, Level: LevelRead}) {
		t.Fatalf("catalog access = %+v", catalog.Access())
	}
	if set.Role() != Member || set.Agents() != AgentsNever || set.Reads() || !set.Reach().All() {
		t.Fatalf("set = %+v: reads must not be inherited, role and agents are redefined", set)
	}
	if !slices.Equal(set.Path(), []string{familyUI, commandPrefs, commandSet}) {
		t.Fatalf("set path = %v", set.Path())
	}
	if len(set.Params()) != 1 || set.Params()[0].Name != paramProfile {
		t.Fatalf("set params = %+v", set.Params())
	}
}

func TestInvariantI1EveryLeafHasARole(t *testing.T) {
	buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(Command(commandCatalog).Run(handler)))
	buildWant(t, ErrNoRole, Family(familyUI).Commands(Command(commandCatalog).Run(handler)))
	buildWant(t, ErrRole, Family(familyUI).Role(unknownRole()).Commands(Command(commandCatalog).Run(handler)))
}

func TestInvariantI2EveryLeafHasAnAgentsAnswer(t *testing.T) {
	leaves := buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(Command(commandCatalog).Run(handler)))
	if leaves[0].Agents() != AgentsNever {
		t.Fatalf("undeclared agents = %v, want never", leaves[0].Agents())
	}
	buildWant(t, ErrAgents, Family(familyUI).Role(Viewer).Agents(unknownAgents()).Commands(Command(commandCatalog).Run(handler)))
}

func TestInvariantI3EveryLeafHasAHandler(t *testing.T) {
	buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(Command(commandCatalog).Run(handler)))
	buildWant(t, ErrNoRun, Family(familyUI).Role(Viewer).Commands(Command(commandCatalog)))
	buildWant(t, ErrRunOnBranch, Family(familyUI).Role(Viewer).Run(handler).Commands(Command(commandCatalog).Run(handler)))
}

func TestInvariantI4PathsAreDeclaredOnce(t *testing.T) {
	buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(
		Command(commandCatalog).Run(handler),
		Command(commandSave).Run(handler),
	))
	buildWant(t, ErrDuplicatePath, Family(familyUI).Role(Viewer).Commands(
		Command(commandCatalog).Run(handler),
		Command(commandCatalog).Run(handler),
	))
}

func TestInvariantI5FamilyRootsAreDeclaredOnce(t *testing.T) {
	buildWant(
		t, nil,
		Family(familyUI).Role(Viewer).Commands(Command(commandCatalog).Run(handler)),
		Family(familySession).Role(Viewer).Commands(Command(commandCatalog).Run(handler)),
	)
	buildWant(
		t, ErrDuplicatePath,
		Family(familyUI).Role(Viewer).Commands(Command(commandCatalog).Run(handler)),
		Family(familyUI).Role(Viewer).Commands(Command(commandSave).Run(handler)),
	)
}

func TestInvariantI6TreeIsAtMostThreeLevels(t *testing.T) {
	buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(
		Command(commandPrefs).Subcommands(Sub(commandSet).Run(handler)),
	))
	buildWant(t, ErrDepth, Family(familyUI).Role(Viewer).Commands(
		Command(commandPrefs).Subcommands(Sub(commandSet).Subcommands(Sub("deep").Run(handler))),
	))
	buildWant(t, ErrDepth, Family(familyUI).Role(Viewer).Commands(
		Command(commandPrefs).Commands(Command(commandSet).Run(handler)),
	))
}

func TestInvariantI7ReadOnlyCommandDoesNotWrite(t *testing.T) {
	buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(
		Command(commandCatalog).Reads().Access(ResourceConnection, LevelRead).Run(handler),
		Command(commandSave).Access(ResourceConnection, LevelWrite).Run(handler),
	))
	buildWant(t, ErrReads, Family(familyUI).Role(Viewer).Commands(
		Command(commandCatalog).Reads().Access(ResourceConnection, LevelWrite).Run(handler),
	))
}

func TestInvariantI8DeclaredAccessIsValid(t *testing.T) {
	buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(
		Command(commandSave).Access(ResourceFolder, LevelWrite).Run(handler),
	))
	buildWant(t, ErrAccess, Family(familyUI).Role(Viewer).Commands(
		Command(commandSave).Access(ResourceFolder, unknownLevel()).Run(handler),
	))
	buildWant(t, ErrAccess, Family(familyUI).Role(Viewer).Commands(
		Command(commandSave).Access("", LevelWrite).Run(handler),
	))
}

func TestInvariantI9NamesAndParametersAreWellFormed(t *testing.T) {
	buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(
		Command("set-budget").Param(paramProfile, helpKey, true).Run(handler),
	))
	buildWant(t, ErrName, Family(familyUI).Role(Viewer).Commands(Command("Set_Budget").Run(handler)))
	buildWant(t, ErrName, Family(familyUI).Role(Viewer).Commands(
		Command(commandSave).Param("", helpKey, false).Run(handler),
	))
	buildWant(t, ErrDuplicateParam, Family(familyUI).Role(Viewer).Commands(
		Command(commandSave).Param(paramProfile, helpKey, true).Param(paramProfile, helpKey, false).Run(handler),
	))
}

func TestRoleOnlyGoesLowerExplicitly(t *testing.T) {
	buildWant(t, nil, Family(familyUI).Role(Operator).Commands(
		Command("role-map").Role(Owner).Run(handler),
	))
	buildWant(t, ErrRoleLowered, Family(familyUI).Role(Operator).Commands(
		Command("role-map").Role(Member).Run(handler),
	))
	leaves := buildWant(t, nil, Family(familyUI).Role(Operator).Commands(
		Command("role-map").LowerRole(Member).Run(handler),
	))
	if leaves[0].Role() != Member {
		t.Fatalf("lowered role = %v, want member", leaves[0].Role())
	}
}

func TestReachIsInheritedUnlessTheNodeSetsIt(t *testing.T) {
	leaves := buildWant(t, nil, Family(familyUI).Role(Viewer).Reach(ReachOf(UIReachPlugins(pluginA))).Commands(
		Command(commandCatalog).Run(handler),
		Command(commandSave).Reach(ReachOwner()).Run(handler),
	))
	if !leaves[0].Reach().Allows("", pluginA) {
		t.Fatal("catalog must inherit the reach of its family")
	}
	if leaves[1].Reach().Allows(coreOwner, pluginA) {
		t.Fatal("save sets owner only, pluginA is not its owner")
	}
	defaults := buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(Command(commandCatalog).Run(handler)))
	if defaults[0].Reach().Allows(coreOwner, pluginA) {
		t.Fatal("an undeclared reach must be the owning plugin alone")
	}
}

func TestSharedParametersAreAddedExplicitlyToTheirNode(t *testing.T) {
	shared := Shared{}.Param(paramProfile, helpKey, true)
	leaves := buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(
		Command(commandSet).Shared(shared).Param(paramValue, helpKey, false).Run(handler),
		Command(commandCatalog).Run(handler),
	))
	names := make([]string, 0, len(leaves[0].Params()))
	for _, param := range leaves[0].Params() {
		names = append(names, param.Name)
	}
	if !slices.Equal(names, []string{paramProfile, paramValue}) {
		t.Fatalf("set params = %v", names)
	}
	if len(leaves[1].Params()) != 0 {
		t.Fatalf("catalog must not take the shared parameters: %+v", leaves[1].Params())
	}
	buildWant(t, ErrDuplicateParam, Family(familyUI).Role(Viewer).Commands(
		Command(commandSet).Param(paramProfile, helpKey, true).Shared(shared).Run(handler),
	))
}

func TestBuildReportsTheNodeThatBreaksAnInvariant(t *testing.T) {
	_, err := Build(Family(familyUI).Role(Viewer).Commands(Command(commandCatalog)))
	node, ok := errors.AsType[*NodeError](err)
	if !ok || !slices.Equal(node.Path, []string{familyUI, commandCatalog}) {
		t.Fatalf("error = %v, want a node error on ui catalog", err)
	}
	if !errors.Is(err, ErrNoRun) {
		t.Fatalf("error = %v, want the no handler sentinel", err)
	}
}

func TestFamilyWithoutCommandIsRefused(t *testing.T) {
	buildWant(t, ErrEmptyFamily, Family(familyUI).Role(Viewer).Run(handler))
	buildWant(t, ErrEmptyFamily, Family(familyUI).Role(Viewer))
}

func TestBranchRefusesWhatOnlyALeafReads(t *testing.T) {
	sub := func() *Definition { return Sub(commandSet).Run(handler) }
	buildWant(t, ErrBranchField, Family(familyUI).Role(Viewer).Commands(Command(commandPrefs).Help(helpKey).Subcommands(sub())))
	buildWant(t, ErrBranchField, Family(familyUI).Role(Viewer).Commands(Command(commandPrefs).Reads().Subcommands(sub())))
	buildWant(t, ErrBranchField, Family(familyUI).Role(Viewer).Commands(Command(commandPrefs).Param(paramProfile, helpKey, false).Subcommands(sub())))
	buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(Command(commandPrefs).Subcommands(sub())))
}

func TestNilFamilyIsRefused(t *testing.T) {
	buildWant(t, ErrNilNode, nil)
}

func TestEmptyAccessIsRefused(t *testing.T) {
	buildWant(t, ErrAccess, Family(familyUI).Role(Viewer).Commands(Command(commandCatalog).Access("", "").Run(handler)))
}

func TestLowerRoleToNothingIsRefused(t *testing.T) {
	buildWant(t, ErrRole, Family(familyUI).Role(Owner).Commands(Command(commandCatalog).LowerRole(0).Run(handler)))
}

func TestAskingCommandKeepsItsAgents(t *testing.T) {
	leaves := buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(Command(commandCatalog).Agents(AgentsAsk).Run(handler)))
	if len(leaves) != 1 || leaves[0].Agents() != AgentsAsk {
		t.Fatalf("leaves = %+v, want one command asking agents", leaves)
	}
}

func TestRoleZeroIsRefused(t *testing.T) {
	buildWant(t, ErrRole, Family(familyUI).Role(0).Commands(Command(commandCatalog).Run(handler)))
}

func TestParamNameMustBeASegment(t *testing.T) {
	buildWant(t, ErrName, Family(familyUI).Role(Viewer).Commands(Command(commandSave).Param("Profile", helpKey, false).Run(handler)))
}

func TestValueParamNeedsAValue(t *testing.T) {
	leaves := buildWant(t, nil, Family(familyUI).Role(Viewer).Commands(Command(commandSave).ValueParam(paramProfile, helpKey, false).Run(handler)))
	params := leaves[0].Params()
	if len(params) != 1 || params[0].Required || !params[0].ValueRequired {
		t.Fatalf("params = %+v, want one optional parameter that needs a value", params)
	}
}

func TestSharedOrValueParamOnABranchIsRefused(t *testing.T) {
	sub := Sub(commandSet).Run(handler)
	buildWant(t, ErrBranchField, Family(familyUI).Role(Viewer).Commands(Command(commandPrefs).Shared(Shared{}.Param(paramProfile, helpKey, true)).Subcommands(sub)))
	buildWant(t, ErrBranchField, Family(familyUI).Role(Viewer).Commands(Command(commandPrefs).ValueParam(paramProfile, helpKey, true).Subcommands(Sub(commandSet).Run(handler))))
}

func TestReadsIsRefusedUnderAnInheritedWrite(t *testing.T) {
	buildWant(t, ErrReads, Family(familyUI).Role(Viewer).Access(ResourceFolder, LevelWrite).Commands(Command(commandCatalog).Reads().Run(handler)))
}

func TestNilNodeNamesWhereItSits(t *testing.T) {
	_, err := Build(Family(familyUI).Role(Viewer).Commands(nil))
	nodeErr, ok := errors.AsType[*NodeError](err)
	if !errors.Is(err, ErrNilNode) || !ok || !slices.Equal(nodeErr.Path, []string{familyUI}) {
		t.Fatalf("error = %v, want a node error at %q", err, familyUI)
	}
}

func TestNodeErrorRendersWhatItHas(t *testing.T) {
	cases := []struct {
		name string
		err  *NodeError
		want string
	}{
		{"path and cause", &NodeError{Path: []string{familyUI, commandSave}, Err: ErrNoRun}, "ui save: " + ErrNoRun.Error()},
		{"path only", &NodeError{Path: []string{familyUI}}, familyUI},
		{"cause only", &NodeError{Err: ErrNilNode}, ErrNilNode.Error()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.err.Error(); got != c.want {
				t.Fatalf("Error() = %q, want %q", got, c.want)
			}
		})
	}
}

func unknownRole() Role { return Role(9) }

func unknownAgents() Agents { return Agents(9) }

func unknownLevel() Level { return Level("lu") }
