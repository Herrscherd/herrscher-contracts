package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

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
	EventApprovalAnswered  = "approval_answered"
	EventCompactNow        = "compact_now"
	EventCompactionStarted = "compaction_started"
	EventCompactionDone    = "compaction_done"
	EventCompactionFailed  = "compaction_failed"
	EventCompact           = "compact"
	EventCompactProgress   = "compact_progress"
	EventCompactResult     = "compact_result"
	EventCompactError      = "compact_error"
	EventHistoryRead       = "history_read"
	EventHistory           = "history"
	EventHistoryPrune      = "history_prune"
	EventHistoryPruned     = "history_pruned"
	EventHistoryError      = "history_error"
	EventOutboundFiles     = "outbound_files"
	EventGap               = "gap"
	EventCaughtUp          = "caught_up"
	EventError             = "error"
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

// EventErrorCode is the stable name of a failure on the events socket, the value of an error event. The set grows only by addition, and reading a code refuses any other text.
type EventErrorCode string

// ErrorMalformedCursor is the value of an error event that answers a cursor line the daemon cannot read.
const ErrorMalformedCursor EventErrorCode = "malformed_cursor"

// EventErrorCodes lists every code of the events socket this version defines, in declaration order.
func EventErrorCodes() []EventErrorCode {
	return []EventErrorCode{ErrorMalformedCursor}
}

// ParseEventErrorCode reads a code of the events socket from its text form. Any other text, the empty string included, returns an error matching [ErrInvalidErrorCode].
func ParseEventErrorCode(text string) (EventErrorCode, error) {
	return parseSocketCode(text, "events", EventErrorCodes())
}

// MarshalText writes the code. A value that names no code of the events socket returns an error matching [ErrInvalidErrorCode].
func (c EventErrorCode) MarshalText() ([]byte, error) {
	return marshalSocketCode(c, ParseEventErrorCode)
}

// UnmarshalText reads the code. Text that names no code of the events socket returns an error matching [ErrInvalidErrorCode], which never echoes the text received.
func (c *EventErrorCode) UnmarshalText(text []byte) error {
	code, err := ParseEventErrorCode(string(text))
	if err != nil {
		return err
	}
	*c = code
	return nil
}

// CompactErrorNoCompactor is the value of a compact_error event from a backend that implements no compaction.
const CompactErrorNoCompactor = "no_compactor"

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

// CompactReasons lists every compaction failure reason this version defines.
func CompactReasons() []string {
	return []string{
		CompactReasonBridgeGone, CompactReasonNoCompactorFactory, CompactReasonNilCompactor,
		CompactReasonNoCompactorPlugin, CompactReasonNoHistoryPort, CompactReasonHistoryTimeout,
		CompactReasonCompactionTimeout, CompactReasonTurnQueueFull, CompactReasonTurnQueueFullAfterSend,
		CompactReasonDemuxStopped, CompactReasonHistoryTooLarge, CompactReasonTooManyEdits,
		CompactReasonUnknown,
	}
}

// The failure codes of a history_error event, in its value.
const (
	HistoryFailureNoEditor    = "no_history_editor"
	HistoryFailureInvalidEdit = "invalid_edit"
	HistoryFailureUnknownCall = "unknown_call"
	HistoryFailureTooLarge    = "history_too_large"
	HistoryFailureOther       = "other"
)

// HistoryFailures lists every history failure code this version defines.
func HistoryFailures() []string {
	return []string{
		HistoryFailureNoEditor, HistoryFailureInvalidEdit, HistoryFailureUnknownCall,
		HistoryFailureTooLarge, HistoryFailureOther,
	}
}

// CompactionDone is the JSON carried in the value of a compaction_done event: the trigger, and the notice of a success the gateway renders itself, when there is one.
type CompactionDone struct {
	Trigger contracts.CompactTrigger `json:"trigger"`
	Notice  *contracts.Notice        `json:"notice,omitempty"`
}

// CompactionFailure is the JSON carried in the value of a compaction_failed event: the trigger, then either a notice or a reason.
type CompactionFailure struct {
	Trigger contracts.CompactTrigger `json:"trigger"`
	Notice  *contracts.Notice        `json:"notice,omitempty"`
	Reason  string                   `json:"reason,omitempty"`
}

