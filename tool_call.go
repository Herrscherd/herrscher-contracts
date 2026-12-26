package contracts

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

// ToolCall is one transition of a tool call a backend follows through a turn. Detail is a short label for a person, and Command is the whole command line a shell call runs, both given when the call starts. Command can hold secrets and has no size limit of its own: the host masks and bounds it before it shows or keeps it.
type ToolCall struct {
	ID      string        `json:"id"`
	Tool    string        `json:"tool"`
	Detail  string        `json:"detail,omitempty"`
	Skill   string        `json:"skill,omitempty"`
	Command string        `json:"command,omitempty"`
	State   ToolCallState `json:"state"`
	At      time.Time     `json:"at,omitzero"`
	Error   string        `json:"error,omitempty"`

	OutputBytes *int `json:"output_bytes,omitempty"`

	Added   *int     `json:"added,omitempty"`
	Removed *int     `json:"removed,omitempty"`
	Paths   []string `json:"paths,omitempty"`
	Results *int     `json:"results,omitempty"`
	Files   *int     `json:"files,omitempty"`
	Lines   *int     `json:"lines,omitempty"`
}

// ErrInvalidToolCall is returned for every refusal of a tool call.
var ErrInvalidToolCall = errors.New("invalid tool call")

// Validate reports whether the call is well formed: an ID, a Tool and a known State are required, Error is allowed only on a failed call, Detail and Command are refused on a finished call, Skill is refused on a finished call and when it is blank or has a control character, OutputBytes is refused when negative or on a call that has not finished, and a measure is refused when negative.
func (c ToolCall) Validate() error {
	switch {
	case c.ID == "":
		return fmt.Errorf("%w: empty id", ErrInvalidToolCall)
	case c.Tool == "":
		return fmt.Errorf("%w: empty tool", ErrInvalidToolCall)
	case c.State == 0:
		return fmt.Errorf("%w: state is missing", ErrInvalidToolCall)
	case !c.State.isKnown():
		return fmt.Errorf("%w: state is not a known state", ErrInvalidToolCall)
	case c.Error != "" && c.State != ToolCallFailed:
		return fmt.Errorf("%w: error on a %v call", ErrInvalidToolCall, c.State)
	case c.Detail != "" && c.State.Finished():
		return fmt.Errorf("%w: detail on a %v call", ErrInvalidToolCall, c.State)
	case c.Command != "" && c.State.Finished():
		return fmt.Errorf("%w: command on a %v call", ErrInvalidToolCall, c.State)
	case c.Skill != "" && c.State.Finished():
		return fmt.Errorf("%w: skill on a %v call", ErrInvalidToolCall, c.State)
	case c.Skill != "" && !isSkillName(c.Skill):
		return fmt.Errorf("%w: skill is blank or has a control character", ErrInvalidToolCall)
	case c.OutputBytes != nil && *c.OutputBytes < 0:
		return fmt.Errorf("%w: negative output size", ErrInvalidToolCall)
	case c.OutputBytes != nil && !c.State.Finished():
		return fmt.Errorf("%w: output size on a %v call", ErrInvalidToolCall, c.State)
	case c.hasNegativeMeasure():
		return fmt.Errorf("%w: negative measure", ErrInvalidToolCall)
	case c.hasSecondsOffset():
		return fmt.Errorf("%w: at has an offset with seconds", ErrInvalidToolCall)
	case c.hasYearOutOfRange():
		return fmt.Errorf("%w: at has a year outside 0 to 9999", ErrInvalidToolCall)
	}
	return nil
}

func isSkillName(name string) bool {
	return strings.TrimSpace(name) != "" && strings.IndexFunc(name, unicode.IsControl) < 0
}

func (c ToolCall) hasNegativeMeasure() bool {
	for _, measure := range []*int{c.Added, c.Removed, c.Results, c.Files, c.Lines} {
		if measure != nil && *measure < 0 {
			return true
		}
	}
	return false
}

func (c ToolCall) hasSecondsOffset() bool {
	if c.At.IsZero() {
		return false
	}
	_, offset := c.At.Zone()
	return offset%60 != 0
}

func (c ToolCall) hasYearOutOfRange() bool {
	year := c.At.Year()
	return year < 0 || year > 9999
}

// MarshalJSON writes the call as its wire form, refusing it unless [ToolCall.Validate] accepts it.
func (c ToolCall) MarshalJSON() ([]byte, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(toolCallWire(c))
}

// UnmarshalJSON decodes a call and refuses it unless [ToolCall.Validate] accepts it.
func (c *ToolCall) UnmarshalJSON(data []byte) error {
	var decoded toolCallInput
	if err := json.Unmarshal(data, &decoded); err != nil {
		if _, ok := errors.AsType[*json.SyntaxError](err); ok {
			return err
		}
		if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			return nameWrongJSONType(
				err, ErrInvalidToolCall, "tool_call", toolCallWireFields(),
			)
		}
		return fmt.Errorf("%w: %w", ErrInvalidToolCall, err)
	}
	parsed := ToolCall(decoded.toolCallWire)
	if decoded.At != nil {
		receivedAt, err := time.Parse(time.RFC3339Nano, *decoded.At)
		if err != nil {
			return fmt.Errorf("%w: at is not an RFC 3339 time", ErrInvalidToolCall)
		}
		parsed.At = receivedAt
	}
	if err := parsed.Validate(); err != nil {
		return err
	}
	*c = parsed
	return nil
}

