package contracts

import (
	"slices"
	"strings"
	"testing"
)

func familyResources() map[string]Resource {
	return map[string]Resource{
		"drive":    ResourceFolder,
		"mail":     ResourceMailbox,
		"calendar": ResourceConnection,
		"channel":  ResourceConnection,
		"message":  ResourceConnection,
	}
}

func TestEveryDeclaredVerbBelongsToItsFamilyResource(t *testing.T) {
	families := familyResources()
	for _, verb := range Verbs() {
		family, _, _ := strings.Cut(verb, " ")
		want, ok := families[family]
		if !ok {
			t.Errorf("verb %q belongs to no known family", verb)
			continue
		}
		access, _ := AccessOf(verb)
		if access.Resource != want {
			t.Errorf("verb %q declares resource %q, want %q", verb, access.Resource, want)
		}
	}
}

func TestDeclaredCouplesArePinned(t *testing.T) {
	cases := map[string]Access{
		"drive ls":        {ResourceFolder, LevelRead},
		"drive write":     {ResourceFolder, LevelWrite},
		"mail draft":      {ResourceMailbox, LevelDraft},
		"mail send":       {ResourceMailbox, LevelSend},
		"calendar invite": {ResourceConnection, LevelSend},
		"channel post":    {ResourceConnection, LevelSend},
		"message delete":  {ResourceConnection, LevelWrite},
	}
	for verb, want := range cases {
		got, ok := AccessOf(verb)
		if !ok || got != want {
			t.Errorf("AccessOf(%q) = %+v, %v, want %+v", verb, got, ok, want)
		}
	}
}

func TestUndeclaredVerbIsNotInTheTable(t *testing.T) {
	for _, verb := range []string{"drive delete", "mail", "", "session send", "discord channel read", "github push"} {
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
	if len(verbs) != 20 {
		t.Errorf("Verbs() lists %d verbs, want 20", len(verbs))
	}
}

func TestEveryListedVerbIsDeclared(t *testing.T) {
	for _, verb := range Verbs() {
		if _, ok := AccessOf(verb); !ok {
			t.Errorf("Verbs() lists %q, which AccessOf does not declare", verb)
		}
	}
}
