package contracts

import (
	"context"
	"slices"
	"time"
)

// PullRequestLister is the optional interface of a forge that lists the open pull requests of a repository, which a plugin implements beside [Forge].
type PullRequestLister interface {
	// OpenPullRequests lists one page of the open pull requests of repo, and returns [ErrForgeWrongHost] for a repository on another host and [ErrInvalidPageLimit] for a page limit outside 0 to [MaxPageLimit].
	OpenPullRequests(ctx context.Context, repo ForgeRepoRef, page PageRequest) (Page[PullRequestSummary], error)
}

// PullRequestSummary is one open pull request as a listing reports it: the fields a listing carries, without the merge state and revision of [PullRequest].
type PullRequestSummary struct {
	ref       PullRequestRef
	title     string
	url       string
	head      BranchName
	base      BranchName
	draft     bool
	author    string
	updatedAt time.Time
	labels    []string
	assignees []ForgeActor
	checks    ChecksState
}

// PullRequestFields are the fields a listing gives for one open pull request, as [NewPullRequestSummary] takes them.
type PullRequestFields struct {
	Ref       PullRequestRef
	Title     string
	URL       string
	Head      BranchName
	Base      BranchName
	Draft     bool
	Author    string
	UpdatedAt time.Time
	Labels    []string
	Assignees []ForgeActor
	Checks    ChecksState
}

// NewPullRequestSummary builds the summary of the pull request described by fields, with its title, URL and author login bounded like a repository description, and returns [ErrInvalidRef] for a zero ref or an empty head or base branch. A zero Checks is [ChecksUnknown].
func NewPullRequestSummary(fields PullRequestFields) (PullRequestSummary, error) {
	if fields.Ref.number == 0 || fields.Head.IsZero() || fields.Base.IsZero() {
		return PullRequestSummary{}, ErrInvalidRef
	}
	return PullRequestSummary{
		ref:       fields.Ref,
		title:     truncateDescription(fields.Title),
		url:       truncateDescription(fields.URL),
		head:      fields.Head,
		base:      fields.Base,
		draft:     fields.Draft,
		author:    truncateDescription(fields.Author),
		updatedAt: fields.UpdatedAt,
		labels:    slices.Clone(fields.Labels),
		assignees: slices.Clone(fields.Assignees),
		checks:    fields.Checks,
	}, nil
}

// Ref is the pull request the summary describes.
func (s PullRequestSummary) Ref() PullRequestRef { return s.ref }

// Title is the title of the pull request, bounded to the size of a repository description.
func (s PullRequestSummary) Title() string { return s.title }

// URL is the web address of the pull request, bounded to the size of a repository description.
func (s PullRequestSummary) URL() string { return s.url }

// Head is the branch that carries the change.
func (s PullRequestSummary) Head() BranchName { return s.head }

// Base is the branch the change merges into.
func (s PullRequestSummary) Base() BranchName { return s.base }

// Draft reports whether the pull request is a draft.
func (s PullRequestSummary) Draft() bool { return s.draft }

// Author is the login of the account that opened the pull request, bounded to the size of a repository description.
func (s PullRequestSummary) Author() string { return s.author }

// UpdatedAt is the last time the pull request changed, zero when the forge gave no date.
func (s PullRequestSummary) UpdatedAt() time.Time { return s.updatedAt }

// Labels are the labels on the pull request.
func (s PullRequestSummary) Labels() []string { return slices.Clone(s.labels) }

// Assignees are the accounts assigned to the pull request.
func (s PullRequestSummary) Assignees() []ForgeActor { return slices.Clone(s.assignees) }

// Checks is the state of the checks on the head commit of the pull request, [ChecksUnknown] when the forge says nothing.
func (s PullRequestSummary) Checks() ChecksState { return s.checks }
