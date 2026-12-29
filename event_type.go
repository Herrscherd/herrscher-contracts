package contracts

import (
	"errors"
	"fmt"
	"slices"
)

// EventType names the kind of an event: the value of the t field on the events socket.
type EventType string

// The event types that reach the events socket.
const (
	EventChunk             EventType = "chunk"
	EventThinking          EventType = "thinking"
	EventStatus            EventType = "status"
	EventToolDone          EventType = "tool_done"
	EventTodos             EventType = "todos"
	EventSubagent          EventType = "subagent"
	EventReset             EventType = "reset"
	EventReply             EventType = "reply"
	EventAbandoned         EventType = "abandoned"
	EventClosed            EventType = "closed"
	EventNotice            EventType = "notice"
	EventProject           EventType = "project"
	EventBackendNotice     EventType = "backend_notice"
	EventInput             EventType = "input"
	EventHuman             EventType = "human"
	EventPaused            EventType = "paused"
	EventInterrupt         EventType = "interrupt"
	EventPick              EventType = "pick"
	EventLanguage          EventType = "language"
	EventMenu              EventType = "menu"
	EventApproval          EventType = "approval"
	EventApprovalRisk      EventType = "approval_risk"
	EventApprovalSubject   EventType = "approval_subject"
	EventApprovalAnswered  EventType = "approval_answered"
	EventCompactionStarted EventType = "compaction_started"
	EventCompactionDone    EventType = "compaction_done"
	EventCompactionFailed  EventType = "compaction_failed"
	EventOutboundFiles     EventType = "outbound_files"
	EventGap               EventType = "gap"
	EventCaughtUp          EventType = "caught_up"
	EventQueue             EventType = "queue"
	EventError             EventType = "error"
)

// The event types that travel between the daemon and its bridge and never reach the events socket.
const (
	EventCompactNow      EventType = "compact_now"
	EventCompact         EventType = "compact"
	EventCompactProgress EventType = "compact_progress"
	EventCompactResult   EventType = "compact_result"
	EventCompactError    EventType = "compact_error"
	EventHistoryRead     EventType = "history_read"
	EventHistory         EventType = "history"
	EventHistoryPrune    EventType = "history_prune"
	EventHistoryPruned   EventType = "history_pruned"
	EventHistoryError    EventType = "history_error"
	EventApprovalAsk     EventType = "approval_ask"
	EventApprovalAnswer  EventType = "approval_answer"
	EventContextProbe    EventType = "context_probe"
	EventContextSizes    EventType = "context_sizes"
	EventTurnFiles       EventType = "turn_files"
)

// ErrUnknownEventType is returned for an event type that this version does not define.
var ErrUnknownEventType = errors.New("unknown event type")

// EventTypes lists every event type that reaches the events socket, in declaration order.
func EventTypes() []EventType {
	return []EventType{
		EventChunk, EventThinking, EventStatus, EventToolDone, EventTodos, EventSubagent,
		EventReset, EventReply, EventAbandoned, EventClosed, EventNotice, EventProject, EventBackendNotice,
		EventInput, EventHuman, EventPaused, EventInterrupt, EventPick, EventLanguage,
		EventMenu, EventApproval, EventApprovalRisk, EventApprovalSubject,
		EventApprovalAnswered, EventCompactionStarted, EventCompactionDone, EventCompactionFailed,
		EventOutboundFiles, EventGap, EventCaughtUp, EventQueue, EventError,
	}
}

// BridgeEventTypes lists the event types that travel between the daemon and its bridge and never reach the events socket.
func BridgeEventTypes() []EventType {
	return []EventType{
		EventCompactNow, EventCompact, EventCompactProgress, EventCompactResult, EventCompactError,
		EventHistoryRead, EventHistory, EventHistoryPrune, EventHistoryPruned, EventHistoryError,
		EventApprovalAsk, EventApprovalAnswer, EventContextProbe, EventContextSizes, EventTurnFiles,
	}
}

// ParseEventType reads an event type from its text form, among the public and the bridge types.
func ParseEventType(text string) (EventType, error) {
	kind := EventType(text)
	if slices.Contains(EventTypes(), kind) || slices.Contains(BridgeEventTypes(), kind) {
		return kind, nil
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownEventType, text)
}
