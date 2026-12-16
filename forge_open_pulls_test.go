package contracts

import (
	"context"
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
	summary := NewPullRequestSummary(ref, long, long, head, base, true, long)
	if len(summary.Title()) > maxDescriptionBytes || len(summary.URL()) > maxDescriptionBytes || len(summary.Author()) > maxDescriptionBytes {
		t.Fatalf("text not bounded: title %d, url %d, author %d bytes", len(summary.Title()), len(summary.URL()), len(summary.Author()))
	}
	if summary.Ref() != ref || summary.Head() != head || summary.Base() != base || !summary.Draft() {
		t.Fatalf("summary = %+v, want the ref, branches and draft it was built with", summary)
	}
}
