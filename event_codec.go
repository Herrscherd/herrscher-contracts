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

// EventFrameWire is the flat JSON object of one events socket line, the wire form of an EventFrame.
type EventFrameWire struct {
	eventWire

	Protocol int    `json:"protocol"`
	Session  string `json:"session"`
	Seq      uint64 `json:"seq,omitempty"`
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
	body, err := f.toWire()
	if err != nil {
		return nil, err
	}
	return marshalWire(EventFrameWire{eventWire: body, Protocol: f.Protocol, Session: f.Session, Seq: f.Seq})
}

// UnmarshalJSON reads the frame from its flat JSON object.
func (f *EventFrame) UnmarshalJSON(data []byte) error {
	var wire EventFrameWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return decodeWireError(err)
	}
	event, err := wire.toEvent()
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
	return marshalWire(body)
}

func marshalWire(wire any) ([]byte, error) {
	data, err := json.Marshal(wire)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}
	return data, nil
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
	if err := checkBody(e.Body); err != nil {
		return wire, err
	}
	err := writeBody(&wire, e.Body)
	return wire, err
}

func checkBody(body EventBody) error {
	if err := checkVocabulary(body); err != nil {
		return err
	}
	return checkRequired(body)
}

func checkVocabulary(eventBody EventBody) error {
	switch body := eventBody.(type) {
	case ClosedEvent:
		return memberError(body.Reason, parseClosedReason)
	case ApprovalRiskEvent:
		return memberError(body.Risk, ParseApprovalRisk)
	case ApprovalAnsweredEvent:
		return memberError(body.Outcome, ParseApprovalOutcome)
	case CompactionStartedEvent:
		return triggerError(body.Trigger)
	case CompactionDoneEvent:
		return triggerError(body.Trigger)
	case CompactionFailedEvent:
		if err := triggerError(body.Trigger); err != nil {
			return err
		}
		return memberError(body.Reason, parseOptionalCompactReason)
	case GapEvent:
		return memberError(body.Reason, ParseGapReason)
	case CaughtUpEvent:
		return memberError(body.State, ParseCaughtUpState)
	case ErrorEvent:
		return memberError(body.Code, ParseEventErrorCode)
	case CompactEvent:
		return triggerError(body.Trigger)
	case HistoryErrorEvent:
		return memberError(body.Failure, ParseHistoryFailure)
	case ApprovalAnswerEvent:
		return memberError(body.Answer.Decision, ParseApprovalDecision)
	}
	return nil
}

func checkRequired(eventBody EventBody) error {
	switch body := eventBody.(type) {
	case StatusNoticeEvent:
		return requiredError(body.Notice.Code != 0, EventStatus, "notice.code")
	case NoticeEvent:
		return requiredError(body.Notice.Code != 0, EventNotice, "notice.code")
	case StatusCoordinationEvent:
		return requiredError(body.Coordination.Kind != "", EventStatus, "coordination.kind")
	case SubagentEvent:
		return requiredError(body.Subagent.ID != "", EventSubagent, "subagent.id")
	case ApprovalAskEvent:
		return requiredError(body.Request.ID != "", EventApprovalAsk, "value.ID")
	case ApprovalAnswerEvent:
		return requiredError(body.Answer.ID != "", EventApprovalAnswer, "value.ID")
	case TurnFilesEvent:
		return requiredError(len(body.Files) == 0 || body.Dir != "", EventTurnFiles, "value.dir")
	case CompactEvent:
		return callIDError(body.CallID, body.Type())
	case CompactProgressEvent:
		return callIDError(body.CallID, body.Type())
	case CompactResultEvent:
		return callIDError(body.CallID, body.Type())
	case CompactErrorEvent:
		return callIDError(body.CallID, body.Type())
	case HistoryReadEvent:
		return callIDError(body.CallID, body.Type())
	case HistoryEvent:
		return callIDError(body.CallID, body.Type())
	case HistoryPruneEvent:
		return callIDError(body.CallID, body.Type())
	case HistoryPrunedEvent:
		return callIDError(body.CallID, body.Type())
	case HistoryErrorEvent:
		return callIDError(body.CallID, body.Type())
	case ContextProbeEvent:
		return callIDError(body.CallID, body.Type())
	case ContextSizesEvent:
		return callIDError(body.CallID, body.Type())
	}
	return nil
}

