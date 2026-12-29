package contracts

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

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
