package contracts

import "context"

// PullRequestLister is the optional interface of a forge that lists the open pull requests of a repository, which a plugin implements beside [Forge].
type PullRequestLister interface {
	OpenPullRequests(ctx context.Context, repo ForgeRepoRef, page PageRequest) (Page[PullRequestSummary], error)
}

// PullRequestSummary is one open pull request as a listing reports it: the fields a listing carries, without the checks, merge state and revision of [PullRequest].
type PullRequestSummary struct {
	Ref    PullRequestRef
	Title  string
	URL    string
	Head   string
	Base   string
	Draft  bool
	Author ForgeActor
}
