package contracts

import (
	"errors"
	"fmt"
	"slices"
)

// ClosedReason says why a closed event was sent: the session was renamed, which the Text of the event names.
type ClosedReason string

// ClosedRenamed is the reason of a closed event for a session that was renamed.
const ClosedRenamed ClosedReason = "renamed"

// GapReason says why the events between two cursors are missing from a stream.
type GapReason string

// The reasons of a gap event.
const (
	GapExpired GapReason = "expired"
	GapDropped GapReason = "dropped"
)

// CaughtUpState says what a session was doing when a stream caught up with it.
type CaughtUpState string

// The states of a caught_up event.
const (
	CaughtUpIdle    CaughtUpState = "idle"
	CaughtUpRunning CaughtUpState = "running"
	CaughtUpEmpty   CaughtUpState = "empty"
)

// ApprovalOutcome is the outcome an approval_answered event carries: the verdict of the asker, the reason no verdict came, or the scope an access question was answered with.
type ApprovalOutcome string

// The outcomes of an approval_answered event, in declaration order.
const (
	ApprovalOutcomeAllow   ApprovalOutcome = "allow"
	ApprovalOutcomeDeny    ApprovalOutcome = "deny"
	ApprovalOutcomeExpired ApprovalOutcome = "expired"
	ApprovalOutcomeEnded   ApprovalOutcome = "ended"
	ApprovalOutcomeOnce    ApprovalOutcome = "once"
	ApprovalOutcomeAlways  ApprovalOutcome = "always"
)

// ApprovalOutcomes lists every outcome an approval_answered event can carry, in declaration order.
func ApprovalOutcomes() []ApprovalOutcome {
	return []ApprovalOutcome{ApprovalOutcomeAllow, ApprovalOutcomeDeny, ApprovalOutcomeExpired, ApprovalOutcomeEnded, ApprovalOutcomeOnce, ApprovalOutcomeAlways}
}

// ApprovalRisk is the level of harm an approval_risk event attributes to a request, from the least to the most harmful.
type ApprovalRisk string

// The levels of risk of an approval_risk event, from the least to the most harmful.
const (
	ApprovalRiskLow    ApprovalRisk = "low"
	ApprovalRiskMedium ApprovalRisk = "medium"
	ApprovalRiskHigh   ApprovalRisk = "high"
)

// ApprovalRisks lists every risk level an approval_risk event can carry, in declaration order.
func ApprovalRisks() []ApprovalRisk {
	return []ApprovalRisk{ApprovalRiskLow, ApprovalRiskMedium, ApprovalRiskHigh}
}

// CompactReason says why a compaction failed when no notice names the failure.
type CompactReason string

// The reasons a compaction failed that carry no notice code.
const (
	CompactReasonBridgeGone             CompactReason = "bridge_gone"
	CompactReasonNoCompactorFactory     CompactReason = "no_compactor_factory"
	CompactReasonNilCompactor           CompactReason = "nil_compactor"
	CompactReasonNoCompactorPlugin      CompactReason = "no_compactor_plugin"
	CompactReasonNoHistoryPort          CompactReason = "no_history_port"
	CompactReasonHistoryTimeout         CompactReason = "history_timeout"
	CompactReasonCompactionTimeout      CompactReason = "compaction_timeout"
	CompactReasonTurnQueueFull          CompactReason = "turn_queue_full"
	CompactReasonTurnQueueFullAfterSend CompactReason = "turn_queue_full_after_send"
	CompactReasonDemuxStopped           CompactReason = "demux_stopped"
	CompactReasonHistoryTooLarge        CompactReason = "history_too_large"
	CompactReasonTooManyEdits           CompactReason = "too_many_edits"
	CompactReasonUnknown                CompactReason = "unknown"
)

// CompactReasons lists every compaction failure reason this version defines.
func CompactReasons() []CompactReason {
	return []CompactReason{
		CompactReasonBridgeGone, CompactReasonNoCompactorFactory, CompactReasonNilCompactor,
		CompactReasonNoCompactorPlugin, CompactReasonNoHistoryPort, CompactReasonHistoryTimeout,
		CompactReasonCompactionTimeout, CompactReasonTurnQueueFull, CompactReasonTurnQueueFullAfterSend,
		CompactReasonDemuxStopped, CompactReasonHistoryTooLarge, CompactReasonTooManyEdits,
		CompactReasonUnknown,
	}
}

