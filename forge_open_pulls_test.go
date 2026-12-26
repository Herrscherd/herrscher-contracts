package contracts

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type unlistedForge struct {
	Forge
}

type listingForge struct {
	unlistedForge
}

func (listingForge) OpenPullRequests(context.Context, ForgeRepoRef, PageRequest) (Page[PullRequestSummary], error) {
	return Page[PullRequestSummary]{}, nil
}

func TestPullRequestListerIsFoundOnlyWhenImplemented(t *testing.T) {
	var plain any = unlistedForge{}
	if _, ok := plain.(PullRequestLister); ok {
		t.Fatal("a forge without OpenPullRequests satisfies PullRequestLister")
	}
	var listing any = listingForge{}
	if _, ok := listing.(PullRequestLister); !ok {
		t.Fatal("a forge with OpenPullRequests does not satisfy PullRequestLister")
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
	summary, err := NewPullRequestSummary(PullRequestFields{Ref: ref, Title: long, URL: long, Head: head, Base: base, Draft: true, Author: long})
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
		if _, err := NewPullRequestSummary(PullRequestFields{Ref: c.ref, Title: "t", URL: "u", Head: c.head, Base: c.base, Author: "a"}); !errors.Is(err, ErrInvalidRef) {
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
	assignees := []ForgeActor{{Login: "alice"}}
	summary, err := NewPullRequestSummary(PullRequestFields{Ref: ref, Head: branch, Base: branch, UpdatedAt: updated, Labels: labels, Assignees: assignees, Checks: ChecksFailed})
	if err != nil {
		t.Fatal(err)
	}
	labels[0], assignees[0].Login = "changed", "mallory"
	if !summary.UpdatedAt().Equal(updated) || summary.Checks() != ChecksFailed {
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
	summary, err := NewPullRequestSummary(PullRequestFields{Ref: ref, Head: branch, Base: branch})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Checks() != ChecksUnknown || !summary.UpdatedAt().IsZero() {
		t.Fatalf("summary = checks %v, updatedAt %v, want unknown checks and no date", summary.Checks(), summary.UpdatedAt())
	}
}
