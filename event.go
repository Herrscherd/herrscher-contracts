package contracts

import (
	"errors"
	"fmt"
)

// QueueChange reports what happened to one message waiting in a session's queue. The event names the message by its value, the identifier the queue gave it, and carries no text: a gateway presents the change, the host does not.
type QueueChange struct {
	Op QueueOp `json:"op"`
}

// CoordinationEvent reports a handoff between sessions: one session delegates work to another, or reports its result back to its parent.
type CoordinationEvent struct {
	Kind          string `json:"kind"`
	SourceSession string `json:"source_session"`
	ParentSession string `json:"parent_session,omitempty"`
	TargetSession string `json:"target_session,omitempty"`
	Agent         string `json:"agent,omitempty"`
	Summary       string `json:"summary,omitempty"`
}

// Spend is what a model call cost: its money, its tokens and its per-model breakdown.
type Spend struct {
	Cost        float64
	Tokens      int
	TokensIn    int
	CacheRead   int
	CacheCreate int
	Models      []ModelUsage
}

// EventBody is the typed payload of an event: one implementation per event type, carrying only the fields that type has.
type EventBody interface {
	Type() EventType
	eventBody()
}

// Event is one message on the session bus: the envelope every event carries, and the body that says what happened.
type Event struct {
	SessionIncarnation string
	TurnID             string
	Agent              string
	AtMillis           int64
	Body               EventBody
}

// ErrInvalidEvent is returned when an event's JSON does not read as a typed event: a wrong JSON type, a number out of range, a missing body or a payload that does not decode.
var ErrInvalidEvent = errors.New("invalid event")

// ErrMissingEventBody is returned for an event whose type needs a payload the JSON does not carry.
var ErrMissingEventBody = errors.New("missing event body")

func missingBody(kind EventType, field string) error {
	return fmt.Errorf("%w: %w: %s needs %s", ErrInvalidEvent, ErrMissingEventBody, kind, field)
}

// EventSink is an optional gateway capability: a gateway that renders the live turn event stream itself (the terminal TUI does) implements it.
type EventSink interface {
	Emit(Event)
}

// RoutedEventSink is an optional gateway capability for a gateway that renders more than one conversation's live stream itself (the multi-session terminal TUI).
type RoutedEventSink interface {
	EmitTo(conv Conversation, e Event)
}
