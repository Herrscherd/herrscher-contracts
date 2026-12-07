package contracts

import "errors"

// TurnOutcome says how a turn ended when it did not complete: a failed backend or an interrupted turn.
type TurnOutcome string

// The outcomes a terminal reply can carry besides a completed turn.
const (
	TurnFailed      TurnOutcome = "failed"
	TurnInterrupted TurnOutcome = "interrupted"
)

// ErrUnknownTurnOutcome is returned for text, or a value, that names no turn outcome.
var ErrUnknownTurnOutcome = errors.New("unknown turn outcome")

// ParseTurnOutcome reads an outcome from its text form.
func ParseTurnOutcome(text string) (TurnOutcome, error) {
	if outcome, ok := knownTurnOutcome(text); ok {
		return outcome, nil
	}
	return "", ErrUnknownTurnOutcome
}

func knownTurnOutcome(text string) (TurnOutcome, bool) {
	switch outcome := TurnOutcome(text); outcome {
	case "", TurnFailed, TurnInterrupted:
		return outcome, true
	}
	return "", false
}

// MarshalText writes the text form of the outcome.
func (o TurnOutcome) MarshalText() ([]byte, error) {
	if _, ok := knownTurnOutcome(string(o)); !ok {
		return nil, ErrUnknownTurnOutcome
	}
	return []byte(o), nil
}

// UnmarshalText reads the text form of an outcome, as [ParseTurnOutcome] does.
func (o *TurnOutcome) UnmarshalText(text []byte) error {
	parsed, err := ParseTurnOutcome(string(text))
	if err != nil {
		return err
	}
	*o = parsed
	return nil
}
