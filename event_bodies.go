package contracts

// ChunkEvent is a piece of the answer a turn is writing, with what the model call cost so far.
type ChunkEvent struct {
	Spend

	Text string
}

// Type returns the event type of ChunkEvent.
func (ChunkEvent) Type() EventType { return EventChunk }

func (ChunkEvent) eventBody() {}

// ThinkingEvent is a piece of the reasoning a model call streams.
type ThinkingEvent struct {
	Spend

	Text string
}

// Type returns the event type of ThinkingEvent.
func (ThinkingEvent) Type() EventType { return EventThinking }

func (ThinkingEvent) eventBody() {}

// StatusTextEvent is a status line a gateway shows as text, with what the model call has cost so far.
type StatusTextEvent struct {
	Spend

	Text string
}

// Type returns the event type of StatusTextEvent.
func (StatusTextEvent) Type() EventType { return EventStatus }

func (StatusTextEvent) eventBody() {}

// StatusNoticeEvent is a status line that carries a localized notice.
type StatusNoticeEvent struct {
	Notice Notice
}

// Type returns the event type of StatusNoticeEvent.
func (StatusNoticeEvent) Type() EventType { return EventStatus }

func (StatusNoticeEvent) eventBody() {}

// StatusToolEvent is a status line about a tool call, with what the call has cost so far.
type StatusToolEvent struct {
	Spend

	Text     string
	ToolCall ToolCall
}

// Type returns the event type of StatusToolEvent.
func (StatusToolEvent) Type() EventType { return EventStatus }

func (StatusToolEvent) eventBody() {}

// StatusCoordinationEvent is a status line about a handoff between sessions.
type StatusCoordinationEvent struct {
	Coordination CoordinationEvent
}

// Type returns the event type of StatusCoordinationEvent.
func (StatusCoordinationEvent) Type() EventType { return EventStatus }

func (StatusCoordinationEvent) eventBody() {}

// ToolDoneEvent is a tool call that finished, with what the model call that issued it has cost so far.
type ToolDoneEvent struct {
	Spend

	ToolCall ToolCall
}

// Type returns the event type of ToolDoneEvent.
func (ToolDoneEvent) Type() EventType { return EventToolDone }

func (ToolDoneEvent) eventBody() {}

// TodosEvent is the todo list a turn keeps up to date.
type TodosEvent struct {
	Todos []TodoItem
}

// Type returns the event type of TodosEvent.
func (TodosEvent) Type() EventType { return EventTodos }

func (TodosEvent) eventBody() {}

// SubagentEvent is a subagent a turn started or changed.
type SubagentEvent struct {
	Subagent Subagent
}

// Type returns the event type of SubagentEvent.
func (SubagentEvent) Type() EventType { return EventSubagent }

func (SubagentEvent) eventBody() {}

// ResetEvent is the signal that a session's visible history starts over.
type ResetEvent struct{}

// Type returns the event type of ResetEvent.
func (ResetEvent) Type() EventType { return EventReset }

func (ResetEvent) eventBody() {}

// ReplyEvent is the end of a turn, with its outcome, what it cost and where it resumes.
type ReplyEvent struct {
	Spend

	Text     string
	Outcome  TurnOutcome
	Injected []InjectedPart
	Resume   string
	Project  string
	Summary  *TurnSummary
}

// Type returns the event type of ReplyEvent.
func (ReplyEvent) Type() EventType { return EventReply }

func (ReplyEvent) eventBody() {}

// AbandonedEvent is a message a turn dropped before answering it.
type AbandonedEvent struct {
	Who       string
	Text      string
	MessageID string
}

// Type returns the event type of AbandonedEvent.
func (AbandonedEvent) Type() EventType { return EventAbandoned }

func (AbandonedEvent) eventBody() {}

// ClosedEvent is the end of a session's stream, with the reason it ended.
type ClosedEvent struct {
	Reason ClosedReason
	Text   string
}

// Type returns the event type of ClosedEvent.
func (ClosedEvent) Type() EventType { return EventClosed }

