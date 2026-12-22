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
}

// NewPullRequestReviewer returns the reviewer account in state, with the account bounded like a repository description, refusing an account with no text with [ErrEmptyReviewerAccount] and a state outside its closed set with [ErrUnknownReviewerState].
func NewPullRequestReviewer(account string, state ReviewerState) (PullRequestReviewer, error) {
	switch {
	case strings.TrimSpace(account) == "":
		return PullRequestReviewer{}, ErrEmptyReviewerAccount
	case !state.isKnown():
		return PullRequestReviewer{}, fmt.Errorf("%d: %w", int(state), ErrUnknownReviewerState)
	}
	return PullRequestReviewer{account: truncateDescription(account), state: state}, nil
}

// Account is the name of the account, which need not be a forge login: a bot such as dependabot[bot] is one too.
func (r PullRequestReviewer) Account() string { return r.account }

// State is where the account stands as a reviewer.
func (r PullRequestReviewer) State() ReviewerState { return r.state }

// ErrEmptyReviewerAccount reports a reviewer account with no text.
var ErrEmptyReviewerAccount = errors.New("reviewer account is empty")

// ReviewRecord is one review a reviewer submitted on a pull request, with the verdict it gives and whether the forge has since dismissed it.
type ReviewRecord struct {
	Verdict   ReviewVerdict
	Dismissed bool
}

// DeriveReviewerState gives the state of one reviewer from its reviews in submission order and whether it is requested now, and returns false when the reviewer is not listed: a request now makes it pending whatever its history, else the latest undismissed approval or request for changes sets its state, else an undismissed comment makes it commented, else it is not listed.
func DeriveReviewerState(reviews []ReviewRecord, requested bool) (ReviewerState, bool) {
	if requested {
		return ReviewerPending, true
	}
	for index := len(reviews) - 1; index >= 0; index-- {
		if reviews[index].Dismissed {
			continue
		}
		switch reviews[index].Verdict {
		case ReviewVerdictApprove:
			return ReviewerApproved, true
		case ReviewVerdictRequestChanges:
			return ReviewerChangesRequested, true
		case ReviewVerdictComment:
		}
	}
	for _, review := range reviews {
		if !review.Dismissed && review.Verdict == ReviewVerdictComment {
			return ReviewerCommented, true
		}
	}
	return 0, false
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
