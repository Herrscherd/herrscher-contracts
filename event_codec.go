package contracts

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

type eventWire struct {
	T                  string             `json:"t"`
	Who                string             `json:"who,omitempty"`
	Origin             string             `json:"origin,omitempty"`
	From               string             `json:"from,omitempty"`
	AuthorID           string             `json:"author_id,omitempty"`
	MessageID          string             `json:"message_id,omitempty"`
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

type eventFrameWire struct {
	eventWire

	Protocol int    `json:"protocol"`
	Session  string `json:"session"`
	Seq      uint64 `json:"seq,omitempty"`
}

// EventFrameShape is the value whose type the protocol schema reflects for an EventFrame: the JSON shape of one events socket line.
func EventFrameShape() any {
	return eventFrameWire{}
}

// EventFrame is one line the daemon writes on the events socket: an event of a session, stamped with the protocol version, that session and a seq that grows across the daemon.
type EventFrame struct {
	Event

	Protocol int
	Session  string
	Seq      uint64
}

// MarshalJSON writes the frame as one flat JSON object.
func (f EventFrame) MarshalJSON() ([]byte, error) {
	body, err := f.Event.toWire()
	if err != nil {
		return nil, err
	}
	return json.Marshal(eventFrameWire{eventWire: body, Protocol: f.Protocol, Session: f.Session, Seq: f.Seq})
}

// UnmarshalJSON reads the frame from its flat JSON object.
func (f *EventFrame) UnmarshalJSON(data []byte) error {
	var wire eventFrameWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return decodeWireError(err)
	}
	event, err := wire.eventWire.toEvent()
	if err != nil {
		return err
	}
	*f = EventFrame{Event: event, Protocol: wire.Protocol, Session: wire.Session, Seq: wire.Seq}
	return nil
}

// MarshalJSON writes the event as its flat JSON object.
func (e Event) MarshalJSON() ([]byte, error) {
	body, err := e.toWire()
	if err != nil {
		return nil, err
	}
	return json.Marshal(body)
}

// UnmarshalJSON reads the event from its flat JSON object.
func (e *Event) UnmarshalJSON(data []byte) error {
	var wire eventWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	event, err := wire.toEvent()
	if err != nil {
		return err
	}
	*e = event
	return nil
}

// DecodeEvent decodes one event from its JSON form.
func DecodeEvent(data []byte) (Event, error) {
	var wire eventWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return Event{}, decodeWireError(err)
	}
	return wire.toEvent()
}

func decodeWireError(err error) error {
	if errors.Is(err, ErrInvalidQueueOp) {
		return fmt.Errorf("%w: queue: %w", ErrInvalidEvent, ErrInvalidQueueOp)
	}
	if errors.Is(err, ErrUnknownTurnOutcome) {
		return unknownWireOutcome(ErrInvalidEvent, "outcome")
	}
	if errors.Is(err, ErrNoticeArgs) || errors.Is(err, ErrNegativeInjectedItems) || errors.Is(err, ErrNegativeInjectedTokens) || errors.Is(err, ErrInvalidInjectedKeys) {
		return fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}
	if wrongPart, ok := errors.AsType[injectedPartTypeError](err); ok {
		return fmt.Errorf("%w: %w", ErrInvalidEvent, wireTypeError(ErrInvalidInjectedPart, "injected", wrongPart.typeErr))
	}
	return nameWrongJSONType(err, ErrInvalidEvent, "event", eventWireFields())
}

func eventWireFields() []string {
	return []string{
		"t", "who", "origin", "from", "author_id", "message_id", "text", "notice", "value", "done", "outcome", "cost", "tokens", "tokens_in",
		"cache_read", "cache_create", "models", "injected", "resume", "project",
		"attachments", "turn", "summary", "session_incarnation", "turn_id", "agent", "delegated",
		"coordination", "queue", "todos", "subagent", "tool_call", "at_ms",
	}
}