func (ClosedEvent) eventBody() {}

// NoticeEvent is a localized notice for the operator.
type NoticeEvent struct {
	Notice Notice
}

// Type returns the event type of NoticeEvent.
func (NoticeEvent) Type() EventType { return EventNotice }

func (NoticeEvent) eventBody() {}

// ProjectEvent is the project a session was attached to, with the notice that says so when there is one.
type ProjectEvent struct {
	Project string
	Notice  *Notice
}

// Type returns the event type of ProjectEvent.
func (ProjectEvent) Type() EventType { return EventProject }

func (ProjectEvent) eventBody() {}

// BackendNoticeEvent is a notice the backend raised, by its numeric code.
type BackendNoticeEvent struct {
	Code int
}

// Type returns the event type of BackendNoticeEvent.
func (BackendNoticeEvent) Type() EventType { return EventBackendNotice }

func (BackendNoticeEvent) eventBody() {}

// InputEvent is a message a session received for a turn.
type InputEvent struct {
	Who         string
	Origin      string
	From        string
	AuthorID    string
	Text        string
	Attachments []string
	Turn        *TurnContext
	Delegated   bool
}

// Type returns the event type of InputEvent.
func (InputEvent) Type() EventType { return EventInput }

func (InputEvent) eventBody() {}

// HumanEvent is a message a person wrote in a conversation.
type HumanEvent struct {
	Who       string
	Origin    string
	From      string
	AuthorID  string
	Text      string
	Delegated bool
	MessageID string
}

// Type returns the event type of HumanEvent.
func (HumanEvent) Type() EventType { return EventHuman }

func (HumanEvent) eventBody() {}

// PausedEvent is the pause of a session, with the reason it paused.
type PausedEvent struct {
	Reason string
}

// Type returns the event type of PausedEvent.
func (PausedEvent) Type() EventType { return EventPaused }

func (PausedEvent) eventBody() {}

// InterruptEvent is the request to interrupt the running turn.
type InterruptEvent struct{}

// Type returns the event type of InterruptEvent.
func (InterruptEvent) Type() EventType { return EventInterrupt }

func (InterruptEvent) eventBody() {}

// PickEvent is the turn a pick command chose.
type PickEvent struct {
	Choice string
}

// Type returns the event type of PickEvent.
func (PickEvent) Type() EventType { return EventPick }

func (PickEvent) eventBody() {}

// LanguageEvent is the language a session answers in.
type LanguageEvent struct {
	Language string
}

// Type returns the event type of LanguageEvent.
func (LanguageEvent) Type() EventType { return EventLanguage }

func (LanguageEvent) eventBody() {}

// MenuEvent is a menu the gateway draws for a choice.
type MenuEvent struct {
	Menu MenuPayload
}

// Type returns the event type of MenuEvent.
func (MenuEvent) Type() EventType { return EventMenu }

func (MenuEvent) eventBody() {}

// ApprovalEvent is an approval request waiting for an answer, with its deadline in text.
type ApprovalEvent struct {
	ID       string
	Deadline string
}

// Type returns the event type of ApprovalEvent.
func (ApprovalEvent) Type() EventType { return EventApproval }

func (ApprovalEvent) eventBody() {}

// ApprovalRiskEvent is the risk level of an approval request.
type ApprovalRiskEvent struct {
	ID   string
	Risk ApprovalRisk
}

// Type returns the event type of ApprovalRiskEvent.
func (ApprovalRiskEvent) Type() EventType { return EventApprovalRisk }

func (ApprovalRiskEvent) eventBody() {}

// ApprovalSubjectEvent is the subject of an approval request.
type ApprovalSubjectEvent struct {
	ID      string
	Subject string
}

// Type returns the event type of ApprovalSubjectEvent.
func (ApprovalSubjectEvent) Type() EventType { return EventApprovalSubject }

func (ApprovalSubjectEvent) eventBody() {}

// ApprovalAnsweredEvent is the outcome of an approval request.
type ApprovalAnsweredEvent struct {
	ID      string
	Outcome ApprovalOutcome
}