func callIDError(callID string, kind EventType) error {
	return requiredError(callID != "", kind, "who")
}

func requiredError(present bool, kind EventType, field string) error {
	if present {
		return nil
	}
	return missingBody(kind, field)
}

func memberError[Member ~string](member Member, parse func(string) (Member, error)) error {
	if _, err := parse(string(member)); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}
	return nil
}

func triggerError(trigger CompactTrigger) error {
	if _, err := trigger.MarshalText(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}
	return nil
}

func writeBody(wire *eventWire, eventBody EventBody) error {
	switch body := eventBody.(type) {
	case ChunkEvent:
		wire.Text = body.Text
		setSpend(wire, body.Spend)
	case ThinkingEvent:
		wire.Text = body.Text
		setSpend(wire, body.Spend)
	case StatusTextEvent:
		wire.Text = body.Text
		setSpend(wire, body.Spend)
	case StatusNoticeEvent:
		wire.Notice = &body.Notice
	case StatusToolEvent:
		wire.Text = body.Text
		wire.ToolCall = &body.ToolCall
		setSpend(wire, body.Spend)
	case StatusCoordinationEvent:
		wire.Coordination = &body.Coordination
	case ToolDoneEvent:
		wire.ToolCall = &body.ToolCall
		setSpend(wire, body.Spend)
	case TodosEvent:
		wire.Todos = body.Todos
	case SubagentEvent:
		wire.Subagent = &body.Subagent
	case ResetEvent, InterruptEvent, CompactNowEvent:
	case ReplyEvent:
		wire.Text = body.Text
		wire.Outcome = body.Outcome
		setSpend(wire, body.Spend)
		wire.Injected = body.Injected
		wire.Resume = body.Resume
		wire.Project = body.Project
		wire.Summary = body.Summary
		wire.Done = true
	case AbandonedEvent:
		wire.Who = body.Who
		wire.Text = body.Text
		wire.MessageID = body.MessageID
	case ClosedEvent:
		wire.Value = string(body.Reason)
		wire.Text = body.Text
	case NoticeEvent:
		wire.Notice = &body.Notice
	case ProjectEvent:
		wire.Project = body.Project
		wire.Notice = body.Notice
	case BackendNoticeEvent:
		wire.Value = strconv.Itoa(body.Code)
	case InputEvent:
		wire.Who = body.Who
		wire.Origin = body.Origin
		wire.From = body.From
		wire.AuthorID = body.AuthorID
		wire.Text = body.Text
		wire.Attachments = body.Attachments
		wire.Turn = body.Turn
		wire.Delegated = body.Delegated
	case HumanEvent:
		wire.Who = body.Who
		wire.Origin = body.Origin
		wire.From = body.From
		wire.AuthorID = body.AuthorID
		wire.Text = body.Text
		wire.Delegated = body.Delegated
		wire.MessageID = body.MessageID
	case PausedEvent:
		wire.Text = body.Reason
	case PickEvent:
		wire.Value = body.Choice
	case LanguageEvent:
		wire.Value = body.Language
	case MenuEvent:
		return setJSONValue(wire, body.Menu)
	case ApprovalEvent:
		wire.Value = body.ID
		wire.Text = body.Deadline
	case ApprovalRiskEvent:
		wire.Value = body.ID
		wire.Text = string(body.Risk)
	case ApprovalSubjectEvent:
		wire.Value = body.ID
		wire.Text = body.Subject
	case ApprovalAnsweredEvent:
		wire.Value = body.ID
		wire.Text = string(body.Outcome)
	case CompactionStartedEvent:
		wire.Value = body.Trigger.String()
		wire.Tokens = body.Tokens
	case CompactionDoneEvent:
		wire.Tokens = body.TokensAfter
		return setJSONValue(wire, CompactionDone{Trigger: body.Trigger, Notice: body.Notice})
	case CompactionFailedEvent:
		return setJSONValue(wire, CompactionFailure(body))
	case OutboundFilesEvent:
		return setJSONValue(wire, OutboundFrame(body))
	case TurnFilesEvent:
		return setJSONValue(wire, turnFilesValue(body))
	case GapEvent:
		wire.Value = string(body.Reason)
	case CaughtUpEvent:
		wire.Value = string(body.State)
	case QueueEvent:
		wire.Value = body.MessageID
		wire.Queue = &QueueChange{Op: body.Op}
	case ErrorEvent:
		wire.Value = string(body.Code)
	case CompactEvent:
		wire.Who = body.CallID
		wire.Text = body.Instruction
		wire.Value = body.Trigger.String()
		wire.Done = body.UsageMeasured
		wire.Tokens = body.TokensUsed
		wire.TokensIn = body.TokenLimit
	case CompactProgressEvent:
		wire.Who = body.CallID
		wire.Text = body.Line
	case CompactResultEvent:
		wire.Who = body.CallID
		wire.Text = body.Note
		wire.Done = body.TokensMeasured
		wire.Tokens = body.TokensAfter
		return setCompactResult(wire, body.Notice, body.Stats)
	case CompactErrorEvent:
		wire.Who = body.CallID
		wire.Text = body.Text
		if body.NoCompactor {
			wire.Value = CompactErrorNoCompactor
		}
	case HistoryReadEvent:
		wire.Who = body.CallID
	case HistoryEvent:
		wire.Who = body.CallID
		wire.Text = body.Text
		wire.Done = body.Done
	case HistoryPruneEvent:
		wire.Who = body.CallID
		wire.Text = body.Text
	case HistoryPrunedEvent:
		wire.Who = body.CallID
		wire.Text = body.Text
	case HistoryErrorEvent:
		wire.Who = body.CallID
		wire.Text = body.Text
		wire.Value = string(body.Failure)
	case ApprovalAskEvent:
		return setJSONValue(wire, body.Request)
	case ApprovalAnswerEvent:
		return setJSONValue(wire, body.Answer)
	case ContextProbeEvent:
		wire.Who = body.CallID
	case ContextSizesEvent:
		wire.Who = body.CallID
		wire.Injected = body.Injected
	default:
		return fmt.Errorf("%w: %w: %T", ErrInvalidEvent, ErrUnknownEventType, eventBody)
	}
	return nil
}

