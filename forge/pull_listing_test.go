package forge

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type unlistedForge struct {
	Forge
}

type listingForge struct {
	unlistedForge
}

func (listingForge) PullRequests(context.Context, RepoRef, PullRequestQuery, PageRequest) (Page[PullRequestSummary], error) {
	return Page[PullRequestSummary]{}, nil
}

func TestPullRequestListerIsFoundOnlyWhenImplemented(t *testing.T) {
	var plain any = unlistedForge{}
	if _, ok := plain.(PullRequestLister); ok {
		t.Fatal("a forge without PullRequests satisfies PullRequestLister")
	}
	var listing any = listingForge{}
	if _, ok := listing.(PullRequestLister); !ok {
		t.Fatal("a forge with PullRequests does not satisfy PullRequestLister")
	}
}

func TestNewPullRequestSummaryBoundsItsTextAndKeepsItsBranches(t *testing.T) {
	repo, err := ParseRepoRef("github.com/octo/hello")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := NewPullRequestRef(repo, 7)
	if err != nil {
		t.Fatal(err)
	}
	head, err := ParseBranchName("feat/x")
	if err != nil {
		t.Fatal(err)
	}
	base, err := ParseBranchName("main")
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("é", maxDescriptionBytes)
	summary, err := NewPullRequestSummary(PullRequestFields{Ref: ref, Title: long, URL: long, State: contracts.PullRequestOpen, Head: head, Base: base, Draft: true, Author: long})
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.Title()) > maxDescriptionBytes || len(summary.URL()) > maxDescriptionBytes || len(summary.Author()) > maxDescriptionBytes {
		t.Fatalf("text not bounded: title %d, url %d, author %d bytes", len(summary.Title()), len(summary.URL()), len(summary.Author()))
	}
	if summary.Ref() != ref || summary.Head() != head || summary.Base() != base || !summary.Draft() {
		t.Fatalf("summary = %+v, want the ref, branches and draft it was built with", summary)
	}
}

func TestNewPullRequestSummaryRefusesAZeroRefOrBranch(t *testing.T) {
	repo, err := ParseRepoRef("github.com/octo/hello")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := NewPullRequestRef(repo, 7)
	if err != nil {
		t.Fatal(err)
	}
	branch, err := ParseBranchName("main")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		ref        PullRequestRef
		head, base BranchName
	}{
		"zero ref":  {PullRequestRef{}, branch, branch},
		"zero head": {ref, BranchName{}, branch},
		"zero base": {ref, branch, BranchName{}},
	}
	for name, c := range cases {
		if _, err := NewPullRequestSummary(PullRequestFields{Ref: c.ref, Title: "t", URL: "u", State: contracts.PullRequestOpen, Head: c.head, Base: c.base, Author: "a"}); !errors.Is(err, ErrInvalidRef) {
			t.Errorf("%s: error = %v, want ErrInvalidRef", name, err)
		}
	}
}

func TestPullRequestSummaryCarriesItsListingDetailsAndCopiesThem(t *testing.T) {
	repo, err := ParseRepoRef("github.com/octo/hello")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := NewPullRequestRef(repo, 7)
	if err != nil {
		t.Fatal(err)
	}
	branch, err := ParseBranchName("main")
	if err != nil {
		t.Fatal(err)
	}
	updated := time.Date(2026, 12, 20, 8, 30, 0, 0, time.UTC)
	labels := []string{"bug"}
	assignees := []Actor{{Login: "alice"}}
	summary, err := NewPullRequestSummary(PullRequestFields{Ref: ref, State: contracts.PullRequestOpen, Head: branch, Base: branch, UpdatedAt: updated, Labels: labels, Assignees: assignees, Checks: contracts.ChecksFailed})
	if err != nil {
		t.Fatal(err)
	}
	labels[0], assignees[0].Login = "changed", "mallory"
	if !summary.UpdatedAt().Equal(updated) || summary.Checks() != contracts.ChecksFailed {
		t.Fatalf("summary = updatedAt %v, checks %v, want the date and checks it was built with", summary.UpdatedAt(), summary.Checks())
	}
	if got := summary.Labels(); len(got) != 1 || got[0] != "bug" {
		t.Fatalf("labels = %v, want a copy of the labels it was built with", got)
	}
	if got := summary.Assignees(); len(got) != 1 || got[0].Login != "alice" {
		t.Fatalf("assignees = %v, want a copy of the assignees it was built with", got)
	}
}

