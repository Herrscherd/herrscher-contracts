package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

// SessionControl is the neutral seam by which a gateway drives the running hub's
// session lifecycle. The hub implements it; a gateway receives it via
// SessionControlReceiver and calls it from its own command handlers. The gateway
// formats its platform input (e.g. a Discord slash interaction) into a neutral
// argv and dispatches it, so the core never learns the gateway's command surface
// and stays platform-agnostic.
type SessionControl interface {
	// Dispatch runs one operator command (session/service/set …) given its argv:
	// the same vocabulary the operator CLI uses, e.g.
	// {"session","create","--name","foo"}. It applies the command and, for
	// lifecycle changes, brings the affected sessions live (or tears them down) in
	// the running hub. It returns a Result: a Notice for the operator, or data for
	// a caller that renders it, and an error whose Notice tells the operator why.
	// When err is not nil, the Result is ignored.
	Dispatch(ctx context.Context, args []string) (Result, error)
	// Create starts a session from a typed spec, the structured counterpart to a
	// "session create" Dispatch. Programmatic callers (a gateway bootstrapping its
	// default session, a UI close/create button) use this instead of assembling
	// flag argv, so a renamed flag is a compile error rather than a silent no-op.
	// It brings the new session live, like Dispatch, and returns a Result as
	// Dispatch does: a notice of CodeSessionCreated on success.
	Create(ctx context.Context, spec CreateSession) (Result, error)
	// Close tears a session down by name, the typed counterpart to a
	// "session close" Dispatch. force discards an uncommitted worktree. Without it,
	// a worktree holding uncommitted changes is refused with an error whose Notice
	// is CodeSessionCloseDirty. It returns a Result as Dispatch does: a notice of
	// CodeSessionClosed on success.
	Close(ctx context.Context, name string, force bool) (Result, error)
	// Sessions returns a snapshot of the hub's sessions, for a gateway that needs
	// to enumerate them (e.g. autocompleting a session name).
	Sessions() []SessionInfo
	// Scrollback returns the last recorded transcript lines for a session (empty
	// when none), so a gateway can seed a reopened view with history before live
	// events arrive. Best-effort: a session with no transcript yields nil.
	Scrollback(name string) []ScrollbackLine
	// Resume revives an archived session: it unarchives it and brings it live
	// (backend resumed via its stored token). A live session is a no-op success.
	Resume(name string) error
	// Interrupt cancels the named session's in-flight turn (esc-to-interrupt from
	// a gateway). The running backend turn is stopped and the conversation is
	// preserved for the next turn; the partial turn is discarded. Reports false
	// when no live session by that name is driving. Best-effort and non-blocking.
	Interrupt(name string) bool
	// Submit injects one inbound message into the named session's turn queue, as
	// if the session had read it from its own conversation. The host resolves
	// in.Attachments against that session's own download allowlist, so a gateway
	// never fetches remote content itself. Reports false when no live session by
	// that name is driving. The caller's binding is stale.
	Submit(name string, in Inbound) bool
	// Pick answers the named session's pending choice with a menu value. Reports
	// false when no live session by that name is driving (mirror of Submit).
	Pick(name, value string) bool
	// Repos lists the targets a session can be created on: the workspace
	// sub-directories already on disk, plus the repositories the configured forge
	// can clone. A gateway uses it to offer the operator a choice; contracts never
	// learns how either list is obtained.
	Repos(ctx context.Context) ([]RepoRef, error)
}

// RepoRef is one selectable work target returned by SessionControl.Repos. Local
// reports whether Name is a workspace sub-directory already on disk. Create it
// with CreateSession.Project. Rather than a remote to clone, which uses
// CreateSession.Clone.
type RepoRef struct {
	Name        string
	Description string
	Local       bool
}

// ScrollbackLine is one replayed transcript entry: its Notice when Renderer renders it, otherwise Text.
type ScrollbackLine struct {
	Role   string  `json:"Role"`
	Text   string  `json:"Text"`
	Notice *Notice `json:"Notice,omitempty"`
	TurnID string  `json:"TurnID,omitempty"`
}

