package contracts

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// HealthState is the outcome of one health check.
type HealthState int

const (
	// HealthOK is a service that answered as expected.
	HealthOK HealthState = iota + 1
	// HealthDegraded is a service that answers, but slowly, partially or under a rate limit.
	HealthDegraded
	// HealthDown is a service that does not answer, or refuses its credentials.
	HealthDown
	// HealthOff is a service that is not set up or not logged in.
	HealthOff
	// HealthUnknown is a service whose state cannot be read, because its backend declares no way to check it.
	HealthUnknown
)

// HealthStates lists every state, in declaration order.
func HealthStates() []HealthState {
	return []HealthState{HealthOK, HealthDegraded, HealthDown, HealthOff, HealthUnknown}
}

// String renders the state as its text form, the one [ParseHealthState] reads back.
func (s HealthState) String() string {
	switch s {
	case HealthOK:
		return "ok"
	case HealthDegraded:
		return "degraded"
	case HealthDown:
		return "down"
	case HealthOff:
		return "off"
	case HealthUnknown:
		return "unknown"
	}
	return fmt.Sprintf("HealthState(%d)", int(s))
}

// ErrUnknownHealthState is returned for text, or a value, that names no health state.
var ErrUnknownHealthState = errors.New("unknown health state")

// ParseHealthState reads a state from the text form [HealthState.String] writes.
func ParseHealthState(text string) (HealthState, error) {
	for _, state := range HealthStates() {
		if state.String() == text {
			return state, nil
		}
	}
	return 0, ErrUnknownHealthState
}

// MarshalText writes the text form of the state.
func (s HealthState) MarshalText() ([]byte, error) {
	if !s.isKnown() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownHealthState, int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText reads the text form of a state, as [ParseHealthState] does.
func (s *HealthState) UnmarshalText(text []byte) error {
	parsed, err := ParseHealthState(string(text))
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}

// WorstHealth returns the most severe of states.
func WorstHealth(states ...HealthState) HealthState {
	worst := HealthOff
	for _, state := range states {
		if state.severity() > worst.severity() {
			worst = state
		}
	}
	return worst
}

func (s HealthState) isKnown() bool {
	for _, state := range HealthStates() {
		if state == s {
			return true
		}
	}
	return false
}

const (
	severityOff = iota + 1
	severityOK
	severityUnknown
	severityDegraded
	severityDown
)

func (s HealthState) severity() int {
	switch s {
	case HealthOff:
		return severityOff
	case HealthOK:
		return severityOK
	case HealthUnknown:
		return severityUnknown
	case HealthDegraded:
		return severityDegraded
	case HealthDown:
		return severityDown
	}
	return 0
}

// ProbeAccess is what the host hands a [HealthProber] or a [LimitReader]: the account to check and how far to go. Models is the catalog the host knows for the backend, and CheapestModel the argument of its cheapest model, which a deep check runs; it is empty when no price is known.
type ProbeAccess struct {
	Getenv        func(string) string
	Account       ProfileName
	Config        PluginConfig
	Models        []ModelSpec
	CheapestModel string
	Deep          bool
}

// ProbeReport is what one health check found. Version is the version of the CLI or service the probe read, as it prints it, and is empty when the probe did not read one.
type ProbeReport struct {
	State   HealthState
	Latency time.Duration
	Detail  Notice
	Remedy  Notice
	Version string
}

// HealthProber checks one service of a plugin for one account, without a live instance of the plugin.
type HealthProber func(ctx context.Context, access ProbeAccess) ProbeReport