func setCompactResult(wire *eventWire, notice *Notice, stats *CompactStats) error {
	var noticeJSON, statsJSON []byte
	var err error
	if notice != nil && notice.Code != 0 {
		if noticeJSON, err = json.Marshal(*notice); err != nil {
			return fmt.Errorf("%w: compact result notice: %w", ErrInvalidEvent, err)
		}
	}
	if stats != nil {
		if statsJSON, err = json.Marshal(compactResultStats{Stats: stats}); err != nil {
			return fmt.Errorf("%w: compact result stats: %w", ErrInvalidEvent, err)
		}
	}
	wire.Value = joinJSONObjects(noticeJSON, statsJSON)
	return nil
}

func joinJSONObjects(first, second []byte) string {
	switch {
	case first == nil:
		return string(second)
	case second == nil:
		return string(first)
	}
	return string(first[:len(first)-1]) + "," + string(second[1:])
}

func setSpend(wire *eventWire, spend Spend) {
	wire.Cost = spend.Cost
	wire.Tokens = spend.Tokens
	wire.TokensIn = spend.TokensIn
	wire.CacheRead = spend.CacheRead
	wire.CacheCreate = spend.CacheCreate
	wire.Models = spend.Models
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

func setJSONValue(wire *eventWire, payload any) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("%w: encode %s: %w", ErrInvalidEvent, wire.T, err)
	}
	wire.Value = string(encoded)
	return nil
}