// Type returns the event type of ApprovalAnsweredEvent.
func (ApprovalAnsweredEvent) Type() EventType { return EventApprovalAnswered }

func (ApprovalAnsweredEvent) eventBody() {}

// CompactionStartedEvent is a compaction that starts, with the tokens the history held.
type CompactionStartedEvent struct {
	Trigger CompactTrigger
	Tokens  int
}

// Type returns the event type of CompactionStartedEvent.
func (CompactionStartedEvent) Type() EventType { return EventCompactionStarted }

func (CompactionStartedEvent) eventBody() {}

// CompactionDoneEvent is a compaction that finished, with the tokens the history holds after it.
type CompactionDoneEvent struct {
	Trigger     CompactTrigger
	Notice      *Notice
	TokensAfter int
}

// Type returns the event type of CompactionDoneEvent.
func (CompactionDoneEvent) Type() EventType { return EventCompactionDone }

func (CompactionDoneEvent) eventBody() {}

// CompactionFailedEvent is a compaction that failed, with its notice or its reason.
type CompactionFailedEvent struct {
	Trigger CompactTrigger
	Notice  *Notice
	Reason  CompactReason
}

// Type returns the event type of CompactionFailedEvent.
func (CompactionFailedEvent) Type() EventType { return EventCompactionFailed }

func (CompactionFailedEvent) eventBody() {}

// OutboundFilesEvent is the files a turn produced for a gateway to send, and the ones refused.
type OutboundFilesEvent struct {
	Files   []EventOutboundFile
	Refused []string
}

// Type returns the event type of OutboundFilesEvent.
func (OutboundFilesEvent) Type() EventType { return EventOutboundFiles }

func (OutboundFilesEvent) eventBody() {}

// TurnFilesEvent is the vetted files of a turn as the bridge hands them to the daemon: the directory they live in, their paths and content types, and the names of the refused ones.
type TurnFilesEvent struct {
	Dir     string
	Files   []OutboundFile
	Refused []string
}

// Type returns the event type of TurnFilesEvent.
func (TurnFilesEvent) Type() EventType { return EventTurnFiles }

func (TurnFilesEvent) eventBody() {}

// GapEvent is the events missing between two cursors of a stream.
type GapEvent struct {
	Reason GapReason
}

// Type returns the event type of GapEvent.
func (GapEvent) Type() EventType { return EventGap }

func (GapEvent) eventBody() {}

// CaughtUpEvent is the point where a stream caught up with its session.
type CaughtUpEvent struct {
	State CaughtUpState
}

// Type returns the event type of CaughtUpEvent.
func (CaughtUpEvent) Type() EventType { return EventCaughtUp }

func (CaughtUpEvent) eventBody() {}

// QueueEvent is a change to a message waiting in the queue.
type QueueEvent struct {
	MessageID string
	Op        QueueOp
}

// Type returns the event type of QueueEvent.
func (QueueEvent) Type() EventType { return EventQueue }

func (QueueEvent) eventBody() {}

// ErrorEvent is a failure on the events socket.
type ErrorEvent struct {
	Code EventErrorCode
}

// Type returns the event type of ErrorEvent.
func (ErrorEvent) Type() EventType { return EventError }

func (ErrorEvent) eventBody() {}

// CompactNowEvent is the request to compact a session now.
type CompactNowEvent struct{}

// Type returns the event type of CompactNowEvent.
func (CompactNowEvent) Type() EventType { return EventCompactNow }

func (CompactNowEvent) eventBody() {}

// CompactEvent is a compaction the host asks a bridge to run.
type CompactEvent struct {
	CallID        string
	Trigger       CompactTrigger
	Instruction   string
	TokensUsed    int
	TokenLimit    int
	UsageMeasured bool
}

// Type returns the event type of CompactEvent.
func (CompactEvent) Type() EventType { return EventCompact }

func (CompactEvent) eventBody() {}

// CompactProgressEvent is a line of progress of a compaction the bridge runs.
type CompactProgressEvent struct {
	CallID string
	Line   string
}

