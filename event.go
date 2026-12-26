package contracts

import (
	"encoding/json"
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

// Event is one message on the session bus.
type Event struct {
	T                  string             `json:"t"`
	Who                string             `json:"who,omitempty"`
	Origin             string             `json:"origin,omitempty"`
	From               string             `json:"from,omitempty"`
	AuthorID           string             `json:"author_id,omitempty"`
	Text               string             `json:"text,omitempty"`
	Notice             *Notice            `json:"notice,omitempty"`
	Value              string             `json:"value,omitempty"`
	Done               bool               `json:"done,omitempty"`
	Outcome            TurnOutcome        `json:"outcome,omitempty"`
	Cost               float64            `json:"cost,omitempty"`
	Tokens             int                `json:"tokens,omitempty"`
	TokensIn           int                `json:"tokens_in,omitempty"`
	CacheRead          int                `json:"cache_read,omitempty"`
	CacheCreate        int                `json:"cache_create,omitempty"`
	Models             []ModelUsage       `json:"models,omitempty"`
	Injected           []InjectedPart     `json:"injected,omitempty"`
	Resume             string             `json:"resume,omitempty"`
	Project            string             `json:"project,omitempty"`
	Attachments        []string           `json:"attachments,omitempty"`
	Turn               *TurnContext       `json:"turn,omitempty"`
	Summary            *TurnSummary       `json:"summary,omitempty"`
	SessionIncarnation string             `json:"session_incarnation,omitempty"`
	TurnID             string             `json:"turn_id,omitempty"`
	Agent              string             `json:"agent,omitempty"`
	Delegated          bool               `json:"delegated,omitempty"`
	Coordination       *CoordinationEvent `json:"coordination,omitempty"`
	Queue              *QueueChange       `json:"queue,omitempty"`
	Todos              []TodoItem         `json:"todos,omitempty"`
	Subagent           *Subagent          `json:"subagent,omitempty"`
	ToolCall           *ToolCall          `json:"tool_call,omitempty"`
	AtMillis           int64              `json:"at_ms,omitempty"`
}

// ErrInvalidEvent is returned when a field of an event's JSON has the wrong JSON type or a number out of range.
var ErrInvalidEvent = errors.New("invalid event")

type eventWire Event

// DecodeEvent decodes one event from its JSON form.
func DecodeEvent(data []byte) (Event, error) {
	var decoded eventWire
	if err := json.Unmarshal(data, &decoded); err != nil {
		if errors.Is(err, ErrInvalidQueueOp) {
			return Event{}, fmt.Errorf("%w: queue: %w", ErrInvalidEvent, ErrInvalidQueueOp)
		}
		if errors.Is(err, ErrUnknownTurnOutcome) {
			return Event{}, unknownWireOutcome(ErrInvalidEvent, "outcome")
		}
		if errors.Is(err, ErrNoticeArgs) || errors.Is(err, ErrNegativeInjectedItems) || errors.Is(err, ErrNegativeInjectedTokens) || errors.Is(err, ErrInvalidInjectedKeys) {
			return Event{}, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
		}
		if wrongPart, ok := errors.AsType[injectedPartTypeError](err); ok {
			return Event{}, fmt.Errorf("%w: %w", ErrInvalidEvent, wireTypeError(ErrInvalidInjectedPart, "injected", wrongPart.typeErr))
		}
		return Event{}, nameWrongJSONType(err, ErrInvalidEvent, "event", eventWireFields())
	}
	if decoded.Queue != nil {
		if _, err := ParseQueueOp(string(decoded.Queue.Op)); err != nil {
			return Event{}, fmt.Errorf("%w: queue: %w", ErrInvalidEvent, err)
		}
	}
	if decoded.Summary != nil && !decoded.Summary.valid() {
		return Event{}, fmt.Errorf("%w: summary", ErrInvalidEvent)
	}
	return Event(decoded), nil
}

func eventWireFields() []string {
	return []string{
		"t", "who", "origin", "from", "author_id", "text", "notice", "value", "done", "outcome", "cost", "tokens", "tokens_in",
		"cache_read", "cache_create", "models", "injected", "resume", "project",
		"attachments", "turn", "summary", "session_incarnation", "turn_id", "agent", "delegated",
		"coordination", "queue", "todos", "subagent", "tool_call", "at_ms",
	}
}

// EventSink is an optional gateway capability: a gateway that renders the live turn event stream itself (the terminal TUI does) implements it.
type EventSink interface {
	Emit(Event)
}

// RoutedEventSink is an optional gateway capability for a gateway that renders more than one conversation's live stream itself (the multi-session terminal TUI).
type RoutedEventSink interface {
	EmitTo(conv Conversation, e Event)
}
