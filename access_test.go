package contracts

import (
	"slices"
	"strings"
	"testing"
)

type familyAccess struct {
	resource Resource
	levels   []Level
}

func expectedFamilies() map[string]familyAccess {
	return map[string]familyAccess{
		"drive":    {ResourceFolder, []Level{LevelRead, LevelWrite}},
		"mail":     {ResourceMailbox, []Level{LevelRead, LevelDraft, LevelSend}},
		"github":   {ResourceRepo, []Level{LevelRead, LevelPush, LevelOpenPR}},
		"claude":   {ResourceConnection, []Level{LevelUse}},
		"identity": {ResourceConnection, []Level{LevelSpeak}},
		"executor": {ResourceProject, []Level{LevelRun}},
	}
}

func verbOfLevel(level Level) string {
	return map[Level]string{
		LevelRead:   "read",
		LevelWrite:  "write",
		LevelDraft:  "draft",
		LevelSend:   "send",
		LevelPush:   "push",
		LevelOpenPR: "pr open",
		LevelUse:    "use",
		LevelSpeak:  "speak",
		LevelRun:    "run",
	}[level]
}

func TestEveryFamilyLevelIsDeclared(t *testing.T) {
	for family, want := range expectedFamilies() {
		for _, level := range want.levels {
			verb := family + " " + verbOfLevel(level)
			got, ok := AccessOf(verb)
			if !ok {
				t.Errorf("verb %q is not declared in the table", verb)
				continue
			}
			if got.Resource != want.resource || got.Level != level {
				t.Errorf("AccessOf(%q) = %+v, want resource %q and level %q", verb, got, want.resource, level)
			}
		}
	}
}

func TestEveryDeclaredVerbBelongsToAFamilyLevel(t *testing.T) {
	families := expectedFamilies()
	for _, verb := range Verbs() {
		family, _, _ := strings.Cut(verb, " ")
		want, ok := families[family]
		if !ok {
			t.Errorf("verb %q belongs to no known family", verb)
			continue
		}
		access, _ := AccessOf(verb)
		if access.Resource != want.resource || !slices.Contains(want.levels, access.Level) {
			t.Errorf("verb %q declares %+v, which its family %q does not allow", verb, access, family)
		}
	}
}

func TestUndeclaredVerbIsNotInTheTable(t *testing.T) {
	for _, verb := range []string{"drive delete", "mail", "", "session send"} {
		if _, ok := AccessOf(verb); ok {
			t.Errorf("AccessOf(%q) declares a verb the table does not hold", verb)
		}
	}
}

func TestVerbsAreSortedAndComplete(t *testing.T) {
	verbs := Verbs()
	if !slices.IsSorted(verbs) {
		t.Errorf("Verbs() is not sorted: %v", verbs)
	}
	count := 0
	for _, family := range expectedFamilies() {
		count += len(family.levels)
	}
	if len(verbs) != count {
		t.Errorf("Verbs() lists %d verbs, want %d (one per family level)", len(verbs), count)
	}
}
