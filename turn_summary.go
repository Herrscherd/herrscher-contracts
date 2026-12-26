package contracts

// TestsVerdict is the outcome of the tests a turn ran, as a tool reported it.
type TestsVerdict string

const (
	// TestsPassed reports that the tests of the turn all passed.
	TestsPassed TestsVerdict = "passed"
	// TestsFailed reports that a test of the turn failed.
	TestsFailed TestsVerdict = "failed"
)

// TurnSummary is what a finished turn reports about its work: the files it changed in the worktree, the verdict of its tests when a tool reported one, its duration in milliseconds, and whether its branch is ready to push. A field the host cannot read is left unset.
type TurnSummary struct {
	Files       *int         `json:"files,omitempty"`
	Tests       TestsVerdict `json:"tests,omitempty"`
	DurationMs  *int64       `json:"duration_ms,omitempty"`
	ReadyToPush bool         `json:"ready_to_push"`
}

func (s TurnSummary) valid() bool {
	if s.Tests != "" && s.Tests != TestsPassed && s.Tests != TestsFailed {
		return false
	}
	if s.Files != nil && *s.Files < 0 {
		return false
	}
	return s.DurationMs == nil || *s.DurationMs >= 0
}