func (e Event) toWire() (eventWire, error) {
	wire := eventWire{
		SessionIncarnation: e.SessionIncarnation,
		TurnID:             e.TurnID,
		Agent:              e.Agent,
		AtMillis:           e.AtMillis,
	}
	if e.Body == nil {
		return wire, fmt.Errorf("%w: %w", ErrInvalidEvent, ErrMissingEventBody)
	}
	wire.T = string(e.Body.Type())
	return wire, wire.writeBody(e.Body)
}

func (w *eventWire) writeBody(body EventBody) error {
	switch b := body.(type) {
	case ChunkEvent:
		w.Text = b.Text
		w.setSpend(b.Spend)
	case ThinkingEvent:
		w.Text = b.Text
		w.setSpend(b.Spend)
	case StatusTextEvent:
		w.Text = b.Text
	case StatusNoticeEvent:
		w.Notice = b.Notice
	case StatusToolEvent:
		w.Text = b.Text
		w.ToolCall = b.ToolCall
		w.setSpend(b.Spend)
	case StatusCoordinationEvent:
		w.Coordination = b.Coordination
	case ToolDoneEvent:
		w.ToolCall = b.ToolCall
		w.setSpend(b.Spend)
	case TodosEvent:
		w.Todos = b.Todos
	case SubagentEvent:
		w.Subagent = b.Subagent
	case ResetEvent, InterruptEvent, CompactNowEvent:
	case ReplyEvent:
		w.Text = b.Text
		w.Outcome = b.Outcome
		w.setSpend(b.Spend)
		w.Injected = b.Injected
		w.Resume = b.Resume
		w.Project = b.Project
		w.Summary = b.Summary
		w.Done = true
	case AbandonedEvent:
		w.Who = b.Who
		w.Text = b.Text
		w.MessageID = b.MessageID
	case ClosedEvent:
		w.Value = string(b.Reason)
		w.Text = b.Text
	case NoticeEvent:
		w.Notice = b.Notice
	case ProjectEvent:
		w.Project = b.Project
		w.Notice = b.Notice
	case BackendNoticeEvent:
		w.Value = strconv.Itoa(b.Code)
	case InputEvent:
		w.Who = b.Who
		w.Origin = b.Origin
		w.From = b.From
		w.AuthorID = b.AuthorID
		w.Text = b.Text
		w.Attachments = b.Attachments
		w.Turn = b.Turn
		w.Delegated = b.Delegated
	case HumanEvent:
		w.Who = b.Who
		w.Origin = b.Origin
		w.From = b.From
		w.AuthorID = b.AuthorID
		w.Text = b.Text
		w.Delegated = b.Delegated
		w.MessageID = b.MessageID
	case PausedEvent:
		w.Text = b.Reason
	case PickEvent:
		w.Value = b.Choice
	case LanguageEvent:
		w.Value = b.Language
	case MenuEvent:
		return w.setJSONValue(b.Menu)
	case ApprovalEvent:
		w.Value = b.ID
		w.Text = b.Deadline
	case ApprovalRiskEvent:
		w.Value = b.ID
		w.Text = string(b.Risk)
	case ApprovalSubjectEvent:
		w.Value = b.ID
		w.Text = b.Subject
	case ApprovalAnsweredEvent:
		w.Value = b.ID
		w.Text = string(b.Outcome)
	case CompactionStartedEvent:
		w.Value = b.Trigger.String()
		w.Tokens = b.Tokens
	case CompactionDoneEvent:
		w.Tokens = b.TokensAfter
		return w.setJSONValue(CompactionDone{Trigger: b.Trigger, Notice: b.Notice})
	case CompactionFailedEvent:
		return w.setJSONValue(CompactionFailure{Trigger: b.Trigger, Notice: b.Notice, Reason: b.Reason})
	case OutboundFilesEvent:
		return w.setJSONValue(OutboundFrame{Files: b.Files, Refused: b.Refused})
	case GapEvent:
		w.Value = string(b.Reason)
	case CaughtUpEvent:
		w.Value = string(b.State)
	case QueueEvent:
		w.Value = b.MessageID
		w.Queue = &QueueChange{Op: b.Op}
	case ErrorEvent:
		w.Value = string(b.Code)
	case CompactEvent:
		w.Who = b.CallID
		w.Text = b.Instruction
		w.Value = b.Trigger.String()
		w.Done = b.UsageMeasured
		w.Tokens = b.TokensUsed
		w.TokensIn = b.TokenLimit
	case CompactProgressEvent:
		w.Text = b.Line
	case CompactResultEvent:
		w.Text = b.Note
		w.Value = b.Encoded
		w.Done = b.TokensMeasured
		w.Tokens = b.TokensAfter
	case CompactErrorEvent:
		w.Text = b.Text
		if b.NoCompactor {
			w.Value = CompactErrorNoCompactor
		}
	case HistoryReadEvent:
		w.Who = b.CallID
	case HistoryEvent:
		w.Text = b.Text
		w.Done = b.Done
	case HistoryPruneEvent:
		w.Who = b.CallID
		w.Text = b.Text
	case HistoryPrunedEvent:
		w.Text = b.Text
	case HistoryErrorEvent:
		w.Text = b.Text
		w.Value = string(b.Failure)
	case ApprovalAskEvent:
		return w.setJSONValue(b.Request)
	case ApprovalAnswerEvent:
		return w.setJSONValue(b.Answer)
	case ContextProbeEvent:
		w.Who = b.CallID
	case ContextSizesEvent:
		w.Who = b.CallID
		w.Injected = b.Injected
	default:
		return fmt.Errorf("%w: %w: %T", ErrInvalidEvent, ErrUnknownEventType, body)
	}
	return nil
}

