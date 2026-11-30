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
		{raw: "Neublox", clean: "Neublox"},
		{raw: "Neublox/notes.md", clean: "Neublox/notes.md"},
		{raw: "Neublox/", clean: "Neublox"},
		{raw: "Mes documents/plan v2.md", clean: "Mes documents/plan v2.md"},
		{raw: "Neublox/caf\u00e9 \u65e5\u672c.md", clean: "Neublox/caf\u00e9 \u65e5\u672c.md"},
		{raw: "/etc/passwd", refuse: true},
		{raw: "../secret", refuse: true},
		{raw: "Neublox/../../x", refuse: true},
		{raw: "Neublox/./x", refuse: true},
		{raw: "Neublox//x", refuse: true},
		{raw: `Neublox\x`, refuse: true},
		{raw: "Neublox/x\x00", refuse: true},
		{raw: "Neublox/x\nrm", refuse: true},
		{raw: "\xff", refuse: true},
		{raw: "Neublox/\u202egnp.exe", refuse: true},
		{raw: "Neu\u200bblox/a.md", refuse: true},
		{raw: "Neublox/a\u00a0b", refuse: true},
		{raw: "Neublox/\u3164", refuse: true},
		{raw: "Neublox/a\ufe0f", refuse: true},
		{raw: "Neublox/a\u034fb", refuse: true},
		{raw: "Neublox/a\u2028b", refuse: true},
		{raw: "Neublox/\ue000", refuse: true},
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
		"gdrive":                            true,
		"r2-prod_1":                         true,
		"0backup":                           true,
		"":                                  false,
		"-gdrive":                           false,
		"GDrive":                            false,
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
	scope := mustScopedPath(t, "Neublox")
	cases := map[string]bool{"Neublox": true, "Neublox/a.md": true, "NeubloxOther/a.md": false, "": false}
	for raw, within := range cases {
		if got := mustScopedPath(t, raw).Within(scope); got != within {
			t.Errorf("%q within Neublox = %v, want %v", raw, got, within)
		}
	}
	if !mustScopedPath(t, "any/where").Within(ScopedPath{}) {
		t.Fatal("every path is within the root")
	}
}

func TestParseScopedPathKeepsEquivalentAndLookAlikeSpellingsApart(t *testing.T) {
	decomposed := "Neublox/cafe\u0301.md"
	if got := mustScopedPath(t, decomposed).String(); got != decomposed {
		t.Fatalf("NFD path reads %q, want its bytes as given", got)
	}
	if mustScopedPath(t, decomposed) == mustScopedPath(t, "Neublox/caf\u00e9.md") {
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
