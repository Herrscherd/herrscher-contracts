package contracts

import (
	"errors"
	"slices"
)

// HandoffMode is how much of the earlier conversation a session switch carries into the new backend.
type HandoffMode string

const (
	// HandoffNone carries nothing of the earlier conversation.
	HandoffNone HandoffMode = "none"
	// HandoffFull carries the whole recorded conversation.
	HandoffFull HandoffMode = "full"
	// HandoffSummary carries the last turns of the recorded conversation.
	HandoffSummary HandoffMode = "summary"
)

// ErrHandoffMode reports a word that names no handoff mode.
var ErrHandoffMode = errors.New("unknown handoff mode")

// HandoffModes lists every handoff mode, in the order they are offered.
func HandoffModes() []HandoffMode {
	return []HandoffMode{HandoffNone, HandoffFull, HandoffSummary}
}

// ParseHandoffMode reads a handoff mode from its word, and returns ErrHandoffMode for any other.
func ParseHandoffMode(word string) (HandoffMode, error) {
	mode := HandoffMode(word)
	if !slices.Contains(HandoffModes(), mode) {
		return "", ErrHandoffMode
	}
	return mode, nil
}
