package forge

import (
	"context"
	"fmt"
	"slices"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// PullRequestLister is the optional interface of a forge that lists the pull requests of a repository, which a plugin implements beside [Forge].
type PullRequestLister interface {
	// PullRequests lists one page of the pull requests of repo that query selects, the most recently updated first, and returns [ErrWrongHost] for a repository on another host, [ErrInvalidPullRequestQuery] for a state outside the declared ones and [ErrInvalidPageLimit] for a page limit outside 0 to [MaxPageLimit].
	PullRequests(ctx context.Context, repo RepoRef, query PullRequestQuery, page PageRequest) (Page[PullRequestSummary], error)
}

// PullRequestQuery selects the pull requests of a listing by state: the states in States, or the open ones alone when States is empty.
type PullRequestQuery struct {
	States []contracts.PullRequestState
}

// Listed is the states a listing reads: [contracts.PullRequestOpen] when States is empty, and a copy of States otherwise.
func (q PullRequestQuery) Listed() []contracts.PullRequestState {
	if len(q.States) == 0 {
		return []contracts.PullRequestState{contracts.PullRequestOpen}
	}
	return slices.Clone(q.States)
}

// Validate returns an error matching [ErrInvalidPullRequestQuery] when a state of States is not one of the declared states.
func (q PullRequestQuery) Validate() error {
	for index := range q.States {
		if !slices.Contains(contracts.PullRequestStates(), q.States[index]) {
			return fmt.Errorf("state %d: %w", int(q.States[index]), ErrInvalidPullRequestQuery)
		}
	}
	return nil
}

// PullRequestSummary is one pull request as a listing reports it: the fields a listing carries, without the merge state and revision of [PullRequest].
type PullRequestSummary struct {
	ref       PullRequestRef
	title     string
	url       string
	state     contracts.PullRequestState
	head      BranchName
	base      BranchName
	draft     bool
	author    string
	updatedAt time.Time
	labels    []string
	assignees []Actor
	checks    contracts.ChecksState
}

// PullRequestFields are the fields a listing gives for one pull request, as [NewPullRequestSummary] takes them.
type PullRequestFields struct {
	Ref       PullRequestRef
	Title     string
	URL       string
	State     contracts.PullRequestState
	Head      BranchName
	Base      BranchName
	Draft     bool
	Author    string
	UpdatedAt time.Time
	Labels    []string
	Assignees []Actor
	Checks    contracts.ChecksState
}

// NewPullRequestSummary builds the summary of the pull request described by fields, with its title, URL and author login bounded like a repository description. It returns [ErrInvalidRef] for a zero ref or an empty head or base branch, and an error matching [contracts.ErrUnknownPullRequestState] for a state that is not declared. A zero Checks is [contracts.ChecksUnknown].
func NewPullRequestSummary(fields PullRequestFields) (PullRequestSummary, error) {
	if fields.Ref.number == 0 || fields.Head.IsZero() || fields.Base.IsZero() {
		return PullRequestSummary{}, ErrInvalidRef
	}
	if !slices.Contains(contracts.PullRequestStates(), fields.State) {
		return PullRequestSummary{}, fmt.Errorf("pull request %d state %d: %w", fields.Ref.number, int(fields.State), contracts.ErrUnknownPullRequestState)
	}
	return PullRequestSummary{
		ref:       fields.Ref,
		title:     truncateDescription(fields.Title),
		url:       truncateDescription(fields.URL),
		state:     fields.State,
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

// State is where the pull request stands: open, merged or closed.
func (s PullRequestSummary) State() contracts.PullRequestState { return s.state }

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
func (s PullRequestSummary) Assignees() []Actor { return slices.Clone(s.assignees) }

// Checks is the state of the checks on the head commit of the pull request, [contracts.ChecksUnknown] when the forge says nothing or the listing did not read them.
func (s PullRequestSummary) Checks() contracts.ChecksState { return s.checks }
