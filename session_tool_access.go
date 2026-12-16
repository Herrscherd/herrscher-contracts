package contracts

import (
	"errors"
	"fmt"
)

// ToolAccess is the closed set of levels a session's tools may run at, from read only to unrestricted.
type ToolAccess int

const (
	// ToolAccessReadOnly lets a session read and search, and refuses every write.
	ToolAccessReadOnly ToolAccess = iota + 1
	// ToolAccessAsk asks a human before each file edit and each command.
	ToolAccessAsk
	// ToolAccessAcceptEdits lets file edits through and still asks before a command.
	ToolAccessAcceptEdits
	// ToolAccessAllowlist refuses every tool the policy does not explicitly allow.
	ToolAccessAllowlist
	// ToolAccessUnrestricted lets every tool run without a prompt.
	ToolAccessUnrestricted
)

// String renders the level as its wire word.
func (a ToolAccess) String() string {
	switch a {
	case ToolAccessReadOnly:
		return "read_only"
	case ToolAccessAsk:
		return "ask"
	case ToolAccessAcceptEdits:
		return "accept_edits"
	case ToolAccessAllowlist:
		return "allowlist"
	case ToolAccessUnrestricted:
		return "unrestricted"
	}
	return fmt.Sprintf("ToolAccess(%d)", int(a))
}

// ToolAccesses lists every level, from read only to unrestricted.
func ToolAccesses() []ToolAccess {
	return []ToolAccess{ToolAccessReadOnly, ToolAccessAsk, ToolAccessAcceptEdits, ToolAccessAllowlist, ToolAccessUnrestricted}
}

// ErrUnknownToolAccess is returned for text, or a value, that names no tool access level.
var ErrUnknownToolAccess = errors.New("unknown tool access level")

// ParseToolAccess reads a level from the wire word [ToolAccess.String] writes.
func ParseToolAccess(text string) (ToolAccess, error) {
	for _, level := range ToolAccesses() {
		if level.String() == text {
			return level, nil
		}
	}
	return 0, ErrUnknownToolAccess
}

// MarshalText writes the wire word of the level, and refuses a value that names no level.
func (a ToolAccess) MarshalText() ([]byte, error) {
	if !a.isKnown() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownToolAccess, int(a))
	}
	return []byte(a.String()), nil
}

// UnmarshalText reads the wire word of a level, as [ParseToolAccess] does.
func (a *ToolAccess) UnmarshalText(text []byte) error {
	parsed, err := ParseToolAccess(string(text))
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}

func (a ToolAccess) isKnown() bool {
	for _, level := range ToolAccesses() {
		if a == level {
			return true
		}
	}
	return false
}
