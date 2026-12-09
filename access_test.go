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

func TestEveryDeclaredVerbIsPinnedToItsResourceAndLevel(t *testing.T) {
	pinned := map[string]Access{
		"calendar calendars": {ResourceConnection, LevelRead},
		"calendar create":    {ResourceConnection, LevelWrite},
		"calendar events":    {ResourceConnection, LevelRead},
		"calendar free":      {ResourceConnection, LevelRead},
		"calendar invite":    {ResourceConnection, LevelAdmin},
		"calendar link":      {ResourceConnection, LevelAdmin},
		"calendar remind":    {ResourceConnection, LevelWrite},
		"calendar reminders": {ResourceConnection, LevelRead},
		"calendar unlink":    {ResourceConnection, LevelAdmin},
		"calendar unremind":  {ResourceConnection, LevelAdmin},
		"channel post":       {ResourceConnection, LevelSend},
		"channel read":       {ResourceConnection, LevelRead},
		"drive ls":           {ResourceFolder, LevelRead},
		"drive read":         {ResourceFolder, LevelRead},
		"drive write":        {ResourceFolder, LevelWrite},
		"mail draft":         {ResourceMailbox, LevelWrite},
		"mail labels":        {ResourceMailbox, LevelRead},
		"mail ls":            {ResourceMailbox, LevelRead},
		"mail read":          {ResourceMailbox, LevelRead},
		"mail send":          {ResourceMailbox, LevelSend},
		"message delete":     {ResourceConnection, LevelWrite},
		"message edit":       {ResourceConnection, LevelWrite},
		"message react":      {ResourceConnection, LevelWrite},
		"message reply":      {ResourceConnection, LevelSend},
		"message unreact":    {ResourceConnection, LevelWrite},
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
	if len(verbs) != 25 {
		t.Errorf("Verbs() lists %d verbs, want 25", len(verbs))
	}
}

func TestEveryListedVerbIsDeclared(t *testing.T) {
	for _, verb := range Verbs() {
		if _, ok := AccessOf(verb); !ok {
			t.Errorf("Verbs() lists %q, which AccessOf does not declare", verb)
		}
	}
}
