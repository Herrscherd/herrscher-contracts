package contracts

import (
	"errors"
	"fmt"
)

// CompactTrigger says why a compaction runs.
type CompactTrigger int

const (
	// TriggerManual is a compaction the operator asked for, with /compact.
	TriggerManual CompactTrigger = iota + 1
	// TriggerAutomatic is a compaction the host ran because the session reached its AutoCompactPercent.
	TriggerAutomatic
)

// CompactTriggers lists every trigger, in declaration order.
func CompactTriggers() []CompactTrigger {
	return []CompactTrigger{TriggerManual, TriggerAutomatic}
}

// String renders the trigger as its text form, the one [ParseCompactTrigger] reads back.
func (t CompactTrigger) String() string {
	switch t {
	case TriggerManual:
		return "manual"
	case TriggerAutomatic:
		return "automatic"
	}
	return fmt.Sprintf("CompactTrigger(%d)", int(t))
}

// ErrUnknownCompactTrigger is returned for text, or a value, that names no trigger.
var ErrUnknownCompactTrigger = errors.New("unknown compaction trigger")

// ParseCompactTrigger reads a trigger from the text form [CompactTrigger.String] writes.
func ParseCompactTrigger(text string) (CompactTrigger, error) {
	for _, trigger := range CompactTriggers() {
		if trigger.String() == text {
			return trigger, nil
		}
	}
	return 0, ErrUnknownCompactTrigger
}

// MarshalText writes the text form of the trigger.
func (t CompactTrigger) MarshalText() ([]byte, error) {
	if !t.isKnown() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownCompactTrigger, int(t))
	}
	return []byte(t.String()), nil
}

// UnmarshalText reads the text form of a trigger, as [ParseCompactTrigger] does.
func (t *CompactTrigger) UnmarshalText(text []byte) error {
	parsed, err := ParseCompactTrigger(string(text))
	if err != nil {
		return err
	}
	*t = parsed
	return nil
}

func (t CompactTrigger) isKnown() bool {
	for _, trigger := range CompactTriggers() {
		if trigger == t {
			return true
		}
	}
	return false
}
