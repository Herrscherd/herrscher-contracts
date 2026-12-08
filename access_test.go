package contracts

import (
	"slices"
	"testing"
)

func TestEveryDeclaredVerbIsPinnedToItsResourceAndLevel(t *testing.T) {
	pinned := map[string]Access{
		"calendar calendars":  {ResourceConnection, LevelRead},
		"calendar create":     {ResourceConnection, LevelWrite},
		"calendar events":     {ResourceConnection, LevelRead},
		"calendar free":       {ResourceConnection, LevelRead},
		"calendar invite":     {ResourceConnection, LevelAdmin},
		"channel post":        {ResourceConnection, LevelSend},
		"channel read":        {ResourceConnection, LevelRead},
		"drive ls":            {ResourceFolder, LevelRead},
		"drive read":          {ResourceFolder, LevelRead},
		"drive write":         {ResourceFolder, LevelWrite},
		"mail draft":          {ResourceMailbox, LevelWrite},
		"mail labels":         {ResourceMailbox, LevelRead},
		"mail ls":             {ResourceMailbox, LevelRead},
		"mail read":           {ResourceMailbox, LevelRead},
		"mail send":           {ResourceMailbox, LevelSend},
		"message delete":      {ResourceConnection, LevelWrite},
		"message edit":        {ResourceConnection, LevelWrite},
		"message react":       {ResourceConnection, LevelWrite},
		"message reply":       {ResourceConnection, LevelSend},
		"message unreact":     {ResourceConnection, LevelWrite},
		"session create":      {ResourceProject, LevelLaunch},
		"session pr checks":   {ResourceRepository, LevelRead},
		"session pr comments": {ResourceRepository, LevelRead},
		"session pr open":     {ResourceRepository, LevelOpenPR},
		"session pr reply":    {ResourceRepository, LevelPush},
		"session pr status":   {ResourceRepository, LevelRead},
	}
	if len(pinned) != len(Verbs()) {
		t.Fatalf("the pin table holds %d verbs, Verbs() lists %d", len(pinned), len(Verbs()))
	}
	for verb, want := range pinned {
		got, ok := AccessOf(verb)
		if !ok || got != want {
			t.Errorf("AccessOf(%q) = %+v, %v, want %+v", verb, got, ok, want)
		}
	}
}

func TestUndeclaredVerbIsNotInTheTable(t *testing.T) {
	for _, verb := range []string{"drive delete", "mail", "", "session send", "discord channel read", "github push", "session pr merge", "claude use"} {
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
	if len(verbs) != 26 {
		t.Errorf("Verbs() lists %d verbs, want 26", len(verbs))
	}
}

func TestEveryListedVerbIsDeclared(t *testing.T) {
	for _, verb := range Verbs() {
		if _, ok := AccessOf(verb); !ok {
			t.Errorf("Verbs() lists %q, which AccessOf does not declare", verb)
		}
	}
}

func TestGrantAtTheDeclaredLevelRunsTheVerb(t *testing.T) {
	for _, verb := range Verbs() {
		declared, _ := AccessOf(verb)
		if !declared.Covers(declared) {
			t.Errorf("%q: a grant at its declared level %+v does not cover it", verb, declared)
		}
	}
}

func TestGrantOneRungBelowIsRefused(t *testing.T) {
	for _, verb := range Verbs() {
		declared, _ := AccessOf(verb)
		below, ok := rungBelow(declared)
		if !ok {
			continue
		}
		if below.Covers(declared) {
			t.Errorf("%q: a grant at %+v covers it, but the grant sits below %+v", verb, below, declared)
		}
	}
}

func TestGrantOneRungAboveRunsTheVerb(t *testing.T) {
	for _, verb := range Verbs() {
		declared, _ := AccessOf(verb)
		above, ok := rungAbove(declared)
		if !ok {
			continue
		}
		if !above.Covers(declared) {
			t.Errorf("%q: a grant at %+v does not cover it, though it reaches %+v", verb, above, declared)
		}
	}
}

func TestGrantOfAnotherResourceNeverCovers(t *testing.T) {
	for _, verb := range Verbs() {
		declared, _ := AccessOf(verb)
		for _, resource := range resourcesOf() {
			if resource == declared.Resource {
				continue
			}
			for _, level := range ladderOf(resource) {
				if (Access{resource, level}).Covers(declared) {
					t.Errorf("%q on %s: a grant on %s at %s covers it", verb, declared.Resource, resource, level)
				}
			}
		}
	}
}

func TestGrantOfUnknownLevelCoversNothing(t *testing.T) {
	grant := Access{ResourceFolder, Level("supprimer")}
	if drive, _ := AccessOf("drive read"); grant.Covers(drive) {
		t.Errorf("an unknown level covers %q", "drive read")
	}
}

func rungBelow(a Access) (Access, bool) {
	ladder := ladderOf(a.Resource)
	idx := slices.Index(ladder, a.Level)
	if idx <= 0 {
		return Access{}, false
	}
	return Access{a.Resource, ladder[idx-1]}, true
}

func rungAbove(a Access) (Access, bool) {
	ladder := ladderOf(a.Resource)
	idx := slices.Index(ladder, a.Level)
	if idx < 0 || idx >= len(ladder)-1 {
		return Access{}, false
	}
	return Access{a.Resource, ladder[idx+1]}, true
}
