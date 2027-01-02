package protocol

import (
	"encoding/json"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// SessionList is the JSON a command answers with its ok field for session list --json: one row per session the daemon knows.
type SessionList []SessionRow

// MarshalJSON writes the list as an array, empty when nil, so the wire never carries null where the schema names an array.
func (l SessionList) MarshalJSON() ([]byte, error) {
	if l == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]SessionRow(l))
}

// SessionRow is one session of the session list as the daemon writes it.
type SessionRow struct {
	ID                  string                 `json:"id"`
	Incarnation         string                 `json:"incarnation"`
	Name                string                 `json:"name"`
	Agent               string                 `json:"agent"`
	Host                string                 `json:"host"`
	Branch              string                 `json:"branch"`
	Account             string                 `json:"account"`
	Project             string                 `json:"project"`
	Repo                string                 `json:"repo"`
	Status              SessionStatus          `json:"status"`
	Worktree            string                 `json:"worktree"`
	Gateways            []string               `json:"gateways"`
	Parent              string                 `json:"parent,omitempty"`
	LaunchedAt          string                 `json:"launchedAt,omitempty"`
	ToolAccess          contracts.ToolAccess   `json:"toolAccess,omitempty"`
	Coordination        *SessionCoordination   `json:"coordination,omitempty"`
	Resumable           bool                   `json:"resumable"`
	Usage               *SessionUsage          `json:"usage,omitempty"`
	UsageIncomplete     bool                   `json:"usage_incomplete,omitempty"`
	Title               string                 `json:"title,omitempty"`
	Task                string                 `json:"task,omitempty"`
	Brief               string                 `json:"brief,omitempty"`
	PreviousAgents      []SessionPreviousAgent `json:"previousAgents,omitempty"`
	PreviousAgentsTotal int                    `json:"previousAgentsTotal,omitempty"`
	PullRequest         *SessionPullRequest    `json:"pullRequest,omitempty"`
	Issue               *SessionIssue          `json:"issue,omitempty"`
	TurnStartedAt       *time.Time             `json:"turnStartedAt,omitempty"`
	TaskDone            bool                   `json:"taskDone,omitempty"`
	Role                SessionPurpose         `json:"role,omitempty"`
	OpenPullRequests    int                    `json:"openPullRequests,omitempty"`
	Activity            string                 `json:"activity,omitempty"`
	Follows             []SessionFollow        `json:"follows,omitempty"`
	MCP                 *SessionMCP            `json:"mcp,omitempty"`
}

// MarshalJSON writes the gateways as an array, empty when nil, so the wire never carries null where the schema names an array.
func (r SessionRow) MarshalJSON() ([]byte, error) {
	type wire SessionRow
	row := wire(r)
	if row.Gateways == nil {
		row.Gateways = []string{}
	}
	return json.Marshal(row)
}

// SessionUsage is the spend and the caps of a session, as the session list shows them.
type SessionUsage struct {
	Cost           float64            `json:"cost,omitempty"`
	TokensIn       int                `json:"tokens_in,omitempty"`
	TokensOut      int                `json:"tokens_out,omitempty"`
	CacheRead      int                `json:"cache_read,omitempty"`
	CacheCreate    int                `json:"cache_create,omitempty"`
	Turns          int                `json:"turns,omitempty"`
	StartedAt      string             `json:"started_at,omitempty"`
	CostCap        float64            `json:"cost_cap,omitempty"`
	TokenCap       uint64             `json:"token_cap,omitempty"`
	CohortCostCap  float64            `json:"cohort_cost_cap,omitempty"`
	CohortTokenCap uint64             `json:"cohort_token_cap,omitempty"`
	PausedReason   SessionPauseReason `json:"paused_reason,omitempty"`
	ToolCalls      int                `json:"tool_calls,omitempty"`
	Messages       int                `json:"messages,omitempty"`
	LastTurnMs     int                `json:"last_turn_ms,omitempty"`
	LastReply      string             `json:"last_reply,omitempty"`
	LastReplyAt    string             `json:"last_reply_at,omitempty"`
}

// SessionCoordination is the place a session holds in a delegation: the lead of a group, or a worker of one.
type SessionCoordination struct {
	Role     SessionRole `json:"role"`
	Lead     string      `json:"lead"`
	Reported int         `json:"reported"`
	Expected int         `json:"expected"`
	Complete bool        `json:"complete"`
}

// SessionFollow is one conversation that follows a session, at the level it receives: all, or agreements only.
type SessionFollow struct {
	Gateway         string `json:"gateway"`
	Place           string `json:"place,omitempty"`
	ThreadCreatedAt string `json:"threadCreatedAt,omitempty"`
	Level           string `json:"level"`
}

// SessionMCP is the MCP servers of a session: those it holds before its own cuts, those it cut, and the one its turn waits for.
type SessionMCP struct {
	Servers []string          `json:"servers"`
	Off     []string          `json:"off"`
	Wanted  *SessionMCPWanted `json:"wanted,omitempty"`
}

// MarshalJSON writes both lists as arrays, empty when nil, so the wire never carries null where the schema names an array.
func (m SessionMCP) MarshalJSON() ([]byte, error) {
	type wire SessionMCP
	servers := wire(m)
	if servers.Servers == nil {
		servers.Servers = []string{}
	}
	if servers.Off == nil {
		servers.Off = []string{}
	}
	return json.Marshal(servers)
}

