package contracts

import (
	"context"
	"strings"
	"time"
)

// PullRequestCommitLister is the optional interface of a forge that lists the commits of a pull request, which a plugin implements beside [Forge].
type PullRequestCommitLister interface {
	// PullRequestCommits lists one page of every commit of ref, oldest first, so that following the cursor to its end lists each commit of the pull request once, and returns [ErrForgeWrongHost] for a pull request on another host and [ErrInvalidPageLimit] for a page limit outside 0 to [MaxPageLimit].
	PullRequestCommits(ctx context.Context, ref PullRequestRef, page PageRequest) (Page[PullRequestCommit], error)
}

// PullRequestCommit is one commit of a pull request as a listing reports it.
type PullRequestCommit struct {
	sha    CommitSHA
	title  string
	author string
	date   time.Time
}

// NewPullRequestCommit returns the commit sha with its title cut to the first line of text and bounded like a repository description, its author name bounded the same way, and its authoring instant, refusing a zero sha with [ErrInvalidCommitSHA]; a zero date is kept as unknown.
func NewPullRequestCommit(sha CommitSHA, title, author string, date time.Time) (PullRequestCommit, error) {
	if sha == (CommitSHA{}) {
		return PullRequestCommit{}, ErrInvalidCommitSHA
	}
	return PullRequestCommit{sha: sha, title: truncateDescription(firstLine(title)), author: truncateDescription(author), date: date}, nil
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return strings.TrimSuffix(line, "\r")
}

// SHA is the identifier of the commit.
func (c PullRequestCommit) SHA() CommitSHA { return c.sha }

// Title is the first line of the commit message the constructor was given, bounded to the size of a repository description.
func (c PullRequestCommit) Title() string { return c.title }

// Author is the name the commit was authored under, bounded to the size of a repository description, and not necessarily a forge login.
func (c PullRequestCommit) Author() string { return c.author }

// Date is the instant the commit was authored, and the zero instant when the forge reports none, which reads as unknown.
func (c PullRequestCommit) Date() time.Time { return c.date }