// Type returns the event type of CompactProgressEvent.
func (CompactProgressEvent) Type() EventType { return EventCompactProgress }

func (CompactProgressEvent) eventBody() {}

// CompactResultEvent is the result of a compaction the bridge ran: its note, the notice and the stats of the stage when there are any, and the tokens the history holds after it.
type CompactResultEvent struct {
	CallID         string
	Note           string
	Notice         *Notice
	Stats          *CompactStats
	TokensAfter    int
	TokensMeasured bool
}

// Type returns the event type of CompactResultEvent.
func (CompactResultEvent) Type() EventType { return EventCompactResult }

func (CompactResultEvent) eventBody() {}

// CompactErrorEvent is a compaction the bridge could not run.
type CompactErrorEvent struct {
	CallID      string
	NoCompactor bool
	Text        string
}

// Type returns the event type of CompactErrorEvent.
func (CompactErrorEvent) Type() EventType { return EventCompactError }

func (CompactErrorEvent) eventBody() {}

// HistoryReadEvent is the request to read a session's history.
type HistoryReadEvent struct {
	CallID string
}

// Type returns the event type of HistoryReadEvent.
func (HistoryReadEvent) Type() EventType { return EventHistoryRead }

func (HistoryReadEvent) eventBody() {}

// HistoryEvent is a piece of a session's history the bridge answers with.
type HistoryEvent struct {
	CallID string
	Text   string
	Done   bool
}

// Type returns the event type of HistoryEvent.
func (HistoryEvent) Type() EventType { return EventHistory }

func (HistoryEvent) eventBody() {}

// HistoryPruneEvent is the edits the bridge asks to apply to a session's history.
type HistoryPruneEvent struct {
	CallID string
	Text   string
}

// Type returns the event type of HistoryPruneEvent.
func (HistoryPruneEvent) Type() EventType { return EventHistoryPrune }

func (HistoryPruneEvent) eventBody() {}

// HistoryPrunedEvent is the outcome of applied history edits, as JSON in Text.
type HistoryPrunedEvent struct {
	CallID string
	Text   string
}

// Type returns the event type of HistoryPrunedEvent.
func (HistoryPrunedEvent) Type() EventType { return EventHistoryPruned }

func (HistoryPrunedEvent) eventBody() {}

// HistoryErrorEvent is a history exchange that failed, with its cause.
type HistoryErrorEvent struct {
	CallID  string
	Failure HistoryFailure
	Text    string
}

// Type returns the event type of HistoryErrorEvent.
func (HistoryErrorEvent) Type() EventType { return EventHistoryError }

func (HistoryErrorEvent) eventBody() {}

// ApprovalAskEvent is an approval request the bridge relays to the approval socket.
type ApprovalAskEvent struct {
	Request ApprovalRequest
}

// Type returns the event type of ApprovalAskEvent.
func (ApprovalAskEvent) Type() EventType { return EventApprovalAsk }

func (ApprovalAskEvent) eventBody() {}

// ApprovalAnswerEvent is the answer to an approval request, relayed from the approval socket.
type ApprovalAnswerEvent struct {
	Answer ApprovalAnswer
}

// Type returns the event type of ApprovalAnswerEvent.
func (ApprovalAnswerEvent) Type() EventType { return EventApprovalAnswer }

func (ApprovalAnswerEvent) eventBody() {}

// ContextProbeEvent is the request to measure what the injected context weighs.
type ContextProbeEvent struct {
	CallID string
}

// Type returns the event type of ContextProbeEvent.
func (ContextProbeEvent) Type() EventType { return EventContextProbe }

func (ContextProbeEvent) eventBody() {}

// ContextSizesEvent is the measured sizes of the injected context.
type ContextSizesEvent struct {
	CallID   string
	Injected []InjectedPart
}

// Type returns the event type of ContextSizesEvent.
func (ContextSizesEvent) Type() EventType { return EventContextSizes }

func (ContextSizesEvent) eventBody() {}