// CompactErrorNoCompactor is the value of a compact_error event from a backend that implements no compaction.
const CompactErrorNoCompactor = "no_compactor"

// HistoryFailure is the cause a history_error event names in its value.
type HistoryFailure string

// The failure causes of a history_error event.
const (
	HistoryFailureNoEditor    HistoryFailure = "no_history_editor"
	HistoryFailureInvalidEdit HistoryFailure = "invalid_edit"
	HistoryFailureUnknownCall HistoryFailure = "unknown_call"
	HistoryFailureTooLarge    HistoryFailure = "history_too_large"
	HistoryFailureOther       HistoryFailure = "other"
)

// HistoryFailures lists every history failure cause this version defines.
func HistoryFailures() []HistoryFailure {
	return []HistoryFailure{
		HistoryFailureNoEditor, HistoryFailureInvalidEdit, HistoryFailureUnknownCall,
		HistoryFailureTooLarge, HistoryFailureOther,
	}
}

// EventErrorCode is the stable name of a failure on the events socket, the value of an error event.
type EventErrorCode string

// ErrorMalformedCursor is the value of an error event that answers a cursor line the daemon cannot read.
const ErrorMalformedCursor EventErrorCode = "malformed_cursor"

// EventErrorCodes lists every code of the events socket this version defines, in declaration order.
func EventErrorCodes() []EventErrorCode {
	return []EventErrorCode{ErrorMalformedCursor}
}

// ErrInvalidEventVocabulary is returned for text that names no member of a closed event vocabulary.
var ErrInvalidEventVocabulary = errors.New("invalid event vocabulary")

func parseMember[Member ~string](text, what string, members []Member) (Member, error) {
	if slices.Contains(members, Member(text)) {
		return Member(text), nil
	}
	return "", fmt.Errorf("%w: %s %q", ErrInvalidEventVocabulary, what, text)
}

// ParseApprovalOutcome reads the outcome of an approval_answered event from its text form.
func ParseApprovalOutcome(text string) (ApprovalOutcome, error) {
	return parseMember(text, "approval outcome", ApprovalOutcomes())
}

// ParseApprovalRisk reads the risk level of an approval_risk event from its text form.
func ParseApprovalRisk(text string) (ApprovalRisk, error) {
	return parseMember(text, "approval risk", ApprovalRisks())
}

func parseClosedReason(text string) (ClosedReason, error) {
	if text == "" {
		return "", nil
	}
	return parseMember(text, "closed reason", []ClosedReason{ClosedRenamed})
}

func parseOptionalCompactReason(text string) (CompactReason, error) {
	if text == "" {
		return "", nil
	}
	return parseMember(text, "compact reason", CompactReasons())
}

// ParseGapReason reads the reason of a gap event from its text form.
func ParseGapReason(text string) (GapReason, error) {
	return parseMember(text, "gap reason", []GapReason{GapExpired, GapDropped})
}

// ParseCaughtUpState reads the state of a caught_up event from its text form.
func ParseCaughtUpState(text string) (CaughtUpState, error) {
	return parseMember(text, "caught up state", []CaughtUpState{CaughtUpIdle, CaughtUpRunning, CaughtUpEmpty})
}

// ParseHistoryFailure reads the cause of a history_error event from its text form.
func ParseHistoryFailure(text string) (HistoryFailure, error) {
	return parseMember(text, "history failure", HistoryFailures())
}

// ParseCompactReason reads the reason of a compaction failure from its text form; text that names no reason reads as CompactReasonUnknown.
func ParseCompactReason(text string) CompactReason {
	reason, err := parseMember(text, "compact reason", CompactReasons())
	if err != nil {
		return CompactReasonUnknown
	}
	return reason
}

// ParseEventErrorCode reads the code of an error event from its text form.
func ParseEventErrorCode(text string) (EventErrorCode, error) {
	return parseMember(text, "event error code", EventErrorCodes())
}

// MarshalText writes the code.
func (c EventErrorCode) MarshalText() ([]byte, error) {
	if _, err := ParseEventErrorCode(string(c)); err != nil {
		return nil, err
	}
	return []byte(c), nil
}

// UnmarshalText reads the code.
func (c *EventErrorCode) UnmarshalText(text []byte) error {
	code, err := ParseEventErrorCode(string(text))
	if err != nil {
		return err
	}
	*c = code
	return nil
}
