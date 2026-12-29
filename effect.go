package contracts

import (
	"errors"
	"fmt"
	"slices"
)

// Effect is what an operation does to the service behind an instance, and so how the host lets a session run it.
type Effect int

const (
	// EffectRead changes nothing.
	EffectRead Effect = iota + 1
	// EffectWrite changes the service. A failed write counts as having reached it unless its error wraps [connector.ErrUnsent].
	EffectWrite
	// EffectSend delivers something to someone outside the service, run at once under the send grant. A failed send counts as having reached the service unless its error wraps [connector.ErrUnsent].
	EffectSend
	// EffectAdmin changes the service beyond its content, such as deleting a whole container.
	EffectAdmin
)

// String renders the effect as its short name.
func (e Effect) String() string {
	switch e {
	case EffectRead:
		return "read"
	case EffectWrite:
		return "write"
	case EffectSend:
		return "send"
	case EffectAdmin:
		return "admin"
	}
	return fmt.Sprintf("Effect(%d)", int(e))
}

// MarshalText writes the short name of the effect, and refuses a value that is none of the four.
func (e Effect) MarshalText() ([]byte, error) {
	if !e.known() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownEffect, int(e))
	}
	return []byte(e.String()), nil
}

// UnmarshalText reads the short name of an effect and refuses any other word.
func (e *Effect) UnmarshalText(text []byte) error {
	for _, candidate := range effects() {
		if candidate.String() == string(text) {
			*e = candidate
			return nil
		}
	}
	return fmt.Errorf("%w: %q", ErrUnknownEffect, text)
}

func effects() []Effect {
	return []Effect{EffectRead, EffectWrite, EffectSend, EffectAdmin}
}

func (e Effect) known() bool {
	return slices.Contains(effects(), e)
}

// ErrUnknownEffect reports an effect outside the closed set.
var ErrUnknownEffect = errors.New("effect is none of read, write, send and admin")