func (w *eventWire) setSpend(spend Spend) {
	w.Cost = spend.Cost
	w.Tokens = spend.Tokens
	w.TokensIn = spend.TokensIn
	w.CacheRead = spend.CacheRead
	w.CacheCreate = spend.CacheCreate
	w.Models = spend.Models
}

func (w eventWire) spend() Spend {
	return Spend{
		Cost:        w.Cost,
		Tokens:      w.Tokens,
		TokensIn:    w.TokensIn,
		CacheRead:   w.CacheRead,
		CacheCreate: w.CacheCreate,
		Models:      w.Models,
	}
}

func (w *eventWire) setJSONValue(payload any) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("%w: encode %s: %w", ErrInvalidEvent, w.T, err)
	}
	w.Value = string(encoded)
	return nil
}

func (w eventWire) toEvent() (Event, error) {
	kind, err := ParseEventType(w.T)
	if err != nil {
		return Event{}, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}
	if w.Queue != nil {
		if _, err := ParseQueueOp(string(w.Queue.Op)); err != nil {
			return Event{}, fmt.Errorf("%w: queue: %w", ErrInvalidEvent, err)
		}
	}
	if w.Summary != nil && !w.Summary.valid() {
		return Event{}, fmt.Errorf("%w: summary", ErrInvalidEvent)
	}
	body, err := w.readBody(kind)
	if err != nil {
		return Event{}, err
	}
	return Event{
		SessionIncarnation: w.SessionIncarnation,
		TurnID:             w.TurnID,
		Agent:              w.Agent,
		AtMillis:           w.AtMillis,
		Body:               body,
	}, nil
}

