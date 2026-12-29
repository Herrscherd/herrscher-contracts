package forge

import (
	"errors"
	"fmt"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// CheckStatus is how far a check has run.
type CheckStatus int

const (
	// CheckQueued is a check that waits for a runner.
	CheckQueued CheckStatus = iota + 1
	// CheckInProgress is a check that is running.
	CheckInProgress
	// CheckCompleted is a check that has finished, and carries a conclusion.
	CheckCompleted
)

// String renders the status as its short name.
func (s CheckStatus) String() string {
	switch s {
	case CheckQueued:
		return "queued"
	case CheckInProgress:
		return "in_progress"
	case CheckCompleted:
		return "completed"
	}
	return fmt.Sprintf("CheckStatus(%d)", int(s))
}

// CheckConclusion is how a completed check ended.
type CheckConclusion int

const (
	// ConclusionNone is a check that has not completed, so has no conclusion.
	ConclusionNone CheckConclusion = iota
	// ConclusionSuccess is a check that passed.
	ConclusionSuccess
	// ConclusionFailure is a check that failed.
	ConclusionFailure
	// ConclusionNeutral is a check that completed without a verdict.
	ConclusionNeutral
	// ConclusionCancelled is a check that was cancelled before it finished.
	ConclusionCancelled
	// ConclusionSkipped is a check that did not run.
	ConclusionSkipped
	// ConclusionTimedOut is a check that ran past its time limit.
	ConclusionTimedOut
	// ConclusionActionRequired is a check that needs a person to act before it can pass.
	ConclusionActionRequired
	// ConclusionOther is a completed check whose conclusion the plugin cannot map.
	ConclusionOther
)

// String renders the conclusion as its short name.
func (c CheckConclusion) String() string {
	switch c {
	case ConclusionNone:
		return noneName
	case ConclusionSuccess:
		return "success"
	case ConclusionFailure:
		return "failure"
	case ConclusionNeutral:
		return "neutral"
	case ConclusionCancelled:
		return "cancelled"
	case ConclusionSkipped:
		return "skipped"
	case ConclusionTimedOut:
		return "timed_out"
	case ConclusionActionRequired:
		return "action_required"
	case ConclusionOther:
		return "other"
	}
	return fmt.Sprintf("CheckConclusion(%d)", int(c))
}

// SummarizeChecks reads the checks of a pull request's head commit as one [contracts.ChecksState].
func SummarizeChecks(checks []Check) contracts.ChecksState {
	if len(checks) == 0 {
		return contracts.ChecksNone
	}
	return rankChecks(checks)
}

// RequiredChecksSummary is the state of a pull request's checks against the checks its branch requires.
type RequiredChecksSummary struct {
	State contracts.ChecksState
	Cause error
}

// SummarizeRequiredChecks reads the checks of a pull request's head commit against the checks its branch requires, as [RequiredChecksSource] returns them, with the error of that read as requiredErr.
func SummarizeRequiredChecks(checks []Check, required []RequiredCheck, requiredErr error) (RequiredChecksSummary, error) {
	for _, requirement := range required {
		if requirement.name == "" {
			return RequiredChecksSummary{}, fmt.Errorf("required check: %w", ErrEmptyRequiredCheckName)
		}
	}
	if requiredErr != nil {
		return summarizeUnknownRequirements(checks, requiredErr), nil
	}
	if len(required) == 0 {
		return RequiredChecksSummary{State: summarizeAll(checks)}, nil
	}
	latest := latestAttempts(checks)
	summary := rankChecks(matchedBy(latest, required))
	if summary == contracts.ChecksFailed || summary == contracts.ChecksActionRequired {
		return RequiredChecksSummary{State: summary}, nil
	}
	for _, requirement := range required {
		if !requirement.metBy(latest) {
			return RequiredChecksSummary{State: contracts.ChecksPending}, nil
		}
	}
	return RequiredChecksSummary{State: summary}, nil
}

func summarizeUnknownRequirements(checks []Check, requiredErr error) RequiredChecksSummary {
	if !errors.Is(requiredErr, ErrRequiredChecksUnknown) {
		return RequiredChecksSummary{State: contracts.ChecksUnknown, Cause: requiredErr}
	}
	state := summarizeAll(checks)
	if state != contracts.ChecksFailed && state != contracts.ChecksActionRequired {
		state = contracts.ChecksPending
	}
	return RequiredChecksSummary{State: state, Cause: requiredErr}
}

func summarizeAll(checks []Check) contracts.ChecksState {
	if len(checks) == 0 {
		return contracts.ChecksNone
	}
	return rankChecks(latestAttempts(checks))
}

func (r RequiredCheck) matches(check Check) bool {
	return check.Name == r.name && (r.appID == 0 || check.AppID == r.appID)
}

func (r RequiredCheck) metBy(checks []Check) bool {
	for i := range checks {
		if r.matches(checks[i]) {
			return true
		}
	}
	return false
}

func matchedBy(checks []Check, required []RequiredCheck) []Check {
	matched := make([]Check, 0, len(checks))
	for index := range checks {
		for _, requirement := range required {
			if requirement.matches(checks[index]) {
				matched = append(matched, checks[index])
				break
			}
		}
	}
	return matched
}

type checkRun struct {
	name  string
	appID int64
}

func latestAttempts(checks []Check) []Check {
	index := make(map[checkRun]int, len(checks))
	latest := make([]Check, 0, len(checks))
	for i := range checks {
		check := &checks[i]
		if check.Name == "" {
			latest = append(latest, *check)
			continue
		}
		run := checkRun{name: check.Name, appID: check.AppID}
		position, seen := index[run]
		if !seen {
			index[run] = len(latest)
			latest = append(latest, *check)
			continue
		}
		if supersedes(*check, latest[position]) {
			latest[position] = *check
		}
	}
	return latest
}

func supersedes(check, current Check) bool {
	if check.Attempt != current.Attempt {
		return check.Attempt > current.Attempt
	}
	return severity(checkState(check)) > severity(checkState(current))
}

const (
	severityPassed = iota
	severityPending
	severityActionRequired
	severityFailed
)

func severity(state contracts.ChecksState) int {
	switch state {
	case contracts.ChecksFailed:
		return severityFailed
	case contracts.ChecksActionRequired:
		return severityActionRequired
	case contracts.ChecksPending:
		return severityPending
	case contracts.ChecksUnknown, contracts.ChecksNone, contracts.ChecksPassed:
	}
	return severityPassed
}

func rankChecks(checks []Check) contracts.ChecksState {
	summary := contracts.ChecksPassed
	for i := range checks {
		switch checkState(checks[i]) {
		case contracts.ChecksFailed:
			return contracts.ChecksFailed
		case contracts.ChecksActionRequired:
			summary = contracts.ChecksActionRequired
		case contracts.ChecksPending:
			if summary != contracts.ChecksActionRequired {
				summary = contracts.ChecksPending
			}
		case contracts.ChecksUnknown, contracts.ChecksNone, contracts.ChecksPassed:
		}
	}
	return summary
}

func checkState(check Check) contracts.ChecksState {
	conclusion, concluded := check.Concluded()
	if !concluded {
		return contracts.ChecksPending
	}
	switch conclusion {
	case ConclusionSuccess, ConclusionNeutral, ConclusionSkipped:
		return contracts.ChecksPassed
	case ConclusionActionRequired:
		return contracts.ChecksActionRequired
	case ConclusionNone, ConclusionFailure, ConclusionCancelled, ConclusionTimedOut, ConclusionOther:
	}
	return contracts.ChecksFailed
}
