package contracts

import "context"

// PullRequestLister is the optional interface of a forge that lists the open pull requests of a repository, which a plugin implements beside [Forge].
type PullRequestLister interface {
	// OpenPullRequests lists one page of the open pull requests of repo, and returns [ErrForgeWrongHost] for a repository on another host and [ErrInvalidPageLimit] for a page limit outside 0 to [MaxPageLimit].
	OpenPullRequests(ctx context.Context, repo ForgeRepoRef, page PageRequest) (Page[PullRequestSummary], error)
}

// PullRequestSummary is one open pull request as a listing reports it: the fields a listing carries, without the checks, merge state and revision of [PullRequest].
type PullRequestSummary struct {
	ref    PullRequestRef
	title  string
	url    string
	head   BranchName
	base   BranchName
	draft  bool
	author string
}

// NewPullRequestSummary builds the summary of the pull request ref, with its title, URL and author login bounded like a repository description, and returns [ErrInvalidRef] for a zero ref or an empty head or base branch.
func NewPullRequestSummary(ref PullRequestRef, title, url string, head, base BranchName, draft bool, author string) (PullRequestSummary, error) {
	if ref.number == 0 || head.IsZero() || base.IsZero() {
		return PullRequestSummary{}, ErrInvalidRef
	}
	return PullRequestSummary{
		ref:    ref,
		title:  truncateDescription(title),
		url:    truncateDescription(url),
		head:   head,
		base:   base,
		draft:  draft,
		author: truncateDescription(author),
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
