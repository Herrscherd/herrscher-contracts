package contracts

import (
	"errors"
	"strings"
	"testing"
)

func TestParseScopedPathRefusesWhatCouldLeaveTheScope(t *testing.T) {
	cases := []struct {
		raw    string
		clean  string
		refuse bool
	}{
		{raw: "", clean: ""},
		{raw: "Acme", clean: "Acme"},
		{raw: "Acme/notes.md", clean: "Acme/notes.md"},
		{raw: "Acme/", clean: "Acme"},
		{raw: "Mes documents/plan v2.md", clean: "Mes documents/plan v2.md"},
		{raw: "Acme/caf\u00e9 \u65e5\u672c.md", clean: "Acme/caf\u00e9 \u65e5\u672c.md"},
		{raw: "/etc/passwd", refuse: true},
		{raw: "../secret", refuse: true},
		{raw: "Acme/../../x", refuse: true},
		{raw: "Acme/./x", refuse: true},
		{raw: "Acme//x", refuse: true},
		{raw: `Acme\x`, refuse: true},
		{raw: "Acme/x\x00", refuse: true},
		{raw: "Acme/x\nrm", refuse: true},
		{raw: "\xff", refuse: true},
		{raw: "Acme/\u202egnp.exe", refuse: true},
		{raw: "Neu\u200bblox/a.md", refuse: true},
		{raw: "Acme/a\u00a0b", refuse: true},
		{raw: "Acme/\u3164", refuse: true},
		{raw: "Acme/a\ufe0f", refuse: true},
		{raw: "Acme/a\u034fb", refuse: true},
		{raw: "Acme/a\u2028b", refuse: true},
		{raw: "Acme/\ue000", refuse: true},
		{raw: strings.Repeat("a", maxScopedPathBytes+1), refuse: true},
	}
	for _, tc := range cases {
		path, err := ParseScopedPath(tc.raw)
		if tc.refuse {
			if !errors.Is(err, ErrInvalidScopedPath) || strings.Contains(err.Error(), tc.raw) {
				t.Errorf("ParseScopedPath(%q) err = %v, want ErrInvalidScopedPath without the text", tc.raw, err)
			}
			continue
		}
		if err != nil || path.String() != tc.clean {
			t.Errorf("ParseScopedPath(%q) = %q, %v, want %q", tc.raw, path.String(), err, tc.clean)
		}
	}
}

func TestParseConnectorNameAcceptsOnlyConnectorWords(t *testing.T) {
	cases := map[string]bool{
		"acme":                              true,
		"r2-prod_1":                         true,
		"0backup":                           true,
		"":                                  false,
		"-acme":                             false,
		"Acme":                              false,
		"g:drive":                           false,
		"g drive":                           false,
		"a23456789012345678901234567890123": false,
	}
	for raw, valid := range cases {
		name, err := ParseConnectorName(raw)
		if (err == nil) != valid || (valid && name.String() != raw) {
			t.Errorf("ParseConnectorName(%q) = %q, %v, want valid %v", raw, name, err, valid)
		}
	}
}

func TestScopedPathWithinStopsAtASegmentBoundary(t *testing.T) {
	scope := mustScopedPath(t, "Acme")
	cases := map[string]bool{"Acme": true, "Acme/a.md": true, "AcmeOther/a.md": false, "": false}
	for raw, within := range cases {
		if got := mustScopedPath(t, raw).Within(scope); got != within {
			t.Errorf("%q within Acme = %v, want %v", raw, got, within)
		}
	}
	if !mustScopedPath(t, "any/where").Within(ScopedPath{}) {
		t.Fatal("every path is within the root")
	}
}

func TestParseScopedPathKeepsEquivalentAndLookAlikeSpellingsApart(t *testing.T) {
	decomposed := "Acme/cafe\u0301.md"
	if got := mustScopedPath(t, decomposed).String(); got != decomposed {
		t.Fatalf("NFD path reads %q, want its bytes as given", got)
	}
	if mustScopedPath(t, decomposed) == mustScopedPath(t, "Acme/caf\u00e9.md") {
		t.Fatal("an NFD and an NFC spelling stay two paths")
	}
	if mustScopedPath(t, "Re\u0301sume\u0301/a.md").Within(mustScopedPath(t, "R\u00e9sum\u00e9")) {
		t.Fatal("an NFD path does not sit within the NFC scope that looks the same")
	}
	if mustScopedPath(t, "\u0430/x") == mustScopedPath(t, "a/x") {
		t.Fatal("a Cyrillic a and a Latin a stay two paths")
	}
}

func mustScopedPath(t *testing.T, raw string) ScopedPath {
	t.Helper()
	path, err := ParseScopedPath(raw)
	if err != nil {
		t.Fatalf("ParseScopedPath(%q): %v", raw, err)
	}
	return path
}
