// Package backend declares the port of a model backend: what answers a prompt, what a backend tells the host about its CLI and its files, and the compaction stages that shorten its conversation.
package backend

import (
	"context"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Backend is the model edge: it turns one inbound prompt into a reply, optionally emitting intermediate progress events.
type Backend interface {
	Respond(ctx context.Context, p contracts.Prompt, onEvent func(Event)) (string, error)
	Close() error
}

// ResumeAware is implemented by backends that can be resumed later.
type ResumeAware interface {
	ResumeToken() string
}

// KindNotice is the Kind of a Event that reports a notice for the human in its Notice field, such as a resume the backend had to drop.
const KindNotice = "notice"

// KindTool is the Kind of a Event that starts a tool call: its name in Tool, its detail in Detail, and the started transition in ToolCall.
const KindTool = "tool"

// KindToolDone is the Kind of a Event that reports the result of a tool call: the finished transition in ToolCall, with Tool and Detail left empty.
const KindToolDone = "tool_done"

// Event is one intermediate occurrence a backend surfaces mid-turn for a progress consumer, and Kind says which one it is.
type Event struct {
	Kind        string
	Tool        string
	Detail      string
	Cost        float64
	IsError     bool
	InTokens    int
	OutTokens   int
	CacheRead   int
	CacheCreate int
	Models      []contracts.ModelUsage
	Todos       []contracts.TodoItem
	Subagent    *contracts.Subagent
	ToolCall    *contracts.ToolCall
	Notice      *contracts.Notice
}

// PendingChoice is an interactive selection a backend is waiting on after a turn (e.g.
type PendingChoice struct {
	Question string
	Options  []contracts.Choice
}

// ChoiceAware is implemented by backends that can pause on an interactive choice; after Respond the host asks PendingChoice whether to attach a select menu.
type ChoiceAware interface {
	PendingChoice() (PendingChoice, bool)
}

// ChoiceInjector is implemented by backends that can answer a pending choice out-of-band (a routed select-menu click), serialized with normal turns.
type ChoiceInjector interface {
	InjectChoice(ctx context.Context, value string) (string, error)
}

// FileProducer is an OPTIONAL capability of a backend: it hands over the files it rendered during the last Respond.
type FileProducer interface {
	TakeFiles() []contracts.OutboundFile
}
