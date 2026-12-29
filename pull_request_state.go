package contracts

import (
	"errors"
	"fmt"
)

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

func (s PullRequestState) isKnown() bool {
	for _, state := range PullRequestStates() {
		if state == s {
			return true
		}
	}
	return false
}
