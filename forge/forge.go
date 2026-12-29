// Package forge declares the port of a code forge: its repositories, pull requests, reviews, checks and issues, and the declaration of a forge plugin.
package forge

import (
	"context"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Credentials is the port the host implements and hands to a forge plugin.
type Credentials interface {
	Token(ctx context.Context, host contracts.ForgeHost) (Token, error)
	Invalidate(ctx context.Context, host contracts.ForgeHost)
}

// Forge is the port a code forge plugin implements, one instance per forge host: a plugin is built for one [contracts.ForgeHost] and serves only repositories on it.
type Forge interface {
	Manifest() contracts.Manifest
	Connection(ctx context.Context) (Connection, error)
	RepoAccess(ctx context.Context, repo RepoRef) (RepoPermission, error)
	Repositories(ctx context.Context, page PageRequest) (Page[Repo], error)
	OpenPullRequest(ctx context.Context, draft PullRequestDraft) (PullRequest, error)
	PullRequest(ctx context.Context, ref PullRequestRef, since Revision) (PullRequest, error)
	Checks(ctx context.Context, repo RepoRef, commit CommitSHA, page PageRequest) (Page[Check], error)
	JobLog(ctx context.Context, job JobRef, maxBytes int) ([]byte, error)
	ReviewThreads(ctx context.Context, ref PullRequestRef, page PageRequest) (Page[ReviewThread], error)
	ReplyToThread(ctx context.Context, thread ThreadRef, body string) error
	Issue(ctx context.Context, ref IssueRef) (Issue, error)
	Issues(ctx context.Context, repo RepoRef, query IssueQuery, page PageRequest) (Page[Issue], error)
}

// Revision is the opaque version of a pull request or an issue listing the forge reports: its ETag or the equivalent.
type Revision string

// Connection describes the account a forge plugin is connected as on its host: who it is, where its token came from, the scopes the forge reports for it, and the rate limit left.
type Connection struct {
	Login       string
	Source      TokenSource
	Permissions []string
	RateLimit   RateLimit
}

// RateLimit is the request budget the forge reports for the token.
type RateLimit struct {
	Remaining int
	Reset     time.Time
}

// Actor is an account that wrote something on the forge: an author of a comment, an issue or a pull request.
type Actor struct {
	Login       string
	ID          int64
	Association AuthorAssociation
	Bot         bool
}

// PullRequestDraft is what a plugin needs to open a pull request: the repository, the branch that carries the change, the branch it merges into, and the text.
type PullRequestDraft struct {
	Repo  RepoRef
	Head  string
	Base  string
	Title string
	Body  string
	Draft bool
}

// PullRequest is the state of a pull request as the forge reports it.
type PullRequest struct {
	Ref          PullRequestRef
	Title        string
	URL          string
	Head         string
	Base         string
	HeadSHA      CommitSHA
	State        contracts.PullRequestState
	Draft        bool
	Merge        MergeState
	Checks       contracts.ChecksState
	LatestReview ReviewID
	Author       Actor
	Revision     Revision
	Additions    *int
	Deletions    *int
}

// ReviewID is the opaque identifier of a review the forge reports, compared for equality only, as with [Revision].
type ReviewID string

// PullRequestFeed is the optional event stream of a forge, which a plugin implements when its forge grants one.
type PullRequestFeed interface {
	PullRequestEvents(ctx context.Context, ref PullRequestRef) (<-chan PullRequestSignal, error)
}

// IssueWriter is the optional interface of a forge that opens issues and comments on them, which a plugin implements beside [Forge].
type IssueWriter interface {
	OpenIssue(ctx context.Context, draft IssueDraft) (Issue, error)
	CommentOnIssue(ctx context.Context, ref IssueRef, body string) error
}

// IssueDraft is what a plugin needs to open an issue: the repository, the text, and the labels to put on it.
type IssueDraft struct {
	Repo   RepoRef
	Title  string
	Body   string
	Labels []string
}

// PullRequestSignal is one event of a [PullRequestFeed].
type PullRequestSignal struct {
	Kind PullRequestEventKind
	Err  error
}

// Check is one status of a commit: check runs and commit statuses are both mapped onto Check.
type Check struct {
	Name        string
	Commit      CommitSHA
	Status      CheckStatus
	Conclusion  CheckConclusion
	URL         string
	Job         *JobRef
	AppID       int64
	Attempt     int64
	StartedAt   time.Time
	CompletedAt time.Time
}

// RequiredCheck is a check that a branch requires to merge: its name, and the AppID of the app or integration that must report it.
type RequiredCheck struct {
	name  string
	appID int64
}

// NewRequiredCheck returns the requirement of the check name, reported by the app appID.
func NewRequiredCheck(name string, appID int64) (RequiredCheck, error) {
	if name == "" {
		return RequiredCheck{}, ErrEmptyRequiredCheckName
	}
	return RequiredCheck{name: name, appID: appID}, nil
}

// Name is the name of the required check.
func (r RequiredCheck) Name() string { return r.name }

// AppID is the app that must report the check, zero when any source does.
func (r RequiredCheck) AppID() int64 { return r.appID }

// RequiredChecksSource is the optional rule set of a forge, which a plugin implements when its forge reports the checks a branch requires to merge.
type RequiredChecksSource interface {
	RequiredChecks(ctx context.Context, repo RepoRef, branch BranchName) ([]RequiredCheck, error)
}

// Concluded returns the conclusion of a completed check and true.
func (c Check) Concluded() (CheckConclusion, bool) {
	if c.Status != CheckCompleted {
		return ConclusionNone, false
	}
	return c.Conclusion, true
}

// Duration returns the time from the start of a check to its completion, and true when both instants are known and the completion does not precede the start.
func (c Check) Duration() (time.Duration, bool) {
	if c.StartedAt.IsZero() || c.CompletedAt.IsZero() || c.CompletedAt.Before(c.StartedAt) {
		return 0, false
	}
	return c.CompletedAt.Sub(c.StartedAt), true
}

// ReviewThread is a conversation anchored to a line of a pull request's diff.
type ReviewThread struct {
	ID       string
	Path     string
	Line     int
	Resolved bool
	Comments []ReviewComment
}

// ReviewComment is one message of a review thread, in the order the forge holds them.
type ReviewComment struct {
	Author    Actor
	Body      string
	CreatedAt time.Time
}

// Issue is the state of an issue as the forge reports it.
type Issue struct {
	Ref           IssueRef
	Title         string
	Body          string
	URL           string
	Author        Actor
	Labels        []string
	Assignees     []Actor
	State         IssueState
	CreatedAt     time.Time
	UpdatedAt     time.Time
	IsPullRequest bool
}

// IssueQuery selects the issues of a listing: the labels every issue must carry, the login an issue must mention, the time from which an issue must have been updated, the state to list and the order.
type IssueQuery struct {
	Labels       []string
	Mentioned    Login
	UpdatedSince time.Time
	State        IssueState
	Sort         IssueSort
	Direction    SortDirection
}

// Listed is the state a listing reads: [IssueOpen] when State is the zero value, and State otherwise.
func (q IssueQuery) Listed() IssueState {
	if q.State == IssueStateUnknown {
		return IssueOpen
	}
	return q.State
}

// IssueListing is one page of an issue listing read with a revision.
type IssueListing struct {
	Page     Page[Issue]
	Revision Revision
}

// ConditionalIssues is the optional interface of a forge that reports the revision of an issue listing, which a plugin implements beside [Forge].
type ConditionalIssues interface {
	IssuesSince(ctx context.Context, repo RepoRef, query IssueQuery, page PageRequest, since Revision) (IssueListing, error)
}
