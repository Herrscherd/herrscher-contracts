package contracts

import (
	"errors"
	"fmt"
)

const failedName = "failed"

// ChecksState is the summary of the checks on a pull request's head commit.
type ChecksState int

const (
	// ChecksUnknown is a pull request whose checks the forge has not reported.
	ChecksUnknown ChecksState = iota
	// ChecksNone is a pull request whose head commit has no check.
	ChecksNone
	// ChecksPending is a pull request with a check that has not completed and no failed or action-required check.
	ChecksPending
	// ChecksPassed is a pull request whose checks all completed successfully.
	ChecksPassed
	// ChecksFailed is a pull request with a completed check that failed.
	ChecksFailed
	// ChecksActionRequired is a pull request with a check that waits for a person to act, and no failed check.
	ChecksActionRequired
)

// String renders the state as its short name.
func (s ChecksState) String() string {
	switch s {
	case ChecksUnknown:
		return "unknown"
	case ChecksNone:
		return "none"
	case ChecksPending:
		return "pending"
	case ChecksPassed:
		return "passed"
	case ChecksFailed:
		return failedName
	case ChecksActionRequired:
		return "action_required"
	}
	return fmt.Sprintf("ChecksState(%d)", int(s))
}

// ErrUnknownChecksState is returned for text that names no checks state.
var ErrUnknownChecksState = errors.New("unknown checks state")

// ParseChecksState reads a state from the text form [ChecksState.String] writes.
func ParseChecksState(text string) (ChecksState, error) {
	for _, state := range checksStates() {
		if state.String() == text {
			return state, nil
		}
	}
	return 0, ErrUnknownChecksState
}

// ChecksStates lists every state, in declaration order.
func ChecksStates() []ChecksState {
	return checksStates()
}

func checksStates() []ChecksState {
	return []ChecksState{ChecksUnknown, ChecksNone, ChecksPending, ChecksPassed, ChecksFailed, ChecksActionRequired}
}
