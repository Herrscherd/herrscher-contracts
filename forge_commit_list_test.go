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

func TestNewPullRequestCommitKeepsItsFieldsAndBoundsItsAuthor(t *testing.T) {
	sha, err := ParseCommitSHA(strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	long := strings.Repeat("é", maxDescriptionBytes)
	commit, err := NewPullRequestCommit(sha, "Fix", long, when)
	if err != nil {
		t.Fatal(err)
	}
	if commit.SHA() != sha || commit.Title() != "Fix" || !commit.Date().Equal(when) {
		t.Fatalf("commit = %+v, want the sha, title and date it was built with", commit)
	}
	if len(commit.Author()) > maxDescriptionBytes {
		t.Fatalf("author not bounded: %d bytes", len(commit.Author()))
	}
}

func TestNewPullRequestCommitCutsTheTitleToItsFirstLine(t *testing.T) {
	sha, err := ParseCommitSHA(strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"Fix\n\ncorps long": "Fix",
		"Fix\r\ncorps":      "Fix",
		"Fix":               "Fix",
		"":                  "",
	}
	for message, want := range cases {
		commit, commitErr := NewPullRequestCommit(sha, message, "a", time.Time{})
		if commitErr != nil {
			t.Fatal(commitErr)
		}
		if commit.Title() != want {
			t.Errorf("title of %q = %q, want %q", message, commit.Title(), want)
		}
	}
	long := strings.Repeat("é", maxDescriptionBytes) + "\nsuite"
	commit, err := NewPullRequestCommit(sha, long, "a", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(commit.Title(), "\n") || len(commit.Title()) > maxDescriptionBytes {
		t.Fatalf("long title = %d bytes with a line break, want one bounded line", len(commit.Title()))
	}
}

func TestNewPullRequestCommitKeepsZeroDateAsUnknown(t *testing.T) {
	sha, err := ParseCommitSHA(strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	commit, err := NewPullRequestCommit(sha, "Fix", "a", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if !commit.Date().IsZero() {
		t.Fatalf("zero date read back as %v, want the zero instant kept as unknown", commit.Date())
	}
}

func TestNewPullRequestCommitRefusesAZeroSHA(t *testing.T) {
	if _, err := NewPullRequestCommit(CommitSHA{}, "t", "a", time.Time{}); !errors.Is(err, ErrInvalidCommitSHA) {
		t.Fatalf("zero sha error = %v, want ErrInvalidCommitSHA", err)
	}
}