func (w eventWire) toEvent() (Event, error) {
	kind, err := ParseEventType(w.T)
	if err != nil {
		return Event{}, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}
	if w.Queue != nil {
		if _, queueErr := ParseQueueOp(string(w.Queue.Op)); queueErr != nil {
			return Event{}, fmt.Errorf("%w: queue: %w", ErrInvalidEvent, queueErr)
		}
	}
	if w.Summary != nil && !w.Summary.valid() {
		return Event{}, fmt.Errorf("%w: summary", ErrInvalidEvent)
	}
	body, err := w.readBody(kind)
	if err != nil {
		return Event{}, err
	}
	if err := checkBody(body); err != nil {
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
		return w.readStatus(), nil
	case EventToolDone:
		return w.readToolDone()
	case EventTodos:
		return TodosEvent{Todos: w.Todos}, nil
	case EventSubagent:
		return w.readSubagent()
	case EventReset:
		return ResetEvent{}, nil
	case EventReply:
		return ReplyEvent{Text: w.Text, Outcome: w.Outcome, Spend: w.spend(), Injected: w.Injected, Resume: w.Resume, Project: w.Project, Summary: w.Summary}, nil
	case EventAbandoned:
		return AbandonedEvent{Who: w.Who, Text: w.Text, MessageID: w.MessageID}, nil
	case EventClosed:
		return w.readClosed()
	case EventNotice:
		return w.readNotice()
	case EventProject:
		return ProjectEvent{Project: w.Project, Notice: w.Notice}, nil
	case EventBackendNotice:
		return w.readBackendNotice()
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
		return w.readMenu()
	case EventApproval:
		return ApprovalEvent{ID: w.Value, Deadline: w.Text}, nil
	case EventApprovalRisk:
		return w.readApprovalRisk()
	case EventApprovalSubject:
		return ApprovalSubjectEvent{ID: w.Value, Subject: w.Text}, nil
	case EventApprovalAnswered:
		return w.readApprovalAnswered()
	case EventCompactionStarted:
		return w.readCompactionStarted()
	case EventCompactionDone:
		return w.readCompactionDone()
	case EventCompactionFailed:
		return w.readCompactionFailed()
	case EventOutboundFiles:
		return w.readOutboundFiles()
	case EventTurnFiles:
		return w.readTurnFiles()
	case EventGap:
		return w.readGap()
	case EventCaughtUp:
		return w.readCaughtUp()
	case EventQueue:
		return w.readQueue()
	case EventError:
		return w.readError()
	case EventCompactNow:
		return CompactNowEvent{}, nil
	case EventCompact:
		return w.readCompact()
	case EventCompactProgress:
		return CompactProgressEvent{CallID: w.Who, Line: w.Text}, nil
	case EventCompactResult:
		return w.readCompactResult()
	case EventCompactError:
		return w.readCompactError()
	case EventHistoryRead:
		return HistoryReadEvent{CallID: w.Who}, nil
	case EventHistory:
		return HistoryEvent{CallID: w.Who, Text: w.Text, Done: w.Done}, nil
	case EventHistoryPrune:
		return HistoryPruneEvent{CallID: w.Who, Text: w.Text}, nil
	case EventHistoryPruned:
		return HistoryPrunedEvent{CallID: w.Who, Text: w.Text}, nil
	case EventHistoryError:
		return w.readHistoryError()
	case EventApprovalAsk:
		return w.readApprovalAsk()
	case EventApprovalAnswer:
		return w.readApprovalAnswer()
	case EventContextProbe:
		return ContextProbeEvent{CallID: w.Who}, nil
	case EventContextSizes:
		return ContextSizesEvent{CallID: w.Who, Injected: w.Injected}, nil
	}
	return nil, fmt.Errorf("%w: no body decoder for type %s", ErrInvalidEvent, kind)
}

