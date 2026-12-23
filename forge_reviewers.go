package contracts

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// PullRequestReviewerLister is the optional interface of a forge that lists the reviewers of a pull request, which a plugin implements beside [Forge].
type PullRequestReviewerLister interface {
	// PullRequestReviewers lists every reviewer of ref, sorted by account name with each account once, excluding the author of ref, and holding the accounts requested now plus those with an undismissed review, and returns [ErrForgeWrongHost] for a pull request on another host.
	PullRequestReviewers(ctx context.Context, ref PullRequestRef) ([]PullRequestReviewer, error)
}

// PullRequestReviewer is one account listed as a reviewer of a pull request, with the state [DeriveReviewerState] gives it.
type PullRequestReviewer struct {
	account string
	state   ReviewerState
	stale   bool
}

// NewPullRequestReviewer returns the reviewer account in its standing, with the account bounded like a repository description, refusing an account with no text with [ErrEmptyReviewerAccount] and a state outside its closed set with [ErrUnknownReviewerState]; only an approval can be stale.
func NewPullRequestReviewer(account string, standing ReviewerStanding) (PullRequestReviewer, error) {
	switch {
	case strings.TrimSpace(account) == "":
		return PullRequestReviewer{}, ErrEmptyReviewerAccount
	case !standing.State.isKnown():
		return PullRequestReviewer{}, fmt.Errorf("%d: %w", int(standing.State), ErrUnknownReviewerState)
	}
	return PullRequestReviewer{
		account: truncateDescription(account),
		state:   standing.State,
		stale:   standing.Stale && standing.State == ReviewerApproved,
	}, nil
}

// Account is the name of the account, which need not be a forge login: a bot such as dependabot[bot] is one too.
func (r PullRequestReviewer) Account() string { return r.account }

// State is where the account stands as a reviewer.
func (r PullRequestReviewer) State() ReviewerState { return r.state }

// Stale reports an approval given on a commit other than the head of the pull request, which no longer stands for the head.
func (r PullRequestReviewer) Stale() bool { return r.stale }

// ErrEmptyReviewerAccount reports a reviewer account with no text.
var ErrEmptyReviewerAccount = errors.New("reviewer account is empty")

// ReviewRecord is one review a reviewer submitted on a pull request, with the verdict it gives, the commit it reviewed and whether the forge has since dismissed it.
type ReviewRecord struct {
	Verdict   ReviewVerdict
	Commit    CommitSHA
	Dismissed bool
}

// ReviewerStanding is where one reviewer stands, with Stale set for an approval given on a commit other than the head.
type ReviewerStanding struct {
	State ReviewerState
	Stale bool
}

// DeriveReviewerState gives the standing of one reviewer from its reviews in submission order, whether it is requested now and the head of the pull request, and returns false when the reviewer is not listed: a latest undismissed request for changes keeps blocking whatever the request now, else a request now makes it pending, else the latest undismissed approval or request for changes sets its state, else an undismissed comment makes it commented, else it is not listed.
func DeriveReviewerState(reviews []ReviewRecord, requested bool, head CommitSHA) (ReviewerStanding, bool) {
	latest, decided := latestDecisiveReview(reviews)
	switch {
	case decided && latest.Verdict == ReviewVerdictRequestChanges:
		return ReviewerStanding{State: ReviewerChangesRequested}, true
	case requested:
		return ReviewerStanding{State: ReviewerPending}, true
	case decided:
		return ReviewerStanding{State: ReviewerApproved, Stale: latest.Commit != head}, true
	case hasUndismissedComment(reviews):
		return ReviewerStanding{State: ReviewerCommented}, true
	}
	return ReviewerStanding{}, false
}

func latestDecisiveReview(reviews []ReviewRecord) (ReviewRecord, bool) {
	for index := len(reviews) - 1; index >= 0; index-- {
		if !reviews[index].Dismissed && reviews[index].Verdict != ReviewVerdictComment {
			return reviews[index], true
		}
	}
	return ReviewRecord{}, false
}

func hasUndismissedComment(reviews []ReviewRecord) bool {
	for _, review := range reviews {
		if !review.Dismissed && review.Verdict == ReviewVerdictComment {
			return true
		}
	}
	return false
}

// ReviewerState is where a reviewer stands, as [DeriveReviewerState] gives it from the reviews it submitted and whether it is requested now.
type ReviewerState int

const (
	// ReviewerApproved is a reviewer whose latest undismissed decisive review approves, as [ReviewVerdictApprove] does.
	ReviewerApproved ReviewerState = iota + 1
	// ReviewerChangesRequested is a reviewer whose latest undismissed decisive review asks for changes, as [ReviewVerdictRequestChanges] does.
	ReviewerChangesRequested
	// ReviewerCommented is a reviewer with an undismissed comment review, as [ReviewVerdictComment] gives, and no decisive review.
	ReviewerCommented
	// ReviewerPending is a reviewer requested to review now, whatever its earlier reviews.
	ReviewerPending
)

// String renders the state as its short name.
func (s ReviewerState) String() string {
	switch s {
	case ReviewerApproved:
		return "approved"
	case ReviewerChangesRequested:
		return "changes_requested"
	case ReviewerCommented:
		return "commented"
	case ReviewerPending:
		return "pending"
	}
	return fmt.Sprintf("ReviewerState(%d)", int(s))
}

// ReviewerStates lists every state, in declaration order.
func ReviewerStates() []ReviewerState {
	return []ReviewerState{ReviewerApproved, ReviewerChangesRequested, ReviewerCommented, ReviewerPending}
}

// ErrUnknownReviewerState is returned for text, or a value, that names no reviewer state.
var ErrUnknownReviewerState = errors.New("unknown reviewer state")

// ParseReviewerState reads a state from the text form [ReviewerState.String] writes.
func ParseReviewerState(text string) (ReviewerState, error) {
	for _, state := range ReviewerStates() {
		if state.String() == text {
			return state, nil
		}
	}
	return 0, ErrUnknownReviewerState
}

// MarshalText writes the text form of the state.
func (s ReviewerState) MarshalText() ([]byte, error) {
	if !s.isKnown() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownReviewerState, int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText reads the text form of a state, as [ParseReviewerState] does.
func (s *ReviewerState) UnmarshalText(text []byte) error {
	parsed, err := ParseReviewerState(string(text))
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}

func (s ReviewerState) isKnown() bool {
	for _, state := range ReviewerStates() {
		if s == state {
			return true
		}
	}
	return false
}
