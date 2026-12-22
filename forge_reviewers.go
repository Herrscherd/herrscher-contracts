package contracts

import (
	"context"
	"errors"
	"fmt"
)

// PullRequestReviewerLister is the optional interface of a forge that lists the reviewers of a pull request, which a plugin implements beside [Forge].
type PullRequestReviewerLister interface {
	// PullRequestReviewers lists one page of the reviewers of ref with the state each one stands in, and returns [ErrForgeWrongHost] for a pull request on another host and [ErrInvalidPageLimit] for a page limit outside 0 to [MaxPageLimit].
	PullRequestReviewers(ctx context.Context, ref PullRequestRef, page PageRequest) (Page[PullRequestReviewer], error)
}

// PullRequestReviewer is one account asked to review a pull request, with the state it stands in.
type PullRequestReviewer struct {
	login ForgeLogin
	state ReviewerState
}

// NewPullRequestReviewer returns the reviewer login in state, refusing a zero login with [ErrInvalidForgeLogin] and a state outside its closed set with [ErrUnknownReviewerState].
func NewPullRequestReviewer(login ForgeLogin, state ReviewerState) (PullRequestReviewer, error) {
	switch {
	case login.IsZero():
		return PullRequestReviewer{}, ErrInvalidForgeLogin
	case !state.isKnown():
		return PullRequestReviewer{}, fmt.Errorf("%d: %w", int(state), ErrUnknownReviewerState)
	}
	return PullRequestReviewer{login: login, state: state}, nil
}

// Login is the account asked to review.
func (r PullRequestReviewer) Login() ForgeLogin { return r.login }

// State is where the review of the account stands.
func (r PullRequestReviewer) State() ReviewerState { return r.state }

// ReviewerState is where a requested reviewer stands: its latest decisive review (approve or request changes) sets it, a comment never erases it, a dismissed review counts as never submitted, and a new request for review resets it to pending.
type ReviewerState int

const (
	// ReviewerApproved is a reviewer whose standing decisive review approves the pull request.
	ReviewerApproved ReviewerState = iota + 1
	// ReviewerChangesRequested is a reviewer whose standing decisive review asks for changes.
	ReviewerChangesRequested
	// ReviewerCommented is a reviewer who left comments and no decisive review.
	ReviewerCommented
	// ReviewerPending is a reviewer asked to review who has no standing review, or was asked again after one.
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
