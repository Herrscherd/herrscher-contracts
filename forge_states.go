package contracts

import (
	"errors"
	"fmt"
)

const (
	noneName    = "none"
	unknownName = "unknown"
	failedName  = "failed"
)

// TokenSource says where a forge token came from.
type TokenSource int

const (
	// TokenSourceSaved is a token the operator stored in the host.
	TokenSourceSaved TokenSource = iota + 1
	// TokenSourceApp is a token the host minted for an installed forge App.
	TokenSourceApp
	// TokenSourceEnv is a token read from the environment of the host.
	TokenSourceEnv
	// TokenSourceCLI is a token borrowed from the login of the forge's own command line tool.
	TokenSourceCLI
)

// String renders the source as its short name.
func (s TokenSource) String() string {
	switch s {
	case TokenSourceSaved:
		return "saved"
	case TokenSourceApp:
		return "app"
	case TokenSourceEnv:
		return "env"
	case TokenSourceCLI:
		return "cli"
	}
	return unknownName
}

func (s TokenSource) known() bool {
	switch s {
	case TokenSourceSaved, TokenSourceApp, TokenSourceEnv, TokenSourceCLI:
		return true
	}
	return false
}

// PullRequestState is where a pull request stands.
type PullRequestState int

const (
	// PullRequestOpen is a pull request that awaits review or merge.
	PullRequestOpen PullRequestState = iota + 1
	// PullRequestClosed is a pull request closed without being merged.
	PullRequestClosed
	// PullRequestMerged is a pull request whose change reached its base branch.
	PullRequestMerged
)

// String renders the state as its short name.
func (s PullRequestState) String() string {
	switch s {
	case PullRequestOpen:
		return "open"
	case PullRequestClosed:
		return "closed"
	case PullRequestMerged:
		return "merged"
	}
	return fmt.Sprintf("PullRequestState(%d)", int(s))
}

// PullRequestStates lists every state, in declaration order.
func PullRequestStates() []PullRequestState {
	return []PullRequestState{PullRequestOpen, PullRequestClosed, PullRequestMerged}
}

// ErrUnknownPullRequestState is returned for text, or a value, that names no pull request state.
var ErrUnknownPullRequestState = errors.New("unknown pull request state")

// ParsePullRequestState reads a state from the text form [PullRequestState.String] writes.
func ParsePullRequestState(text string) (PullRequestState, error) {
	for _, state := range PullRequestStates() {
		if state.String() == text {
			return state, nil
		}
	}
	return 0, ErrUnknownPullRequestState
}

