package contracts

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type commitlessForge struct {
	Forge
}

type listingCommitsForge struct {
	commitlessForge
}

func (listingCommitsForge) PullRequestCommits(context.Context, PullRequestRef, PageRequest) (Page[PullRequestCommit], error) {
	return Page[PullRequestCommit]{}, nil
}

func TestPullRequestCommitListerIsFoundOnlyWhenImplemented(t *testing.T) {
	var plain any = commitlessForge{}
	if _, ok := plain.(PullRequestCommitLister); ok {
		t.Fatal("a forge without PullRequestCommits satisfies PullRequestCommitLister")
	}
	var listing any = listingCommitsForge{}
	if _, ok := listing.(PullRequestCommitLister); !ok {
		t.Fatal("a forge with PullRequestCommits does not satisfy PullRequestCommitLister")
	}
}

func TestNewPullRequestCommitKeepsItsFieldsAndBoundsItsText(t *testing.T) {
	sha, err := ParseCommitSHA(strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	long := strings.Repeat("é", maxDescriptionBytes)
	commit, err := NewPullRequestCommit(sha, long, long, when)
	if err != nil {
		t.Fatal(err)
	}
	if commit.SHA() != sha || !commit.Date().Equal(when) {
		t.Fatalf("commit = %+v, want the sha and date it was built with", commit)
	}
	if len(commit.Title()) > maxDescriptionBytes || len(commit.Author()) > maxDescriptionBytes {
		t.Fatalf("text not bounded: title %d, author %d bytes", len(commit.Title()), len(commit.Author()))
	}
}

func TestNewPullRequestCommitRefusesAZeroSHA(t *testing.T) {
	if _, err := NewPullRequestCommit(CommitSHA{}, "t", "a", time.Time{}); !errors.Is(err, ErrInvalidCommitSHA) {
		t.Fatalf("zero sha error = %v, want ErrInvalidCommitSHA", err)
	}
}