// UnmarshalJSON reads the failure. A reason is read into the closed set of [CompactReasons]: a reason this version does not define, the empty one included, is read as [CompactReasonUnknown], so a newer daemon's failure still shows as a failure. A failure with no reason keeps an empty Reason.
func (f *CompactionFailure) UnmarshalJSON(data []byte) error {
	type wire CompactionFailure
	var decoded struct {
		wire

		Reason *string `json:"reason,omitempty"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*f = CompactionFailure(decoded.wire)
	if decoded.Reason != nil {
		f.Reason = readCompactReason(*decoded.Reason)
	}
	return nil
}

func readCompactReason(text string) string {
	if slices.Contains(CompactReasons(), text) {
		return text
	}
	return CompactReasonUnknown
}

// CompactResult is the JSON carried in the value of a compact_result event: the notice of a finished compaction and the stats of its stages, each present when the backend reported it.
type CompactResult struct {
	Notice *contracts.Notice       `json:"notice,omitempty"`
	Stats  *contracts.CompactStats `json:"stats,omitempty"`
}

// HistoryOutcome is the JSON carried in the value of a history_pruned event: how many calls an edit changed, and the size of the history before and after.
type HistoryOutcome struct {
	Edited      int `json:"edited"`
	CharsBefore int `json:"chars_before"`
	CharsAfter  int `json:"chars_after"`
}

// OutboundFile names one file a turn produced for a gateway to send. The daemon never sends its path.
type OutboundFile struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type,omitempty"`
}

// OutboundFrame is the JSON carried in the value of an outbound_files event: the files a turn produced, and the names of the files the daemon refused.
type OutboundFrame struct {
	Files   []OutboundFile `json:"files,omitempty"`
	Refused []string       `json:"refused,omitempty"`
}

// MenuOption is one choice of a menu.
type MenuOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// MenuPayload is the JSON carried in the value of a menu event: the prompt, and the choices the TUI draws.
type MenuPayload struct {
	Prompt  string       `json:"prompt"`
	Options []MenuOption `json:"options"`
}

// MarshalJSON writes the payload with its options as an array, empty when nil, so the wire never carries null where the schema names an array.
func (p MenuPayload) MarshalJSON() ([]byte, error) {
	type wire MenuPayload
	out := wire(p)
	if out.Options == nil {
		out.Options = []MenuOption{}
	}
	return json.Marshal(out)
}

// The outcomes of an approval, in the text of an approval_answered event: the verdict of the asker, or the reason no verdict came.
const (
	ApprovalOutcomeAllow   = "allow"
	ApprovalOutcomeDeny    = "deny"
	ApprovalOutcomeExpired = "expired"
	ApprovalOutcomeEnded   = "ended"
)

// ApprovalOutcomes lists every outcome an approval_answered event can carry, in declaration order.
func ApprovalOutcomes() []string {
	return []string{ApprovalOutcomeAllow, ApprovalOutcomeDeny, ApprovalOutcomeExpired, ApprovalOutcomeEnded}
}

// ErrInvalidApprovalOutcome is returned for text that names no approval outcome. Match it with errors.Is.
var ErrInvalidApprovalOutcome = errors.New("unknown approval outcome")

// ParseApprovalOutcome reads the text of an approval_answered event as one of [ApprovalOutcomes]. Any other text, the empty string included, returns an error matching [ErrInvalidApprovalOutcome].
func ParseApprovalOutcome(text string) (string, error) {
	if slices.Contains(ApprovalOutcomes(), text) {
		return text, nil
	}
	return "", ErrInvalidApprovalOutcome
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
func EventTypes() []string {
	return []string{
		EventChunk, EventThinking, EventStatus, EventToolDone, EventTodos, EventSubagent,
		EventReset, EventReply, EventAbandoned, EventClosed, EventNotice, EventBackendNotice,
		EventInput, EventHuman, EventPaused, EventInterrupt, EventPick, EventLanguage,
		EventMenu, EventApproval, EventApprovalRisk, EventApprovalSubject,
		EventApprovalAnswered, EventCompactionStarted, EventCompactionDone, EventCompactionFailed,
		EventOutboundFiles, EventGap, EventCaughtUp, EventError,
	}
}

// BridgeEventTypes lists the event types that travel between the daemon and its bridge and never reach the events socket: the history and compaction exchanges a session answers from inside the daemon, and the approval asks the bridge relays to the approval socket. In declaration order.
func BridgeEventTypes() []string {
	return []string{
		EventCompactNow, EventCompact, EventCompactProgress, EventCompactResult, EventCompactError,
		EventHistoryRead, EventHistory, EventHistoryPrune, EventHistoryPruned, EventHistoryError,
		EventApprovalAsk,
	}
}