// MarshalText writes the text form of the state.
func (s PullRequestState) MarshalText() ([]byte, error) {
	if !s.isKnown() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownPullRequestState, int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText reads the text form of a state, as [ParsePullRequestState] does.
func (s *PullRequestState) UnmarshalText(text []byte) error {
	parsed, err := ParsePullRequestState(string(text))
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}

// PullRequestEventKind is the kind of change a [PullRequestSignal] reports.
type PullRequestEventKind int

const (
	// PullRequestReviewSubmitted is a review submitted on the pull request.
	PullRequestReviewSubmitted PullRequestEventKind = iota + 1
	// PullRequestNewCommit is a commit pushed to the branch of the pull request.
	PullRequestNewCommit
	// PullRequestStateChanged is a pull request opened, closed, reopened or merged.
	PullRequestStateChanged
	// PullRequestMergeConflict is a pull request whose branch came to conflict with its base.
	PullRequestMergeConflict
	// PullRequestChecksChanged is a check of the pull request that started or completed.
	PullRequestChecksChanged
)

// String renders the kind as its short name.
func (k PullRequestEventKind) String() string {
	switch k {
	case PullRequestReviewSubmitted:
		return "review_submitted"
	case PullRequestNewCommit:
		return "new_commit"
	case PullRequestStateChanged:
		return "state_changed"
	case PullRequestMergeConflict:
		return "merge_conflict"
	case PullRequestChecksChanged:
		return "checks_changed"
	}
	return fmt.Sprintf("PullRequestEventKind(%d)", int(k))
}

// ErrUnknownPullRequestEventKind is returned for text that names no pull request event kind.
var ErrUnknownPullRequestEventKind = errors.New("unknown pull request event kind")

// ParsePullRequestEventKind reads a kind from the text form [PullRequestEventKind.String] writes.
func ParsePullRequestEventKind(text string) (PullRequestEventKind, error) {
	for _, kind := range pullRequestEventKinds() {
		if kind.String() == text {
			return kind, nil
		}
	}
	return 0, ErrUnknownPullRequestEventKind
}

func pullRequestEventKinds() []PullRequestEventKind {
	return []PullRequestEventKind{
		PullRequestReviewSubmitted,
		PullRequestNewCommit,
		PullRequestStateChanged,
		PullRequestMergeConflict,
		PullRequestChecksChanged,
	}
}

func (s PullRequestState) isKnown() bool {
	for _, state := range PullRequestStates() {
		if state == s {
			return true
		}
	}
	return false
}

// MergeMethod is how a pull request reaches its base branch.
type MergeMethod int

const (
	// MergeMethodMerge records a merge commit that keeps every commit of the branch.
	MergeMethodMerge MergeMethod = iota + 1
	// MergeMethodSquash folds the branch into one commit on the base branch.
	MergeMethodSquash
	// MergeMethodRebase replays the commits of the branch onto the base branch.
	MergeMethodRebase
)

// String renders the method as its short name.
func (m MergeMethod) String() string {
	switch m {
	case MergeMethodMerge:
		return "merge"
	case MergeMethodSquash:
		return "squash"
	case MergeMethodRebase:
		return "rebase"
	}
	return fmt.Sprintf("MergeMethod(%d)", int(m))
}

// MergeState is what the forge says about merging a pull request now.
type MergeState int

const (
	// MergeStateUnknown is a pull request whose merge state the forge has not computed yet.
	MergeStateUnknown MergeState = iota
	// MergeStateClean is a pull request that can be merged now.
	MergeStateClean
	// MergeStateConflicting is a pull request whose branch conflicts with its base.
	MergeStateConflicting
	// MergeStateBlocked is a pull request that waits for required checks or reviews.
	MergeStateBlocked
	// MergeStateBehind is a pull request whose base has moved past its branch.
	MergeStateBehind
	// MergeStateDraft is a pull request that is still a draft.
	MergeStateDraft
)

// String renders the state as its short name.
func (s MergeState) String() string {
	switch s {
	case MergeStateUnknown:
		return "unknown"
	case MergeStateClean:
		return "clean"
	case MergeStateConflicting:
		return "conflicting"
	case MergeStateBlocked:
		return "blocked"
	case MergeStateBehind:
		return "behind"
	case MergeStateDraft:
		return "draft"
	}
	return fmt.Sprintf("MergeState(%d)", int(s))
}

// AuthorAssociation is how an account stands toward a repository.
type AuthorAssociation int

const (
	// AssociationNone is an account the forge gives no association to.
	AssociationNone AuthorAssociation = iota
	// AssociationOwner is the owner of the repository.
	AssociationOwner
	// AssociationMember is a member of the organization that owns the repository.
	AssociationMember
	// AssociationCollaborator is an account invited to the repository.
	AssociationCollaborator
	// AssociationContributor is an account that has contributed before.
	AssociationContributor
	// AssociationFirstTimer is an account whose first contribution is this one.
	AssociationFirstTimer
	// AssociationOther is an account with no other association.
	AssociationOther
)

// String renders the association as its short name.
func (a AuthorAssociation) String() string {
	switch a {
	case AssociationNone:
		return noneName
	case AssociationOwner:
		return "owner"
	case AssociationMember:
		return "member"
	case AssociationCollaborator:
		return "collaborator"
	case AssociationContributor:
		return "contributor"
	case AssociationFirstTimer:
		return "first_timer"
	case AssociationOther:
		return "other"
	}
	return fmt.Sprintf("AuthorAssociation(%d)", int(a))
}

// IssueState is whether an issue is open.
type IssueState int

const (
	// IssueStateUnknown is an issue whose state the forge did not report.
	IssueStateUnknown IssueState = iota
	// IssueOpen is an issue that awaits work or a decision.
	IssueOpen
	// IssueClosed is an issue that was resolved or dropped.
	IssueClosed
	issueStateEnd
)

// String renders the state as its short name.
func (s IssueState) String() string {
	switch s {
	case IssueStateUnknown:
		return unknownName
	case IssueOpen:
		return "open"
	case IssueClosed:
		return "closed"
	case issueStateEnd:
	}
	return fmt.Sprintf("IssueState(%d)", int(s))
}

// RepoPermission is the rights an account holds on one repository, from none to admin.
type RepoPermission int

const (
	// PermissionNone is an account with no right on the repository.
	PermissionNone RepoPermission = iota
	// PermissionRead is an account that can read the repository.
	PermissionRead
	// PermissionTriage is an account that can manage issues and pull requests without writing code.
	PermissionTriage
	// PermissionWrite is an account that can push to the repository.
	PermissionWrite
	// PermissionMaintain is an account that can manage the repository without owning it.
	PermissionMaintain
	// PermissionAdmin is an account that holds every right on the repository.
	PermissionAdmin
)

// String renders the permission as its short name.
func (p RepoPermission) String() string {
	switch p {
	case PermissionNone:
		return noneName
	case PermissionRead:
		return "read"
	case PermissionTriage:
		return "triage"
	case PermissionWrite:
		return "write"
	case PermissionMaintain:
		return "maintain"
	case PermissionAdmin:
		return "admin"
	}
	return fmt.Sprintf("RepoPermission(%d)", int(p))
}

// ReviewVerdict is the verdict a review gives a pull request.
type ReviewVerdict int

const (
	// ReviewVerdictApprove approves the pull request.
	ReviewVerdictApprove ReviewVerdict = iota + 1
	// ReviewVerdictRequestChanges asks the author for changes before the pull request merges.
	ReviewVerdictRequestChanges
	// ReviewVerdictComment leaves comments without approving or asking for changes.
	ReviewVerdictComment
)

// String renders the verdict as its short name.
func (v ReviewVerdict) String() string {
	switch v {
	case ReviewVerdictApprove:
		return "approve"
	case ReviewVerdictRequestChanges:
		return "request_changes"
	case ReviewVerdictComment:
		return "comment"
	}
	return fmt.Sprintf("ReviewVerdict(%d)", int(v))
}

func (v ReviewVerdict) known() bool {
	return v == ReviewVerdictApprove || v == ReviewVerdictRequestChanges || v == ReviewVerdictComment
}

func (v ReviewVerdict) needsBody() bool {
	return v == ReviewVerdictRequestChanges || v == ReviewVerdictComment
}

// DiffSide is the side of a diff a line is read from: the base of the change or its head.
type DiffSide int

const (
	// DiffSideLeft is the base side of the diff, where removed lines stand.
	DiffSideLeft DiffSide = iota + 1
	// DiffSideRight is the head side of the diff, where added and unchanged lines stand.
	DiffSideRight
)

// String renders the side as its short name.
func (s DiffSide) String() string {
	switch s {
	case DiffSideLeft:
		return "left"
	case DiffSideRight:
		return "right"
	}
	return fmt.Sprintf("DiffSide(%d)", int(s))
}

func (s DiffSide) known() bool {
	return s == DiffSideLeft || s == DiffSideRight
}