func TestPullRequestSummaryWithoutChecksReportsUnknown(t *testing.T) {
	repo, err := ParseRepoRef("github.com/octo/hello")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := NewPullRequestRef(repo, 7)
	if err != nil {
		t.Fatal(err)
	}
	branch, err := ParseBranchName("main")
	if err != nil {
		t.Fatal(err)
	}
	summary, err := NewPullRequestSummary(PullRequestFields{Ref: ref, State: contracts.PullRequestOpen, Head: branch, Base: branch})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Checks() != contracts.ChecksUnknown || !summary.UpdatedAt().IsZero() {
		t.Fatalf("summary = checks %v, updatedAt %v, want unknown checks and no date", summary.Checks(), summary.UpdatedAt())
	}
}

func TestNewPullRequestSummaryCarriesEveryDeclaredState(t *testing.T) {
	ref, branch := summaryRefAndBranch(t)
	for _, state := range contracts.PullRequestStates() {
		summary, err := NewPullRequestSummary(PullRequestFields{Ref: ref, State: state, Head: branch, Base: branch})
		if err != nil {
			t.Fatalf("state %v: %v", state, err)
		}
		if summary.State() != state {
			t.Errorf("State() = %v, want %v", summary.State(), state)
		}
	}
}

func TestNewPullRequestSummaryRefusesAnUndeclaredState(t *testing.T) {
	ref, branch := summaryRefAndBranch(t)
	for _, state := range []contracts.PullRequestState{0, contracts.PullRequestState(9)} {
		if _, err := NewPullRequestSummary(PullRequestFields{Ref: ref, State: state, Head: branch, Base: branch}); !errors.Is(err, contracts.ErrUnknownPullRequestState) {
			t.Errorf("state %d: error = %v, want ErrUnknownPullRequestState", int(state), err)
		}
	}
}

func TestZeroPullRequestQueryListsOpenPullRequests(t *testing.T) {
	var query PullRequestQuery
	if err := query.Validate(); err != nil {
		t.Fatalf("zero PullRequestQuery.Validate() = %v, want nil", err)
	}
	if listed := query.Listed(); !slices.Equal(listed, []contracts.PullRequestState{contracts.PullRequestOpen}) {
		t.Fatalf("zero PullRequestQuery.Listed() = %v, want [open]", listed)
	}
}

func TestPullRequestQueryListsItsStatesAsACopy(t *testing.T) {
	query := PullRequestQuery{States: []contracts.PullRequestState{contracts.PullRequestMerged, contracts.PullRequestClosed}}
	listed := query.Listed()
	listed[0] = contracts.PullRequestOpen
	if !slices.Equal(query.States, []contracts.PullRequestState{contracts.PullRequestMerged, contracts.PullRequestClosed}) {
		t.Fatalf("States = %v after the listed copy changed, want them unchanged", query.States)
	}
	if !slices.Equal(query.Listed(), []contracts.PullRequestState{contracts.PullRequestMerged, contracts.PullRequestClosed}) {
		t.Fatalf("Listed() = %v, want the states the query names", query.Listed())
	}
}

func TestPullRequestQueryAcceptsEveryDeclaredState(t *testing.T) {
	for _, state := range contracts.PullRequestStates() {
		if err := (PullRequestQuery{States: []contracts.PullRequestState{state}}).Validate(); err != nil {
			t.Errorf("state %v: Validate() = %v, want nil", state, err)
		}
	}
}

func TestPullRequestQueryRefusesAnUndeclaredState(t *testing.T) {
	for _, state := range []contracts.PullRequestState{0, contracts.PullRequestState(9)} {
		query := PullRequestQuery{States: []contracts.PullRequestState{contracts.PullRequestOpen, state}}
		if err := query.Validate(); !errors.Is(err, ErrInvalidPullRequestQuery) {
			t.Errorf("state %d: Validate() = %v, want ErrInvalidPullRequestQuery", int(state), err)
		}
	}
}

func summaryRefAndBranch(t *testing.T) (PullRequestRef, BranchName) {
	t.Helper()
	repo, err := ParseRepoRef("github.com/octo/hello")
	if err != nil {
		t.Fatal(err)
	}
	ref, err := NewPullRequestRef(repo, 7)
	if err != nil {
		t.Fatal(err)
	}
	branch, err := ParseBranchName("main")
	if err != nil {
		t.Fatal(err)
	}
	return ref, branch
}
