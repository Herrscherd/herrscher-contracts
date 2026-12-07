package contracts

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"path/filepath"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

// Backend is the model edge: it turns one inbound prompt into a reply, optionally emitting intermediate progress events.
type Backend interface {
	Respond(ctx context.Context, p Prompt, onEvent func(BackendEvent)) (string, error)
	Close() error
}

// ResumeAware is implemented by backends that can be resumed later.
type ResumeAware interface {
	ResumeToken() string
}

// Prompt is the platform-neutral input a backend answers: the message text, who sent it, its identity, and local filesystem paths to any attachments already downloaded for the backend to reference.
type Prompt struct {
	Content     string        `json:"Content"`
	Context     string        `json:"Context"`
	Author      string        `json:"Author"`
	MessageID   string        `json:"MessageID"`
	ChannelID   string        `json:"ChannelID"`
	Attachments []string      `json:"Attachments"`
	Language    i18n.Language `json:"Language"`
	Outbox      string        `json:"Outbox"`
}

// BackendKindNotice is the Kind of a BackendEvent that reports a notice for the human in its Notice field, such as a resume the backend had to drop.
const BackendKindNotice = "notice"

// BackendKindTool is the Kind of a BackendEvent that starts a tool call: its name in Tool, its detail in Detail, and the started transition in ToolCall.
const BackendKindTool = "tool"

// BackendKindToolDone is the Kind of a BackendEvent that reports the result of a tool call: the finished transition in ToolCall, with Tool and Detail left empty.
const BackendKindToolDone = "tool_done"

// BackendEvent is one intermediate occurrence a backend surfaces mid-turn for a progress consumer, and Kind says which one it is.
type BackendEvent struct {
	Kind        string
	Tool        string
	Detail      string
	Cost        float64
	IsError     bool
	InTokens    int
	OutTokens   int
	CacheRead   int
	CacheCreate int
	Models      []ModelUsage
	Todos       []TodoItem
	Subagent    *Subagent
	ToolCall    *ToolCall
	Notice      *Notice
}

// PendingChoice is an interactive selection a backend is waiting on after a turn (e.g.
type PendingChoice struct {
	Question string
	Options  []Choice
}

// ChoiceAware is implemented by backends that can pause on an interactive choice; after Respond the host asks PendingChoice whether to attach a select menu.
type ChoiceAware interface {
	PendingChoice() (PendingChoice, bool)
}

// ChoiceInjector is implemented by backends that can answer a pending choice out-of-band (a routed select-menu click), serialized with normal turns.
type ChoiceInjector interface {
	InjectChoice(ctx context.Context, value string) (string, error)
}

// OutboundFile is a file a backend rendered to disk while it answered.
type OutboundFile struct {
	Path        string `json:"Path"`
	Name        string `json:"Name"`
	ContentType string `json:"ContentType"`
}

// ErrInvalidOutboundFile is returned by [ValidateOutboundFile] for a file whose path is not a clean path inside the outbox, whose name is empty, a dot entry or holds a path separator or a NUL, or whose content type does not parse.
var ErrInvalidOutboundFile = errors.New("invalid outbound file")

// ValidateOutboundFile checks a file before the host hands it to a gateway: Path is clean and lies strictly inside outbox, the absolute directory the host gave the turn in [Prompt.Outbox], Name names a file and no directory, and ContentType, when set, is a valid media type.
func ValidateOutboundFile(file OutboundFile, outbox string) error {
	if err := validateOutboundPath(file.Path, outbox); err != nil {
		return err
	}
	switch {
	case strings.TrimSpace(file.Name) == "", file.Name == ".", file.Name == "..":
		return fmt.Errorf("%w: file has no usable name", ErrInvalidOutboundFile)
	case strings.ContainsAny(file.Name, "/\\\x00"):
		return fmt.Errorf("%w: name holds a path separator or a NUL", ErrInvalidOutboundFile)
	}
	if file.ContentType == "" {
		return nil
	}
	if _, _, err := mime.ParseMediaType(file.ContentType); err != nil {
		return fmt.Errorf("%w: content type: %w", ErrInvalidOutboundFile, err)
	}
	return nil
}

func validateOutboundPath(path, outbox string) error {
	switch {
	case !filepath.IsAbs(outbox) || filepath.Clean(outbox) != outbox || filepath.Dir(outbox) == outbox:
		return fmt.Errorf("%w: outbox %q is not a clean absolute directory below the root", ErrInvalidOutboundFile, outbox)
	case !filepath.IsAbs(path) || filepath.Clean(path) != path:
		return fmt.Errorf("%w: path is not a clean absolute path", ErrInvalidOutboundFile)
	}
	rel, err := filepath.Rel(outbox, path)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%w: path is outside the outbox %q", ErrInvalidOutboundFile, outbox)
	}
	return nil
}

// FileProducer is an OPTIONAL capability of a backend: it hands over the files it rendered during the last Respond.
type FileProducer interface {
	TakeFiles() []OutboundFile
}