func (w eventWire) readStatus() EventBody {
	switch {
	case w.Coordination != nil:
		return StatusCoordinationEvent{Coordination: *w.Coordination}
	case w.ToolCall != nil:
		return StatusToolEvent{Text: w.Text, ToolCall: *w.ToolCall, Spend: w.spend()}
	case w.Notice != nil:
		return StatusNoticeEvent{Notice: *w.Notice}
	}
	return StatusTextEvent{Text: w.Text, Spend: w.spend()}
}

func (w eventWire) readClosed() (EventBody, error) {
	reason, err := wireParse(w.Value, parseClosedReason)
	if err != nil {
		return nil, err
	}
	return ClosedEvent{Reason: reason, Text: w.Text}, nil
}

func (w eventWire) readToolDone() (EventBody, error) {
	if w.ToolCall == nil {
		return nil, missingBody(EventToolDone, "tool_call")
	}
	return ToolDoneEvent{ToolCall: *w.ToolCall, Spend: w.spend()}, nil
}

func (w eventWire) readSubagent() (EventBody, error) {
	if w.Subagent == nil {
		return nil, missingBody(EventSubagent, "subagent")
	}
	return SubagentEvent{Subagent: *w.Subagent}, nil
}

func (w eventWire) readNotice() (EventBody, error) {
	if w.Notice == nil {
		return nil, missingBody(EventNotice, "notice")
	}
	return NoticeEvent{Notice: *w.Notice}, nil
}

func (w eventWire) readBackendNotice() (EventBody, error) {
	code, err := strconv.Atoi(w.Value)
	if err != nil {
		return nil, fmt.Errorf("%w: backend notice code: %w", ErrInvalidEvent, err)
	}
	return BackendNoticeEvent{Code: code}, nil
}

func (w eventWire) readMenu() (EventBody, error) {
	var menu MenuPayload
	if err := w.readJSONValue(EventMenu, &menu); err != nil {
		return nil, err
	}
	return MenuEvent{Menu: menu}, nil
}

func (w eventWire) readApprovalRisk() (EventBody, error) {
	risk, err := wireParse(w.Text, ParseApprovalRisk)
	if err != nil {
		return nil, err
	}
	return ApprovalRiskEvent{ID: w.Value, Risk: risk}, nil
}

func (w eventWire) readApprovalAnswered() (EventBody, error) {
	outcome, err := wireParse(w.Text, ParseApprovalOutcome)
	if err != nil {
		return nil, err
	}
	return ApprovalAnsweredEvent{ID: w.Value, Outcome: outcome}, nil
}

func (w eventWire) readCompactionStarted() (EventBody, error) {
	trigger, err := w.readTrigger(EventCompactionStarted)
	if err != nil {
		return nil, err
	}
	return CompactionStartedEvent{Trigger: trigger, Tokens: w.Tokens}, nil
}

func (w eventWire) readCompactionDone() (EventBody, error) {
	var done CompactionDone
	if err := w.readJSONValue(EventCompactionDone, &done); err != nil {
		return nil, err
	}
	return CompactionDoneEvent{Trigger: done.Trigger, Notice: done.Notice, TokensAfter: w.Tokens}, nil
}

func (w eventWire) readCompactionFailed() (EventBody, error) {
	var failure CompactionFailure
	if err := w.readJSONValue(EventCompactionFailed, &failure); err != nil {
		return nil, err
	}
	return CompactionFailedEvent(failure), nil
}

func (w eventWire) readOutboundFiles() (EventBody, error) {
	var frame OutboundFrame
	if err := w.readJSONValue(EventOutboundFiles, &frame); err != nil {
		return nil, err
	}
	return OutboundFilesEvent(frame), nil
}

