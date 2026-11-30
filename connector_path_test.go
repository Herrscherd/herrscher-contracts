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
		{raw: "Neublox/café 日本.md", clean: "Neublox/café 日本.md"},
		{raw: "/etc/passwd", refuse: true},
		{raw: "../secret", refuse: true},
		{raw: "Neublox/../../x", refuse: true},
		{raw: "Neublox/./x", refuse: true},
		{raw: "Neublox//x", refuse: true},
		{raw: `Neublox\x`, refuse: true},
		{raw: "Neublox/x\x00", refuse: true},
		{raw: "Neublox/x\nrm", refuse: true},
		{raw: "\xff", refuse: true},
		{raw: "Neublox/‮gnp.exe", refuse: true},
		{raw: "Neu​blox/a.md", refuse: true},
		{raw: "Neublox/a b", refuse: true},
		{raw: "Neublox/ㅤ", refuse: true},
		{raw: "Neublox/a️", refuse: true},
		{raw: "Neublox/a͏b", refuse: true},
		{raw: "Neublox/a b", refuse: true},
		{raw: "Neublox/", refuse: true},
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

func mustScopedPath(t *testing.T, raw string) ScopedPath {
	t.Helper()
	path, err := ParseScopedPath(raw)
	if err != nil {
		t.Fatalf("ParseScopedPath(%q): %v", raw, err)
	}
	return path
}
