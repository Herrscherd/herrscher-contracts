package contracts

import (
	"context"
	"errors"
	"strings"
	"testing"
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
	summary, err := NewPullRequestSummary(ref, long, long, head, base, true, long)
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
		if _, err := NewPullRequestSummary(c.ref, "t", "u", c.head, c.base, false, "a"); !errors.Is(err, ErrInvalidRef) {
			t.Errorf("%s: error = %v, want ErrInvalidRef", name, err)
		}
	}
}
