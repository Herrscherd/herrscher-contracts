package contracts

import (
	"errors"
	"fmt"
	"time"
)

// CompactOutcome says how a compaction stage ended.
type CompactOutcome int

const (
	// CompactDone is a stage that compacted the context enough to stop the stack.
	CompactDone CompactOutcome = iota + 1
	// CompactShort is a stage that shortened the context without stopping the stack.
	CompactShort
	// CompactFailed is a stage that ran and could not compact the context.
	CompactFailed
	// CompactDryRun is a stage that measured what it would do and changed nothing.
	CompactDryRun
	// CompactSkipped is a stage that had nothing to compact, or was not wired.
	CompactSkipped
)

// CompactOutcomes lists every outcome, in declaration order.
func CompactOutcomes() []CompactOutcome {
	return []CompactOutcome{CompactDone, CompactShort, CompactFailed, CompactDryRun, CompactSkipped}
}

// String renders the outcome as its text form, the one [ParseCompactOutcome] reads back.
func (o CompactOutcome) String() string {
	switch o {
	case CompactDone:
		return "done"
	case CompactShort:
		return "short"
	case CompactFailed:
		return "failed"
	case CompactDryRun:
		return "dry_run"
	case CompactSkipped:
		return "skipped"
	}
	return fmt.Sprintf("CompactOutcome(%d)", int(o))
}

func (o CompactOutcome) isKnown() bool {
	for _, outcome := range CompactOutcomes() {
		if outcome == o {
			return true
		}
	}
	return false
}

// ErrUnknownCompactOutcome is returned for text, or a value, that names no outcome.
var ErrUnknownCompactOutcome = errors.New("unknown compaction outcome")

// ParseCompactOutcome reads an outcome from the text form [CompactOutcome.String] writes.
func ParseCompactOutcome(text string) (CompactOutcome, error) {
	for _, outcome := range CompactOutcomes() {
		if outcome.String() == text {
			return outcome, nil
		}
	}
	return 0, ErrUnknownCompactOutcome
}

// MarshalText writes the text form of the outcome.
func (o CompactOutcome) MarshalText() ([]byte, error) {
	if !o.isKnown() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownCompactOutcome, int(o))
	}
	return []byte(o.String()), nil
}

// UnmarshalText reads the text form of an outcome, as [ParseCompactOutcome] does.
func (o *CompactOutcome) UnmarshalText(text []byte) error {
	parsed, err := ParseCompactOutcome(string(text))
	if err != nil {
		return err
	}
	*o = parsed
	return nil
}

// CompactStats is what a stage measured while it ran, for the usage report.
type CompactStats struct {
	Stage          string         `json:"Stage"`
	Outcome        CompactOutcome `json:"Outcome"`
	Calls          int            `json:"Calls"`
	Kept           int            `json:"Kept"`
	Truncated      int            `json:"Truncated"`
	Pruned         int            `json:"Pruned"`
	Pinned         int            `json:"Pinned"`
	CharsBefore    int            `json:"CharsBefore"`
	CharsAfter     int            `json:"CharsAfter"`
	TokensRemoved  int            `json:"TokensRemoved"`
	Requests       int            `json:"Requests"`
	RequestTokens  int            `json:"RequestTokens"`
	StateTokens    int            `json:"StateTokens,omitempty"`
	StateReduction string         `json:"StateReduction,omitempty"`
	Duration       time.Duration  `json:"Duration"`
}

// ErrNegativeCompactCount is returned by [CompactStats.Validate] when one of the counts of the stats is negative.
var ErrNegativeCompactCount = errors.New("negative compaction count")

// Validate checks the stats before the host writes them.
func (s CompactStats) Validate() error {
	if !s.Outcome.isKnown() {
		return fmt.Errorf("%w: %d", ErrUnknownCompactOutcome, int(s.Outcome))
	}
	for _, count := range s.counts() {
		if count.value < 0 {
			return fmt.Errorf("%w: %s is %d", ErrNegativeCompactCount, count.name, count.value)
		}
	}
	return nil
}

type namedCount struct {
	name  string
	value int64
}

func (s CompactStats) counts() []namedCount {
	return []namedCount{
		{"Calls", int64(s.Calls)},
		{"Kept", int64(s.Kept)},
		{"Truncated", int64(s.Truncated)},
		{"Pruned", int64(s.Pruned)},
		{"Pinned", int64(s.Pinned)},
		{"CharsBefore", int64(s.CharsBefore)},
		{"CharsAfter", int64(s.CharsAfter)},
		{"TokensRemoved", int64(s.TokensRemoved)},
		{"Requests", int64(s.Requests)},
		{"RequestTokens", int64(s.RequestTokens)},
		{"StateTokens", int64(s.StateTokens)},
		{"Duration", int64(s.Duration)},
	}
}