func toolCallWireFields() []string {
	return []string{"id", "tool", "detail", "skill", "command", "state", "error", "output_bytes", "at", "added", "removed", "paths", "results", "files", "lines"}
}

type toolCallWire ToolCall

type toolCallInput struct {
	toolCallWire

	At *string `json:"at"`
}

// ToolCallState says where a tool call stands.
type ToolCallState int

const (
	// ToolCallStarted is a call the backend has begun and whose result has not come back.
	ToolCallStarted ToolCallState = iota + 1
	// ToolCallSucceeded is a call whose result came back without an error.
	ToolCallSucceeded
	// ToolCallFailed is a call whose result came back as an error.
	ToolCallFailed
)

// ToolCallStates lists every state, in declaration order.
func ToolCallStates() []ToolCallState {
	return []ToolCallState{ToolCallStarted, ToolCallSucceeded, ToolCallFailed}
}

// String renders the state as its text form, the one [ParseToolCallState] reads back.
func (s ToolCallState) String() string {
	switch s {
	case ToolCallStarted:
		return "started"
	case ToolCallSucceeded:
		return "succeeded"
	case ToolCallFailed:
		return "failed"
	}
	return fmt.Sprintf("ToolCallState(%d)", int(s))
}

func (s ToolCallState) isKnown() bool {
	return s == ToolCallStarted || s == ToolCallSucceeded || s == ToolCallFailed
}

// Finished reports whether the state ends the call: true for [ToolCallSucceeded] and [ToolCallFailed], false for [ToolCallStarted] and for a value that names no state.
func (s ToolCallState) Finished() bool {
	return s == ToolCallSucceeded || s == ToolCallFailed
}

// ErrUnknownToolCallState is returned for text, or a value, that names no tool call state.
var ErrUnknownToolCallState = errors.New("unknown tool call state")

// ParseToolCallState reads a state from the text form [ToolCallState.String] writes.
func ParseToolCallState(text string) (ToolCallState, error) {
	for _, state := range ToolCallStates() {
		if state.String() == text {
			return state, nil
		}
	}
	return 0, ErrUnknownToolCallState
}

// MarshalText writes the text form of the state.
func (s ToolCallState) MarshalText() ([]byte, error) {
	if !s.isKnown() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownToolCallState, int(s))
	}
	return []byte(s.String()), nil
}

// UnmarshalText reads the text form of a state, as [ParseToolCallState] does.
func (s *ToolCallState) UnmarshalText(text []byte) error {
	parsed, err := ParseToolCallState(string(text))
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}

// ValidateToolCall reports whether the event's tool call follows the rules of its kind.
func (e BackendEvent) ValidateToolCall() error {
	if e.ToolCall == nil {
		if e.Kind == BackendKindToolDone {
			return fmt.Errorf("%w: %s without a call", ErrInvalidToolCall, BackendKindToolDone)
		}
		return nil
	}
	if err := e.ToolCall.Validate(); err != nil {
		return err
	}
	switch e.Kind {
	case BackendKindTool:
		return e.validateToolCallStart()
	case BackendKindToolDone:
		return e.validateToolCallResult()
	}
	return fmt.Errorf("%w: only %s and %s events carry a call", ErrInvalidToolCall, BackendKindTool, BackendKindToolDone)
}

func (e BackendEvent) validateToolCallStart() error {
	call := e.ToolCall
	switch {
	case call.State != ToolCallStarted:
		return fmt.Errorf("%w: %s carries a %v call", ErrInvalidToolCall, BackendKindTool, call.State)
	case e.Tool != call.Tool:
		return fmt.Errorf("%w: event tool differs from call tool", ErrInvalidToolCall)
	case e.Detail != call.Detail:
		return fmt.Errorf("%w: event detail differs from call detail", ErrInvalidToolCall)
	case !call.At.IsZero():
		return fmt.Errorf("%w: %s carries a stamped At", ErrInvalidToolCall, BackendKindTool)
	}
	return nil
}

func (e BackendEvent) validateToolCallResult() error {
	call := e.ToolCall
	switch {
	case !call.State.Finished():
		return fmt.Errorf("%w: %s carries a %v call", ErrInvalidToolCall, BackendKindToolDone, call.State)
	case e.Tool != "":
		return fmt.Errorf("%w: %s carries a tool", ErrInvalidToolCall, BackendKindToolDone)
	case e.Detail != "":
		return fmt.Errorf("%w: %s carries a detail", ErrInvalidToolCall, BackendKindToolDone)
	case !call.At.IsZero():
		return fmt.Errorf("%w: %s carries a stamped At", ErrInvalidToolCall, BackendKindToolDone)
	}
	return nil
}