func (w eventWire) readGap() (EventBody, error) {
	reason, err := wireParse(w.Value, ParseGapReason)
	if err != nil {
		return nil, err
	}
	return GapEvent{Reason: reason}, nil
}

func (w eventWire) readCaughtUp() (EventBody, error) {
	state, err := wireParse(w.Value, ParseCaughtUpState)
	if err != nil {
		return nil, err
	}
	return CaughtUpEvent{State: state}, nil
}

func (w eventWire) readQueue() (EventBody, error) {
	if w.Queue == nil {
		return nil, missingBody(EventQueue, "queue")
	}
	return QueueEvent{MessageID: w.Value, Op: w.Queue.Op}, nil
}

func (w eventWire) readError() (EventBody, error) {
	code, err := wireParse(w.Value, ParseEventErrorCode)
	if err != nil {
		return nil, err
	}
	return ErrorEvent{Code: code}, nil
}

func (w eventWire) readCompact() (EventBody, error) {
	trigger, err := w.readTrigger(EventCompact)
	if err != nil {
		return nil, err
	}
	return CompactEvent{CallID: w.Who, Trigger: trigger, Instruction: w.Text, TokensUsed: w.Tokens, TokenLimit: w.TokensIn, UsageMeasured: w.Done}, nil
}

func (w eventWire) readCompactResult() (EventBody, error) {
	body := CompactResultEvent{CallID: w.Who, Note: w.Text, TokensAfter: w.Tokens, TokensMeasured: w.Done}
	if w.Value == "" {
		return body, nil
	}
	var notice Notice
	if err := json.Unmarshal([]byte(w.Value), &notice); err != nil {
		return nil, fmt.Errorf("%w: compact result notice: %w", ErrInvalidEvent, err)
	}
	var stats compactResultStats
	if err := json.Unmarshal([]byte(w.Value), &stats); err != nil {
		return nil, fmt.Errorf("%w: compact result stats: %w", ErrInvalidEvent, err)
	}
	if notice.Code != 0 {
		body.Notice = &notice
	}
	body.Stats = stats.Stats
	return body, nil
}

func (w eventWire) readTurnFiles() (EventBody, error) {
	var value turnFilesValue
	if err := w.readJSONValue(EventTurnFiles, &value); err != nil {
		return nil, err
	}
	return TurnFilesEvent(value), nil
}

func (w eventWire) readCompactError() (EventBody, error) {
	switch w.Value {
	case "":
		return CompactErrorEvent{CallID: w.Who, Text: w.Text}, nil
	case CompactErrorNoCompactor:
		return CompactErrorEvent{CallID: w.Who, NoCompactor: true, Text: w.Text}, nil
	}
	return nil, fmt.Errorf("%w: compact error value %q", ErrInvalidEvent, w.Value)
}

func (w eventWire) readHistoryError() (EventBody, error) {
	failure, err := wireParse(w.Value, ParseHistoryFailure)
	if err != nil {
		return nil, err
	}
	return HistoryErrorEvent{CallID: w.Who, Failure: failure, Text: w.Text}, nil
}

func (w eventWire) readApprovalAsk() (EventBody, error) {
	var request ApprovalRequest
	if err := w.readJSONValue(EventApprovalAsk, &request); err != nil {
		return nil, err
	}
	return ApprovalAskEvent{Request: request}, nil
}

func (w eventWire) readApprovalAnswer() (EventBody, error) {
	var answer ApprovalAnswer
	if err := w.readJSONValue(EventApprovalAnswer, &answer); err != nil {
		return nil, err
	}
	return ApprovalAnswerEvent{Answer: answer}, nil
}

func wireParse[T any](value string, parse func(string) (T, error)) (T, error) {
	parsed, err := parse(value)
	if err != nil {
		return parsed, fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}
	return parsed, nil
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