func (w eventWire) readBody(kind EventType) (EventBody, error) {
	switch kind {
	case EventChunk:
		return ChunkEvent{Text: w.Text, Spend: w.spend()}, nil
	case EventThinking:
		return ThinkingEvent{Text: w.Text, Spend: w.spend()}, nil
	case EventStatus:
		return w.readStatus()
	case EventToolDone:
		if w.ToolCall == nil {
			return nil, missingBody(kind, "tool_call")
		}
		return ToolDoneEvent{ToolCall: w.ToolCall, Spend: w.spend()}, nil
	case EventTodos:
		return TodosEvent{Todos: w.Todos}, nil
	case EventSubagent:
		if w.Subagent == nil {
			return nil, missingBody(kind, "subagent")
		}
		return SubagentEvent{Subagent: w.Subagent}, nil
	case EventReset:
		return ResetEvent{}, nil
	case EventReply:
		return ReplyEvent{Text: w.Text, Outcome: w.Outcome, Spend: w.spend(), Injected: w.Injected, Resume: w.Resume, Project: w.Project, Summary: w.Summary}, nil
	case EventAbandoned:
		return AbandonedEvent{Who: w.Who, Text: w.Text, MessageID: w.MessageID}, nil
	case EventClosed:
		return ClosedEvent{Reason: ClosedReason(w.Value), Text: w.Text}, nil
	case EventNotice:
		if w.Notice == nil {
			return nil, missingBody(kind, "notice")
		}
		return NoticeEvent{Notice: w.Notice}, nil
	case EventProject:
		return ProjectEvent{Project: w.Project, Notice: w.Notice}, nil
	case EventBackendNotice:
		code, err := strconv.Atoi(w.Value)
		if err != nil {
			return nil, fmt.Errorf("%w: backend notice code: %w", ErrInvalidEvent, err)
		}
		return BackendNoticeEvent{Code: code}, nil
	case EventInput:
		return InputEvent{Who: w.Who, Origin: w.Origin, From: w.From, AuthorID: w.AuthorID, Text: w.Text, Attachments: w.Attachments, Turn: w.Turn, Delegated: w.Delegated}, nil
	case EventHuman:
		return HumanEvent{Who: w.Who, Origin: w.Origin, From: w.From, AuthorID: w.AuthorID, Text: w.Text, Delegated: w.Delegated, MessageID: w.MessageID}, nil
	case EventPaused:
		return PausedEvent{Reason: w.Text}, nil
	case EventInterrupt:
		return InterruptEvent{}, nil
	case EventPick:
		return PickEvent{Choice: w.Value}, nil
	case EventLanguage:
		return LanguageEvent{Language: w.Value}, nil
	case EventMenu:
		var menu MenuPayload
		if err := w.readJSONValue(kind, &menu); err != nil {
			return nil, err
		}
		return MenuEvent{Menu: menu}, nil
	case EventApproval:
		return ApprovalEvent{ID: w.Value, Deadline: w.Text}, nil
	case EventApprovalRisk:
		risk, err := ParseApprovalRisk(w.Text)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
		}
		return ApprovalRiskEvent{ID: w.Value, Risk: risk}, nil
	case EventApprovalSubject:
		return ApprovalSubjectEvent{ID: w.Value, Subject: w.Text}, nil
	case EventApprovalAnswered:
		outcome, err := ParseApprovalOutcome(w.Text)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
		}
		return ApprovalAnsweredEvent{ID: w.Value, Outcome: outcome}, nil
	case EventCompactionStarted:
		trigger, err := w.readTrigger(kind)
		if err != nil {
			return nil, err
		}
		return CompactionStartedEvent{Trigger: trigger, Tokens: w.Tokens}, nil
	case EventCompactionDone:
		var done CompactionDone
		if err := w.readJSONValue(kind, &done); err != nil {
			return nil, err
		}
		return CompactionDoneEvent{Trigger: done.Trigger, Notice: done.Notice, TokensAfter: w.Tokens}, nil
	case EventCompactionFailed:
		var failure CompactionFailure
		if err := w.readJSONValue(kind, &failure); err != nil {
			return nil, err
		}
		return CompactionFailedEvent{Trigger: failure.Trigger, Notice: failure.Notice, Reason: failure.Reason}, nil
	case EventOutboundFiles:
		var frame OutboundFrame
		if err := w.readJSONValue(kind, &frame); err != nil {
			return nil, err
		}
		return OutboundFilesEvent{Files: frame.Files, Refused: frame.Refused}, nil
	case EventGap:
		reason, err := ParseGapReason(w.Value)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
		}
		return GapEvent{Reason: reason}, nil
	case EventCaughtUp:
		state, err := ParseCaughtUpState(w.Value)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
		}
		return CaughtUpEvent{State: state}, nil
	case EventQueue:
		if w.Queue == nil {
			return nil, missingBody(kind, "queue")
		}
		return QueueEvent{MessageID: w.Value, Op: w.Queue.Op}, nil
	case EventError:
		code, err := ParseEventErrorCode(w.Value)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
		}
		return ErrorEvent{Code: code}, nil
	default:
		return w.readBridgeBody(kind)
	}
}

