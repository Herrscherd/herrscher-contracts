package contracts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

// SessionControl is the neutral seam by which a gateway drives the running hub's session lifecycle.
type SessionControl interface {
	Dispatch(ctx context.Context, args []string) (Result, error)
	// Create starts a session and returns a refused access as an error from [AccessRefused], which a gateway renders with CodeAccessRefused, and [ErrStaySilent] for a message left unanswered.
	Create(ctx context.Context, spec CreateSession) (Result, error)
	Close(ctx context.Context, name string, force bool) (Result, error)
	Sessions() []SessionInfo
	Scrollback(name string) []ScrollbackLine
	Resume(name string) error
	Interrupt(name string) bool
	Submit(name string, in Inbound) bool
	// Send delivers a message to a session and returns a refused access as an error from [AccessRefused], which a gateway renders with CodeAccessRefused, and [ErrStaySilent] for a message left unanswered.
	Send(ctx context.Context, name string, in Inbound) error
	Pick(name, value string) bool
	Repos(ctx context.Context) ([]RepoRef, error)
}

// DirectoryVoices returns the voices the agents of ctrl have on gateway, or nil when ctrl keeps no agent directory.
func DirectoryVoices(ctrl SessionControl, gateway string) []AgentVoice {
	directory, ok := ctrl.(AgentDirectory)
	if !ok {
		return nil
	}
	return directory.AgentVoices(gateway)
}

// RepoRef is one selectable work target returned by SessionControl.Repos.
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

// CreateSession is the typed spec for SessionControl.Create.
type CreateSession struct {
	Name             string
	ChannelID        string
	Project          string
	Repo             string
	Clone            string
	Cmd              string
	Backend          string
	Gateways         []string
	TerminalOnly     bool
	Shared           bool
	Agent            string
	MemoryProject    string
	MemoryAgent      string
	ProjectPinned    bool
	Extractor        string
	Journal          string
	ConsolidateEvery int
	Base             string
	Parent           string
	CostCap          float64
	TokenCap         uint64
	CohortCostCap    float64
	CohortTokenCap   uint64
	Host             string
	Model            string
	Account          string
	Effort           string
}

// SessionInfo is a read-only view of a hub session.
type SessionInfo struct {
	Name        string   `json:"Name"`
	Incarnation string   `json:"Incarnation"`
	ChannelID   string   `json:"ChannelID"`
	Type        string   `json:"Type"`
	Gateways    []string `json:"Gateways"`
	Backend     string   `json:"Backend"`
	Model       string   `json:"Model"`
	Effort      string   `json:"Effort"`
	Project     string   `json:"Project"`
	Repo        string   `json:"Repo,omitempty"`
	Dir         string   `json:"Dir"`
	Base        string   `json:"Base,omitempty"`
	Host        string   `json:"Host,omitempty"`
	Branch      string   `json:"Branch,omitempty"`
	Account     string   `json:"Account,omitempty"`
	Title       string   `json:"Title,omitempty"`
	// BranchCommits is the branch's commit count beyond its base, capped by the host.
	BranchCommits *int `json:"BranchCommits,omitempty" jsonschema_description:"Commits the session's branch holds beyond its base, capped by the host: the cap value means that many or more."`
	// MessageCount is the transcript's user and assistant message count.
	MessageCount       *int               `json:"MessageCount,omitempty" jsonschema_description:"User and assistant messages in the session's transcript. Assistant turns with no text, such as those made only of tool calls, and notice or system entries are not counted."`
	Archived           bool               `json:"Archived"`
	Resumable          bool               `json:"Resumable"`
	LastTs             string             `json:"LastTs,omitempty"`
	LaunchedAt         string             `json:"LaunchedAt,omitempty"`
	ToolAccess         ToolAccess         `json:"ToolAccess,omitempty"`
	ContextTokens      int                `json:"ContextTokens"`
	AutoCompactPercent int                `json:"AutoCompactPercent"`
	ContextWindow      int                `json:"ContextWindow"`
	Language           i18n.Language      `json:"Language"`
	PullRequest        SessionPullRequest `json:"PullRequest,omitzero"`
	Issue              SessionIssue       `json:"Issue,omitzero"`
}

// MarshalJSON writes the session with its Gateways as an array, empty when nil, so the wire never carries null where the schema names an array.
func (s SessionInfo) MarshalJSON() ([]byte, error) {
	type wire SessionInfo
	out := wire(s)
	if out.Gateways == nil {
		out.Gateways = []string{}
	}
	return json.Marshal(out)
}