// CreateSession is the typed spec for SessionControl.Create. The structured
// equivalent of the "session create" flags. The zero value of each optional
// field means "flag omitted", so a caller sets only what it needs. Name is
// required. Gateways selects the bound gateways; an empty slice with
// TerminalOnly true binds the terminal only.
type CreateSession struct {
	Name string
	// ChannelID adopts an existing conversation instead of creating one: the new
	// session binds to it and posts there, and no home needs to be configured.
	// Empty keeps the default. Create a channel under the configured home. A
	// gateway already talking to the operator in a conversation sets this so the
	// session lands where the conversation already is.
	ChannelID    string
	Project      string
	Clone        string
	Cmd          string
	Backend      string
	Gateways     []string
	TerminalOnly bool
	Shared       bool
	Agent        string
	// MemoryProject and MemoryAgent name the shared and private memory roots this
	// session files what it learns under, and nothing else. They are deliberately
	// separate from Project and Agent, which place the session: Project steers the
	// workspace sub-directory the bridge runs in, and Agent demands an isolated
	// worktree be provisioned into. A session that only wants somewhere to put what
	// it learned should not have to move house to get it.
	MemoryProject string
	MemoryAgent   string
	// ProjectPinned marks MemoryProject as a human's choice rather than the host's
	// guess. Only a guess may be revised by the session's first prompt.
	ProjectPinned    bool
	Extractor        string
	Journal          string
	ConsolidateEvery int
	// Base is the git ref the new session's worktree branches off (empty = the
	// default fresh branch). A handoff sets it to the source's session/<A> so B
	// continues A's committed tip without a merge.
	Base string
	// Parent names the lead session that delegated this one (result-back P3).
	// Empty = no parent (default; any non-delegated session). The coordinator
	// uses it to deliver a worker's completion report back to its lead.
	Parent string
	// Budget caps (0 = uncapped). Cohort caps apply to the parent forest this
	// session belongs to; they are carried per-session and reconciled by the
	// turn-boundary fold.
	CostCap        float64
	TokenCap       uint64
	CohortCostCap  float64
	CohortTokenCap uint64
}

// SessionInfo is a read-only view of a hub session.
type SessionInfo struct {
	Name string `json:"Name"`
	// Incarnation is the stable opaque identity of this specific persisted
	// session object. Closing and recreating the same Name yields a new value.
	Incarnation string   `json:"Incarnation"`
	ChannelID   string   `json:"ChannelID"`
	Type        string   `json:"Type"`
	Gateways    []string `json:"Gateways"`
	// Vendor is the agent backend vendor ("claude"/"codex"/"cursor"), shown as a
	// /resume picker column. Empty when unknown.
	Vendor string `json:"Vendor"`
	// Model is the model the session runs on, as a frontend should name it to a
	// human ("claude-opus-5"). Empty when the session was created before the
	// catalog existed and its invocation names no model.
	Model string `json:"Model"`
	// Effort is the reasoning effort the session runs at ("low"/"medium"/"high"),
	// read from its invocation. Empty when the backend takes no such flag.
	Effort string `json:"Effort"`
	// Project is the workspace sub-dir the session started from, a picker column.
	Project string `json:"Project"`
	// Dir is the session's resolved run directory (its worktree, or the workspace/
	// project root). The base a gateway lists for @ file-mention completion. Empty
	// means the session inherits the launcher's working directory.
	Dir string `json:"Dir"`
	// Archived is true for a closed-but-kept session: a gateway skips it when
	// building live tabs and lists it in the /resume picker.
	Archived bool `json:"Archived"`
	// Resumable is true when the session carries a backend resume token (⟲ column).
	Resumable bool `json:"Resumable"`
	// LastTs is the last transcript entry's timestamp (RFC3339), for sorting the
	// picker by recency. Empty when the session has no transcript.
	LastTs string `json:"LastTs"`
	// ContextTokens is how much of the model's context window the session's last
	// recorded turn occupied (input + cache read + cache creation). It lets a
	// frontend show an occupancy on attach, before it has watched a turn of its
	// own. Zero when no turn was ever recorded with usage.
	ContextTokens int `json:"ContextTokens"`
	// AutoCompactPercent is the share of the context window, in percent, at which
	// the session compacts itself without being asked. Zero means it never does, and
	// 1 to 100 is the threshold. The value is validated by
	// [ValidateAutoCompactPercent] where the host produces it; JSON decoding does
	// not validate it.
	AutoCompactPercent int `json:"AutoCompactPercent"`
	// ContextWindow is the context window size, in tokens, that the host resolved
	// for the session's vendor. A frontend divides ContextTokens by it to show an
	// occupancy. Zero means the host did not resolve it.
	ContextWindow int `json:"ContextWindow"`
	// Language is the language of the session. Zero means unknown: the reader falls
	// back to the operator's default language.
	Language i18n.Language `json:"Language"`
	// PullRequest is the pull request the session opened. Its zero value means the
	// session has none, and the key is then omitted from the wire.
	PullRequest SessionPullRequest `json:"PullRequest,omitzero"`
}

