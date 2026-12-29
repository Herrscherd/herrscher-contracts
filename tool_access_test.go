package contracts

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestParseToolAccessReadsEveryLevelItMarshals(t *testing.T) {
	for _, level := range ToolAccesses() {
		text, err := level.MarshalText()
		if err != nil {
			t.Fatalf("%v marshal: %v", level, err)
		}
		got, err := ParseToolAccess(string(text))
		if err != nil || got != level {
			t.Fatalf("ParseToolAccess(%q) = %v, %v; want %v", text, got, err, level)
		}
	}
}

func TestParseToolAccessRefusesAnyOtherWord(t *testing.T) {
	for _, word := range []string{"", "read-only", "READ_ONLY", "plan"} {
		if _, err := ParseToolAccess(word); !errors.Is(err, ErrUnknownToolAccess) {
			t.Errorf("ParseToolAccess(%q) error = %v, want ErrUnknownToolAccess", word, err)
		}
	}
}

func TestToolAccessZeroAndUnknownValuesAreNotMarshalled(t *testing.T) {
	for _, level := range []ToolAccess{0, ToolAccess(99)} {
		if _, err := level.MarshalText(); !errors.Is(err, ErrUnknownToolAccess) {
			t.Errorf("%d marshal error = %v, want ErrUnknownToolAccess", int(level), err)
		}
	}
}

func TestSessionInfoOmitsLaunchedAtAndToolAccessWhenUnknown(t *testing.T) {
	raw, err := json.Marshal(SessionInfo{Name: "lead"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"LaunchedAt"`, `"ToolAccess"`} {
		if strings.Contains(string(raw), key) {
			t.Errorf("zero SessionInfo carries %s: %s", key, raw)
		}
	}
}

func TestSessionInfoCarriesLaunchedAtAndToolAccessOnTheWire(t *testing.T) {
	want := SessionInfo{Name: "lead", LaunchedAt: "2026-12-16T14:03:00Z", ToolAccess: ToolAccessReadOnly}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	const wantFields = `"LaunchedAt":"2026-12-16T14:03:00Z","ToolAccess":"read_only"`
	if !strings.Contains(string(raw), wantFields) {
		t.Fatalf("wire %s lacks %s", raw, wantFields)
	}
	var got SessionInfo
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.LaunchedAt != want.LaunchedAt || got.ToolAccess != want.ToolAccess {
		t.Fatalf("decoded %+v, want %+v", got, want)
	}
}

func TestSessionInfoRefusesAnUnknownToolAccessWord(t *testing.T) {
	var got SessionInfo
	err := json.Unmarshal([]byte(`{"Name":"lead","ToolAccess":"plan"}`), &got)
	if !errors.Is(err, ErrUnknownToolAccess) {
		t.Fatalf("unmarshal error = %v, want ErrUnknownToolAccess", err)
	}
}
