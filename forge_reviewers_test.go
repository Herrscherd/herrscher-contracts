package contracts

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type reviewerlessForge struct {
	Forge
}

type reviewingForge struct {
	reviewerlessForge
}

func (reviewingForge) PullRequestReviewers(context.Context, PullRequestRef) ([]PullRequestReviewer, error) {
	return nil, nil
}

func TestPullRequestReviewerListerIsFoundOnlyWhenImplemented(t *testing.T) {
	var plain any = reviewerlessForge{}
	if _, ok := plain.(PullRequestReviewerLister); ok {
		t.Fatal("a forge without PullRequestReviewers satisfies PullRequestReviewerLister")
	}
	var listing any = reviewingForge{}
	if _, ok := listing.(PullRequestReviewerLister); !ok {
		t.Fatal("a forge with PullRequestReviewers does not satisfy PullRequestReviewerLister")
	}
}

func TestReviewerStateStringsNameEachValue(t *testing.T) {
	tests := map[ReviewerState]string{
		ReviewerApproved:         "approved",
		ReviewerChangesRequested: "changes_requested",
		ReviewerCommented:        "commented",
		ReviewerPending:          "pending",
	}
	for state, want := range tests {
		if got := state.String(); got != want {
			t.Errorf("%d: String() = %q, want %q", int(state), got, want)
		}
	}
	if got := ReviewerState(9).String(); got != "ReviewerState(9)" {
		t.Errorf("unknown state String() = %q, want ReviewerState(9)", got)
	}
}

func TestReviewerStatesListsEveryState(t *testing.T) {
	listed := make(map[ReviewerState]bool)
	for _, state := range ReviewerStates() {
		listed[state] = true
	}
	for _, state := range []ReviewerState{ReviewerApproved, ReviewerChangesRequested, ReviewerCommented, ReviewerPending} {
		if !listed[state] {
			t.Errorf("ReviewerStates() omits %s", state)
		}
	}
}

func TestParseReviewerStateReadsEveryStateBack(t *testing.T) {
	for _, want := range ReviewerStates() {
		got, err := ParseReviewerState(want.String())
		if err != nil || got != want {
			t.Fatalf("ParseReviewerState(%q) = %v, %v, want %v", want.String(), got, err, want)
		}
	}
}

func TestParseReviewerStateRefusesUnknownText(t *testing.T) {
	for _, text := range []string{"", "Approved", "approve", "ReviewerState(0)"} {
		got, err := ParseReviewerState(text)
		if !errors.Is(err, ErrUnknownReviewerState) {
			t.Errorf("ParseReviewerState(%q) error = %v, want ErrUnknownReviewerState", text, err)
		}
		if got != 0 {
			t.Errorf("ParseReviewerState(%q) = %v, want the zero value on error", text, got)
		}
	}
}

func TestReviewerStateMarshalRefusesAnUnknownValue(t *testing.T) {
	if _, err := ReviewerState(0).MarshalText(); !errors.Is(err, ErrUnknownReviewerState) {
		t.Fatalf("MarshalText of the zero state error = %v, want ErrUnknownReviewerState", err)
	}
	if _, err := ReviewerState(9).MarshalText(); !errors.Is(err, ErrUnknownReviewerState) {
		t.Fatalf("MarshalText of state 9 error = %v, want ErrUnknownReviewerState", err)
	}
}

func TestNewPullRequestReviewerKeepsItsAccountAndState(t *testing.T) {
	reviewer, err := NewPullRequestReviewer("dependabot[bot]", ReviewerChangesRequested)
	if err != nil {
		t.Fatal(err)
	}
	if reviewer.Account() != "dependabot[bot]" || reviewer.State() != ReviewerChangesRequested {
		t.Fatalf("reviewer = %+v, want the account and state it was built with", reviewer)
	}
}

func TestNewPullRequestReviewerBoundsItsAccount(t *testing.T) {
	long := strings.Repeat("é", maxDescriptionBytes)
	reviewer, err := NewPullRequestReviewer(long, ReviewerPending)
	if err != nil {
		t.Fatal(err)
	}
	if len(reviewer.Account()) > maxDescriptionBytes {
		t.Fatalf("account not bounded: %d bytes", len(reviewer.Account()))
	}
}

func TestNewPullRequestReviewerRefusesAnEmptyAccountOrUnknownState(t *testing.T) {
	for _, account := range []string{"", "  \t"} {
		if _, err := NewPullRequestReviewer(account, ReviewerPending); !errors.Is(err, ErrEmptyReviewerAccount) {
			t.Errorf("account %q error = %v, want ErrEmptyReviewerAccount", account, err)
		}
	}
	if _, err := NewPullRequestReviewer("octo", ReviewerState(0)); !errors.Is(err, ErrUnknownReviewerState) {
		t.Errorf("zero state error = %v, want ErrUnknownReviewerState", err)
	}
}