func (w eventWire) readBridgeBody(kind EventType) (EventBody, error) {
	switch kind {
	case EventCompactNow:
		return CompactNowEvent{}, nil
	case EventCompact:
		trigger, err := w.readTrigger(kind)
		if err != nil {
			return nil, err
		}
		return CompactEvent{CallID: w.Who, Trigger: trigger, Instruction: w.Text, TokensUsed: w.Tokens, TokenLimit: w.TokensIn, UsageMeasured: w.Done}, nil
	case EventCompactProgress:
		return CompactProgressEvent{Line: w.Text}, nil
	case EventCompactResult:
		if w.Value == "" {
			return nil, missingBody(kind, "value")
		}
		return CompactResultEvent{Note: w.Text, Encoded: w.Value, TokensAfter: w.Tokens, TokensMeasured: w.Done}, nil
	case EventCompactError:
		switch w.Value {
		case "":
			return CompactErrorEvent{Text: w.Text}, nil
		case CompactErrorNoCompactor:
			return CompactErrorEvent{NoCompactor: true, Text: w.Text}, nil
		}
		return nil, fmt.Errorf("%w: compact error value %q", ErrInvalidEvent, w.Value)
	case EventHistoryRead:
		return HistoryReadEvent{CallID: w.Who}, nil
	case EventHistory:
		return HistoryEvent{Text: w.Text, Done: w.Done}, nil
	case EventHistoryPrune:
		return HistoryPruneEvent{CallID: w.Who, Text: w.Text}, nil
	case EventHistoryPruned:
		return HistoryPrunedEvent{Text: w.Text}, nil
	case EventHistoryError:
		failure, err := ParseHistoryFailure(w.Value)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
		}
		return HistoryErrorEvent{Failure: failure, Text: w.Text}, nil
	case EventApprovalAsk:
		var request ApprovalRequest
		if err := w.readJSONValue(kind, &request); err != nil {
			return nil, err
		}
		return ApprovalAskEvent{Request: &request}, nil
	case EventApprovalAnswer:
		var answer ApprovalAnswer
		if err := w.readJSONValue(kind, &answer); err != nil {
			return nil, err
		}
		return ApprovalAnswerEvent{Answer: &answer}, nil
	case EventContextProbe:
		return ContextProbeEvent{CallID: w.Who}, nil
	case EventContextSizes:
		return ContextSizesEvent{CallID: w.Who, Injected: w.Injected}, nil
	}
	return nil, fmt.Errorf("%w: %w: %s", ErrInvalidEvent, ErrUnknownEventType, kind)
}

func (w eventWire) readStatus() (EventBody, error) {
	switch {
	case w.Coordination != nil:
		return StatusCoordinationEvent{Coordination: w.Coordination}, nil
	case w.ToolCall != nil:
		return StatusToolEvent{Text: w.Text, ToolCall: w.ToolCall, Spend: w.spend()}, nil
	case w.Notice != nil:
		return StatusNoticeEvent{Notice: w.Notice}, nil
	}
	return StatusTextEvent{Text: w.Text}, nil
}

func (w eventWire) readTrigger(kind EventType) (CompactTrigger, error) {
	if w.Value == "" {
		return 0, missingBody(kind, "value")
	}
	trigger, err := ParseCompactTrigger(w.Value)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}
	return trigger, nil
}

func (w eventWire) readJSONValue(kind EventType, dst any) error {
	if w.Value == "" {
		return missingBody(kind, "value")
	}
	if err := json.Unmarshal([]byte(w.Value), dst); err != nil {
		return fmt.Errorf("%w: %s value: %w", ErrInvalidEvent, kind, err)
	}
	return nil
}
