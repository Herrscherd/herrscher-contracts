package contracts

import (
	"context"
	"time"
)

// PullRequestCommitLister is the optional interface of a forge that lists the commits of a pull request, which a plugin implements beside [Forge].
type PullRequestCommitLister interface {
	// PullRequestCommits lists one page of the commits of ref in the order the branch holds them, and returns [ErrForgeWrongHost] for a pull request on another host and [ErrInvalidPageLimit] for a page limit outside 0 to [MaxPageLimit].
	PullRequestCommits(ctx context.Context, ref PullRequestRef, page PageRequest) (Page[PullRequestCommit], error)
}

// PullRequestCommit is one commit of a pull request as a listing reports it.
type PullRequestCommit struct {
	sha    CommitSHA
	title  string
	author string
	date   time.Time
}

// NewPullRequestCommit returns the commit sha with its title and author name bounded like a repository description, refusing a zero sha with [ErrInvalidCommitSHA].
func NewPullRequestCommit(sha CommitSHA, title, author string, date time.Time) (PullRequestCommit, error) {
	if sha == (CommitSHA{}) {
		return PullRequestCommit{}, ErrInvalidCommitSHA
	}
	return PullRequestCommit{sha: sha, title: truncateDescription(title), author: truncateDescription(author), date: date}, nil
}

// SHA is the identifier of the commit.
func (c PullRequestCommit) SHA() CommitSHA { return c.sha }

// Title is the first line of the commit message, bounded to the size of a repository description.
func (c PullRequestCommit) Title() string { return c.title }

// Author is the name the commit was authored under, bounded to the size of a repository description; it need not be a forge login.
func (c PullRequestCommit) Author() string { return c.author }

// Date is the instant the commit was authored, and the zero instant when the forge reports none.
func (c PullRequestCommit) Date() time.Time { return c.date }