func TestDeriveReviewerStateRequestedIsPendingWhateverTheHistory(t *testing.T) {
	tests := map[string]struct {
		reviews []ReviewRecord
	}{
		"no review":                    {nil},
		"approved before":              {[]ReviewRecord{{Verdict: ReviewVerdictApprove}}},
		"changes and a comment before": {[]ReviewRecord{{Verdict: ReviewVerdictRequestChanges}, {Verdict: ReviewVerdictComment}}},
		"only a comment before":        {[]ReviewRecord{{Verdict: ReviewVerdictComment}}},
		"approved then a comment":      {[]ReviewRecord{{Verdict: ReviewVerdictApprove}, {Verdict: ReviewVerdictComment}}},
	}
	for name, tt := range tests {
		state, listed := DeriveReviewerState(tt.reviews, true)
		if state != ReviewerPending || !listed {
			t.Errorf("%s: DeriveReviewerState = %v, %v, want pending, true", name, state, listed)
		}
	}
}

func TestDeriveReviewerStateGivesTheVerdictOfItsLatestDecisiveReview(t *testing.T) {
	tests := map[string]struct {
		reviews []ReviewRecord
		want    ReviewerState
	}{
		"approval":               {[]ReviewRecord{{Verdict: ReviewVerdictApprove}}, ReviewerApproved},
		"changes requested":      {[]ReviewRecord{{Verdict: ReviewVerdictRequestChanges}}, ReviewerChangesRequested},
		"changes then approval":  {[]ReviewRecord{{Verdict: ReviewVerdictRequestChanges}, {Verdict: ReviewVerdictApprove}}, ReviewerApproved},
		"approval then changes":  {[]ReviewRecord{{Verdict: ReviewVerdictApprove}, {Verdict: ReviewVerdictRequestChanges}}, ReviewerChangesRequested},
		"comment after approval": {[]ReviewRecord{{Verdict: ReviewVerdictApprove}, {Verdict: ReviewVerdictComment}}, ReviewerApproved},
		"comment after changes":  {[]ReviewRecord{{Verdict: ReviewVerdictRequestChanges}, {Verdict: ReviewVerdictComment}}, ReviewerChangesRequested},
		"comment only":           {[]ReviewRecord{{Verdict: ReviewVerdictComment}}, ReviewerCommented},
		"several comments":       {[]ReviewRecord{{Verdict: ReviewVerdictComment}, {Verdict: ReviewVerdictComment}}, ReviewerCommented},
	}
	for name, tt := range tests {
		state, listed := DeriveReviewerState(tt.reviews, false)
		if state != tt.want || !listed {
			t.Errorf("%s: DeriveReviewerState = %v, %v, want %v, true", name, state, listed, tt.want)
		}
	}
}

func TestDeriveReviewerStateSkipsDismissedReviews(t *testing.T) {
	tests := map[string]struct {
		reviews []ReviewRecord
		want    ReviewerState
		listed  bool
	}{
		"dismissed changes fall back to the earlier approval":  {[]ReviewRecord{{Verdict: ReviewVerdictApprove}, {Verdict: ReviewVerdictRequestChanges, Dismissed: true}}, ReviewerApproved, true},
		"dismissed approval falls back to the earlier changes": {[]ReviewRecord{{Verdict: ReviewVerdictRequestChanges}, {Verdict: ReviewVerdictApprove, Dismissed: true}}, ReviewerChangesRequested, true},
		"dismissed approval alone is not listed":               {[]ReviewRecord{{Verdict: ReviewVerdictApprove, Dismissed: true}}, 0, false},
		"dismissed comment alone is not listed":                {[]ReviewRecord{{Verdict: ReviewVerdictComment, Dismissed: true}}, 0, false},
		"dismissed approval keeps an undismissed comment":      {[]ReviewRecord{{Verdict: ReviewVerdictApprove, Dismissed: true}, {Verdict: ReviewVerdictComment}}, ReviewerCommented, true},
	}
	for name, tt := range tests {
		state, listed := DeriveReviewerState(tt.reviews, false)
		if state != tt.want || listed != tt.listed {
			t.Errorf("%s: DeriveReviewerState = %v, %v, want %v, %v", name, state, listed, tt.want, tt.listed)
		}
	}
}

func TestDeriveReviewerStateIsNotListedWithoutReviewOrRequest(t *testing.T) {
	if state, listed := DeriveReviewerState(nil, false); listed || state != 0 {
		t.Fatalf("DeriveReviewerState(nil, false) = %v, %v, want the zero state and false", state, listed)
	}
}
