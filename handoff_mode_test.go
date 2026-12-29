package contracts

import (
	"errors"
	"testing"
)

func TestParseHandoffModeAcceptsEveryListedMode(t *testing.T) {
	for _, mode := range HandoffModes() {
		got, err := ParseHandoffMode(string(mode))
		if err != nil || got != mode {
			t.Fatalf("ParseHandoffMode(%q) = %q, %v; want %q", mode, got, err, mode)
		}
	}
}

func TestParseHandoffModeRefusesAnyOtherWord(t *testing.T) {
	for _, word := range []string{"", "Full", "all", "resume"} {
		got, err := ParseHandoffMode(word)
		if !errors.Is(err, ErrHandoffMode) || got != "" {
			t.Fatalf("ParseHandoffMode(%q) = %q, %v; want ErrHandoffMode and no mode", word, got, err)
		}
	}
}

func TestHandoffModesOffersTheThreeModesInOrder(t *testing.T) {
	want := []HandoffMode{HandoffNone, HandoffFull, HandoffSummary}
	got := HandoffModes()
	if len(got) != len(want) {
		t.Fatalf("HandoffModes() = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("HandoffModes() = %v, want %v", got, want)
		}
	}
}
