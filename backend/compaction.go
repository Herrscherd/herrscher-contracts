package backend

import (
	"context"
	"errors"
	"fmt"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Compactor is an OPTIONAL capability of a live instance: it shortens the conversation of one session so the context window has room again.
type Compactor interface {
	Compact(ctx context.Context, req CompactRequest, onEvent func(Event)) (CompactResult, error)
}

// StageTrigger is an OPTIONAL capability of a [Compactor]: it asks the host to run the stage before the session reaches the host's own threshold, the AutoCompactPercent of the session.
type StageTrigger interface {
	TriggerPercent() int
}

// CompactRequest is one compaction a stage is asked to run.
type CompactRequest struct {
	Session       contracts.SessionInfo
	Trigger       contracts.CompactTrigger
	UsageMeasured bool
	TokensUsed    int
	TokenLimit    int
	Instruction   string
	History       contracts.HistoryEditor
}

// CompactResult is what a stage reports once it has run.
type CompactResult struct {
	TokensAfter    int
	TokensMeasured bool
	Note           string
	Done           bool
	Notice         contracts.Notice
	Stats          *contracts.CompactStats
	StageStats     []contracts.CompactStats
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