// ErrInvalidSessionPullRequest is returned when a [SessionPullRequest] is neither entirely zero nor a pull request with a positive Number and a known State.
var ErrInvalidSessionPullRequest = errors.New("invalid session pull request")

// SessionPullRequest is the pull request a session opened, as the host last read it from the forge.
type SessionPullRequest struct {
	Number int              `json:"Number"`
	State  PullRequestState `json:"State"`
	Draft  bool             `json:"Draft"`
	URL    string           `json:"URL"`
	Checks ChecksState      `json:"-"`
}

// MarshalJSON writes the pull request as an object, its checks in text form and omitted while unknown.
func (p SessionPullRequest) MarshalJSON() ([]byte, error) {
	if p == (SessionPullRequest{}) {
		return []byte("null"), nil
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	type wire SessionPullRequest
	return json.Marshal(struct {
		wire

		Checks string `json:"Checks,omitempty"`
	}{wire: wire(p), Checks: checksText(p.Checks)})
}

// UnmarshalJSON reads a pull request object, and refuses one that [SessionPullRequest] does not accept.
func (p *SessionPullRequest) UnmarshalJSON(data []byte) error {
	type wire SessionPullRequest
	var decoded struct {
		wire

		Checks json.RawMessage `json:"Checks"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		if errors.Is(err, ErrUnknownPullRequestState) {
			return fmt.Errorf("%w: %w", ErrInvalidSessionPullRequest, err)
		}
		return err
	}
	candidate := SessionPullRequest(decoded.wire)
	if decoded.Checks != nil {
		var text string
		if err := json.Unmarshal(decoded.Checks, &text); err != nil {
			return err
		}
		checks, err := ParseChecksState(text)
		if err == nil && checks == ChecksUnknown {
			err = ErrUnknownChecksState
		}
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidSessionPullRequest, err)
		}
		candidate.Checks = checks
	}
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
	if !slices.Contains(checksStates(), p.Checks) {
		return fmt.Errorf("%w: %w: %d", ErrInvalidSessionPullRequest, ErrUnknownChecksState, int(p.Checks))
	}
	return nil
}

func checksText(checks ChecksState) string {
	if checks == ChecksUnknown {
		return ""
	}
	return checks.String()
}

// ErrInvalidSessionIssue is returned when a [SessionIssue] is neither entirely zero nor an issue with a positive Number and at most as many checked boxes as Total.
var ErrInvalidSessionIssue = errors.New("invalid session issue")

// SessionIssue is the issue a session was opened for, with the task boxes its body holds as the host last read it.
type SessionIssue struct {
	Number  int `json:"Number"`
	Checked int `json:"Checked"`
	Total   int `json:"Total"`
}

// MarshalJSON writes the issue as an object, and refuses one that [SessionIssue] does not accept.
func (i SessionIssue) MarshalJSON() ([]byte, error) {
	if i == (SessionIssue{}) {
		return []byte("null"), nil
	}
	if err := i.validate(); err != nil {
		return nil, err
	}
	type wire SessionIssue
	return json.Marshal(wire(i))
}

// UnmarshalJSON reads an issue object, and refuses one that [SessionIssue] does not accept.
func (i *SessionIssue) UnmarshalJSON(data []byte) error {
	type wire SessionIssue
	var decoded wire
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	candidate := SessionIssue(decoded)
	if err := candidate.validate(); err != nil {
		return err
	}
	*i = candidate
	return nil
}

func (i SessionIssue) validate() error {
	if i == (SessionIssue{}) {
		return nil
	}
	if i.Number <= 0 {
		return fmt.Errorf("%w: number %d", ErrInvalidSessionIssue, i.Number)
	}
	if i.Checked < 0 || i.Checked > i.Total {
		return fmt.Errorf("%w: %d checked of %d", ErrInvalidSessionIssue, i.Checked, i.Total)
	}
	return nil
}

// ErrNoSession is returned by SessionControl.Send when no live session carries the name, so the gateway may forget its binding.
var ErrNoSession = errors.New("no such session")

// SessionControlReceiver is the opt-in seam by which a gateway receives the hub's SessionControl.
type SessionControlReceiver interface {
	BindSessionControl(SessionControl)
}