// SessionMCPWanted is the MCP server a held turn waits for somebody to connect.
type SessionMCPWanted struct {
	Server string `json:"server"`
}

// SessionPreviousAgent is a sub-agent a session kept once that sub-agent was closed.
type SessionPreviousAgent struct {
	Name       string             `json:"name"`
	Status     SessionAgentStatus `json:"status"`
	EndedAt    string             `json:"ended_at"`
	DurationMs int                `json:"duration_ms,omitempty"`
	Cost       float64            `json:"cost,omitempty"`
}

// SessionPullRequest is the pull request a session opened, with the state the daemon last read from the forge.
type SessionPullRequest struct {
	Number int                     `json:"number"`
	State  SessionPullRequestState `json:"state"`
	Draft  bool                    `json:"draft"`
	URL    string                  `json:"url,omitempty"`
	Checks SessionChecks           `json:"checks,omitempty"`
}

// SessionIssue is the issue a session claimed, with the task boxes the daemon read in it.
type SessionIssue struct {
	Number  int  `json:"number"`
	Checked *int `json:"checked,omitempty"`
	Total   *int `json:"total,omitempty"`
}

// SessionChecks is the summary of the checks on the head commit of a session pull request.
type SessionChecks string

// The summaries of checks a session pull request shows, absent while the forge has not reported them.
const (
	SessionChecksNone           SessionChecks = "none"
	SessionChecksPending        SessionChecks = "pending"
	SessionChecksPassed         SessionChecks = "passed"
	SessionChecksFailed         SessionChecks = "failed"
	SessionChecksActionRequired SessionChecks = "action_required"
)

// SessionChecksStates lists every summary of checks a session pull request shows.
func SessionChecksStates() []SessionChecks {
	var states []SessionChecks
	for _, state := range contracts.ChecksStates() {
		if state != contracts.ChecksUnknown {
			states = append(states, SessionChecks(state.String()))
		}
	}
	return states
}

// SessionStatus is the state a session shows in the session list.
type SessionStatus string

// The statuses a session shows in the session list.
const (
	SessionRunning  SessionStatus = "running"
	SessionPaused   SessionStatus = "paused"
	SessionArchived SessionStatus = "archived"
)

// SessionStatuses lists every status a session shows in the session list.
func SessionStatuses() []SessionStatus {
	return []SessionStatus{SessionRunning, SessionPaused, SessionArchived}
}

// SessionPauseReason is the cap or the missing folder that paused a session.
type SessionPauseReason string

// The reasons a session shows as paused.
const (
	SessionPausedCost        SessionPauseReason = "cost"
	SessionPausedTokens      SessionPauseReason = "tokens"
	SessionPausedCohortCost  SessionPauseReason = "cohort_cost"
	SessionPausedCohortUsage SessionPauseReason = "cohort_tokens"
	SessionPausedWorkdirGone SessionPauseReason = "workdir_missing"
	SessionPausedDayCost     SessionPauseReason = "day_cost"
)

// SessionPauseReasons lists every reason a session shows as paused.
func SessionPauseReasons() []SessionPauseReason {
	return []SessionPauseReason{SessionPausedCost, SessionPausedTokens, SessionPausedCohortCost, SessionPausedCohortUsage, SessionPausedWorkdirGone, SessionPausedDayCost}
}

// SessionAgentStatus is how a closed sub-agent ended.
type SessionAgentStatus string

// The statuses a closed sub-agent can show.
const (
	SessionAgentReplied     SessionAgentStatus = "replied"
	SessionAgentInterrupted SessionAgentStatus = "interrupted"
	SessionAgentOpen        SessionAgentStatus = "open"
)

// SessionAgentStatuses lists every status a closed sub-agent can show.
func SessionAgentStatuses() []SessionAgentStatus {
	return []SessionAgentStatus{SessionAgentReplied, SessionAgentInterrupted, SessionAgentOpen}
}

// SessionPullRequestState is where the pull request of a session stands, unknown when the daemon has not read it.
type SessionPullRequestState string

// The states a session pull request shows.
const (
	SessionPullRequestOpen    SessionPullRequestState = "open"
	SessionPullRequestClosed  SessionPullRequestState = "closed"
	SessionPullRequestMerged  SessionPullRequestState = "merged"
	SessionPullRequestUnknown SessionPullRequestState = "unknown"
)

// SessionPullRequestStates lists every state a session pull request shows.
func SessionPullRequestStates() []SessionPullRequestState {
	var states []SessionPullRequestState
	for _, state := range contracts.PullRequestStates() {
		states = append(states, SessionPullRequestState(state.String()))
	}
	return append(states, SessionPullRequestUnknown)
}

// SessionRole is the part a session plays in a delegation.
type SessionRole string

// The parts a session plays in a delegation.
const (
	SessionRoleLead   SessionRole = "lead"
	SessionRoleWorker SessionRole = "worker"
)

// SessionRoles lists every part a session plays in a delegation.
func SessionRoles() []SessionRole {
	return []SessionRole{SessionRoleLead, SessionRoleWorker}
}

// SessionPurpose is the part a session plays beyond its delegation, such as reviewing a pull request.
type SessionPurpose string

// The purposes a session can play beyond its delegation.
const (
	SessionPurposeReview SessionPurpose = "review"
)

// SessionPurposes lists every purpose a session can play beyond its delegation.
func SessionPurposes() []SessionPurpose {
	return []SessionPurpose{SessionPurposeReview}
}
