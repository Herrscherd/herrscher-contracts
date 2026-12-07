package contracts

import (
	"context"
	"errors"
	"fmt"
)

// Compactor is an OPTIONAL capability of a live instance: it shortens the conversation of one session so the context window has room again.
type Compactor interface {
	Compact(ctx context.Context, req CompactRequest, onEvent func(BackendEvent)) (CompactResult, error)
}

// StageTrigger is an OPTIONAL capability of a [Compactor]: it asks the host to run the stage before the session reaches the host's own threshold, the AutoCompactPercent of the session.
type StageTrigger interface {
	TriggerPercent() int
}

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

// CompactRequest is one compaction a stage is asked to run.
type CompactRequest struct {
	Session       SessionInfo
	Trigger       CompactTrigger
	UsageMeasured bool
	TokensUsed    int
	TokenLimit    int
	Instruction   string
	History       HistoryEditor
}

// CompactResult is what a stage reports once it has run.
type CompactResult struct {
	TokensAfter    int
	TokensMeasured bool
	Note           string
	Done           bool
	Notice         Notice
	Stats          *CompactStats
	StageStats     []CompactStats
}

// ErrAutoCompactPercentOutOfRange is returned by [ValidateAutoCompactPercent] for a percentage outside 0 to 100.
var ErrAutoCompactPercentOutOfRange = errors.New("auto compact percent out of range")

// ValidateAutoCompactPercent checks a SessionInfo.AutoCompactPercent: zero means no automatic compaction, and 1 to 100 is the share of the window that triggers it.
func ValidateAutoCompactPercent(percent int) error {
	if !percentInRange(percent) {
		return fmt.Errorf("%w: %d", ErrAutoCompactPercentOutOfRange, percent)
	}
	return nil
}

// ErrStageTriggerPercentOutOfRange is returned by [ValidateStageTriggerPercent] for a percentage outside 0 to 100.
var ErrStageTriggerPercentOutOfRange = errors.New("stage trigger percent out of range")

// ValidateStageTriggerPercent checks the value of [StageTrigger.TriggerPercent]: zero means the host's threshold, and 1 to 100 is the share of the window at which the stage runs.
func ValidateStageTriggerPercent(percent int) error {
	if !percentInRange(percent) {
		return fmt.Errorf("%w: %d", ErrStageTriggerPercentOutOfRange, percent)
	}
	return nil
}

func percentInRange(percent int) bool {
	return percent >= 0 && percent <= 100
}