// MarshalJSON writes the session with its Gateways as an array, empty when nil, so
// the wire never carries null where the schema names an array.
func (s SessionInfo) MarshalJSON() ([]byte, error) {
	type wire SessionInfo
	out := wire(s)
	if out.Gateways == nil {
		out.Gateways = []string{}
	}
	return json.Marshal(out)
}

// ErrInvalidSessionPullRequest is returned when a [SessionPullRequest] is neither
// entirely zero nor a pull request with a positive Number and a known State. It is
// returned on both encode and decode. Match it with errors.Is.
var ErrInvalidSessionPullRequest = errors.New("invalid session pull request")

// SessionPullRequest is the pull request a session opened, as the host last read
// it from the forge. The zero value means the session has no pull request: inside
// a [SessionInfo] its key is omitted from the wire, and on its own it encodes as
// null. Any other value needs a Number above zero and a State that
// [PullRequestState.MarshalText] accepts; otherwise both marshaling and
// unmarshaling fail with an error matching [ErrInvalidSessionPullRequest]; a field
// of the wrong JSON type gives the encoding/json error instead. The
// producer must only fill valid values: an unknown State fails the JSON encoding
// of the whole [SessionInfo] list rather than dropping the state, and the host
// guarantees it never sets one.
type SessionPullRequest struct {
	Number int              `json:"Number"`
	State  PullRequestState `json:"State"`
	Draft  bool             `json:"Draft"`
	URL    string           `json:"URL"`
}

// MarshalJSON writes the pull request as an object. The zero value writes null,
// the value UnmarshalJSON reads back as the zero value, and any other value that
// [SessionPullRequest] does not accept is refused.
func (p SessionPullRequest) MarshalJSON() ([]byte, error) {
	if p == (SessionPullRequest{}) {
		return []byte("null"), nil
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	type wire SessionPullRequest
	return json.Marshal(wire(p))
}

// UnmarshalJSON reads a pull request object, and refuses one that
// [SessionPullRequest] does not accept. A State that names no pull request state
// fails with an error matching both [ErrInvalidSessionPullRequest] and
// [ErrUnknownPullRequestState].
func (p *SessionPullRequest) UnmarshalJSON(data []byte) error {
	type wire SessionPullRequest
	var decoded wire
	if err := json.Unmarshal(data, &decoded); err != nil {
		if errors.Is(err, ErrUnknownPullRequestState) {
			return fmt.Errorf("%w: %w", ErrInvalidSessionPullRequest, err)
		}
		return err
	}
	candidate := SessionPullRequest(decoded)
	if err := candidate.validate(); err != nil {
		return err
	}
	*p = candidate
	return nil
}

func (p SessionPullRequest) validate() error {
	if p == (SessionPullRequest{}) {
		return nil
	}
	if p.Number <= 0 {
		return fmt.Errorf("%w: number %d", ErrInvalidSessionPullRequest, p.Number)
	}
	if !p.State.isKnown() {
		return fmt.Errorf("%w: %w: %d", ErrInvalidSessionPullRequest, ErrUnknownPullRequestState, int(p.State))
	}
	return nil
}

// SessionControlReceiver is the opt-in seam by which a gateway receives the hub's
// SessionControl. After the hub is built, the host calls BindSessionControl once
// on any Gateway that implements it. Implementing it is how a gateway drives the
// session lifecycle (e.g. from slash commands) without the host knowing the
// gateway's platform.
type SessionControlReceiver interface {
	BindSessionControl(SessionControl)
}
