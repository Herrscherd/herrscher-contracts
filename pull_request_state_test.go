package contracts

import (
	"errors"
	"testing"
)

func TestParsePullRequestStateReadsEveryStateBack(t *testing.T) {
	for _, want := range PullRequestStates() {
		got, err := ParsePullRequestState(want.String())
		if err != nil || got != want {
			t.Fatalf("ParsePullRequestState(%q) = %v, %v, want %v", want.String(), got, err, want)
		}
	}
}

func TestParsePullRequestStateRefusesUnknownText(t *testing.T) {
	for _, text := range []string{"", "Open", "draft", "PullRequestState(0)"} {
		got, err := ParsePullRequestState(text)
		if !errors.Is(err, ErrUnknownPullRequestState) {
			t.Errorf("ParsePullRequestState(%q) error = %v, want ErrUnknownPullRequestState", text, err)
		}
		if got != 0 {
			t.Errorf("ParsePullRequestState(%q) = %v, want the zero value on error", text, got)
		}
	}
}

func TestPullRequestStateRefusesToMarshalAnUnknownValue(t *testing.T) {
	for _, state := range []PullRequestState{0, 9} {
		if _, err := state.MarshalText(); !errors.Is(err, ErrUnknownPullRequestState) {
			t.Errorf("MarshalText(%d) error = %v, want ErrUnknownPullRequestState", int(state), err)
		}
	}
}

func TestParseChecksStateReadsEveryStateBack(t *testing.T) {
	for _, want := range checksStates() {
		got, err := ParseChecksState(want.String())
		if err != nil || got != want {
			t.Fatalf("ParseChecksState(%q) = %v, %v, want %v", want.String(), got, err, want)
		}
	}
}

func TestParseChecksStateReadsEveryDeclaredStateBack(t *testing.T) {
	tests := []struct {
		text string
		want ChecksState
	}{
		{"unknown", ChecksUnknown},
		{"none", ChecksNone},
		{"pending", ChecksPending},
		{"passed", ChecksPassed},
		{"failed", ChecksFailed},
		{"action_required", ChecksActionRequired},
	}
	if got, want := len(checksStates()), len(tests); got != want {
		t.Fatalf("checksStates() lists %d states but this table names %d: add the new state to this table", got, want)
	}
	for _, tt := range tests {
		got, err := ParseChecksState(tt.text)
		if err != nil || got != tt.want {
			t.Errorf("ParseChecksState(%q) = %v, %v, want %v", tt.text, got, err, tt.want)
		}
	}
}

func TestParsePullRequestStateReadsEveryDeclaredStateBack(t *testing.T) {
	tests := []struct {
		text string
		want PullRequestState
	}{
		{"open", PullRequestOpen},
		{"closed", PullRequestClosed},
		{"merged", PullRequestMerged},
	}
	if got, want := len(PullRequestStates()), len(tests); got != want {
		t.Fatalf("PullRequestStates() lists %d states but this table names %d: add the new state to this table", got, want)
	}
	for _, tt := range tests {
		got, err := ParsePullRequestState(tt.text)
		if err != nil || got != tt.want {
			t.Errorf("ParsePullRequestState(%q) = %v, %v, want %v", tt.text, got, err, tt.want)
		}
	}
}

func TestParseChecksStateRefusesUnknownText(t *testing.T) {
	for _, text := range []string{"", "Passed", "success", "action-required", "ChecksState(0)"} {
		got, err := ParseChecksState(text)
		if !errors.Is(err, ErrUnknownChecksState) {
			t.Errorf("ParseChecksState(%q) error = %v, want ErrUnknownChecksState", text, err)
		}
		if got != 0 {
			t.Errorf("ParseChecksState(%q) = %v, want the zero value on error", text, got)
		}
	}
}

func TestZeroChecksStateIsUnknown(t *testing.T) {
	var state ChecksState
	if state != ChecksUnknown || state.String() != "unknown" {
		t.Fatalf("zero ChecksState = %v, want ChecksUnknown", state)
	}
}
