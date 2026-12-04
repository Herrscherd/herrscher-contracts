package protocol

import (
	"encoding/json"
	"fmt"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// The values of EventFrame.T on the events socket.
const (
	EventChunk             = "chunk"
	EventThinking          = "thinking"
	EventStatus            = "status"
	EventToolDone          = "tool_done"
	EventTodos             = "todos"
	EventSubagent          = "subagent"
	EventReset             = "reset"
	EventReply             = "reply"
	EventAbandoned         = "abandoned"
	EventClosed            = "closed"
	EventNotice            = "notice"
	EventBackendNotice     = "backend_notice"
	EventInput             = "input"
	EventHuman             = "human"
	EventPaused            = "paused"
	EventInterrupt         = "interrupt"
	EventPick              = "pick"
	EventLanguage          = "language"
	EventMenu              = "menu"
	EventApproval          = "approval"
	EventApprovalRisk      = "approval_risk"
	EventApprovalSubject   = "approval_subject"
	EventApprovalAsk       = "approval_ask"
	EventApprovalAnswer    = "approval_answer"
	EventCompactNow        = "compact_now"
	EventCompactionStarted = "compaction_started"
	EventCompactionDone    = "compaction_done"
	EventCompactionFailed  = "compaction_failed"
	EventOutboundFiles     = "outbound_files"
	EventGap               = "gap"
	EventCaughtUp          = "caught_up"
)

// The values of the value of a gap, caught_up or closed event.
const (
	GapExpired      = "expired"
	GapDropped      = "dropped"
	CaughtUpIdle    = "idle"
	CaughtUpRunning = "running"
	CaughtUpEmpty   = "empty"
	ClosedRenamed   = "renamed"
)

// The reasons a compaction failed that carry no notice code. They travel in CompactionFailure.Reason.
const (
	CompactReasonBridgeGone             = "bridge_gone"
	CompactReasonNoCompactorFactory     = "no_compactor_factory"
	CompactReasonNilCompactor           = "nil_compactor"
	CompactReasonNoCompactorPlugin      = "no_compactor_plugin"
	CompactReasonNoHistoryPort          = "no_history_port"
	CompactReasonHistoryTimeout         = "history_timeout"
	CompactReasonCompactionTimeout      = "compaction_timeout"
	CompactReasonTurnQueueFull          = "turn_queue_full"
	CompactReasonTurnQueueFullAfterSend = "turn_queue_full_after_send"
	CompactReasonDemuxStopped           = "demux_stopped"
	CompactReasonHistoryTooLarge        = "history_too_large"
	CompactReasonTooManyEdits           = "too_many_edits"
	CompactReasonUnknown                = "unknown"
)

// CompactionDone is the JSON carried in the value of a compaction_done event: the trigger, and the notice of a success the gateway renders itself, when there is one.
type CompactionDone struct {
	Trigger string            `json:"trigger"`
	Notice  *contracts.Notice `json:"notice,omitempty"`
}

// CompactionFailure is the JSON carried in the value of a compaction_failed event: the trigger, then either a notice or a reason.
type CompactionFailure struct {
	Trigger string            `json:"trigger"`
	Notice  *contracts.Notice `json:"notice,omitempty"`
	Reason  string            `json:"reason,omitempty"`
}

// EncodeCompactionDone returns the JSON form of done.
func EncodeCompactionDone(done CompactionDone) (string, error) {
	return encodeJSON("compaction done", done)
}

// EncodeCompactionFailure returns the JSON form of failure.
func EncodeCompactionFailure(failure CompactionFailure) (string, error) {
	return encodeJSON("compaction failure", failure)
}

func encodeJSON(what string, payload any) (string, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode %s: %w", what, err)
	}
	return string(encoded), nil
}

// EventTypes lists every value that EventFrame.T takes on the events socket, in declaration order.
var EventTypes = []string{
	EventChunk, EventThinking, EventStatus, EventToolDone, EventTodos, EventSubagent,
	EventReset, EventReply, EventAbandoned, EventClosed, EventNotice, EventBackendNotice,
	EventInput, EventHuman, EventPaused, EventInterrupt, EventPick, EventLanguage,
	EventMenu, EventApproval, EventApprovalRisk, EventApprovalSubject, EventApprovalAsk,
	EventApprovalAnswer, EventCompactNow, EventCompactionStarted, EventCompactionDone,
	EventCompactionFailed, EventOutboundFiles, EventGap, EventCaughtUp,
}
