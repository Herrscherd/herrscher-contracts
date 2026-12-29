package gateway

import (
	"context"
)

// HandoffRequest is the typed intent for a relay A→B: FromSession finishes and B (a ToAgent profile) continues the same committed work.
type HandoffRequest struct {
	FromSession string
	ToAgent     string
	Task        string
}

// DelegateRequest is the typed intent for a delegation L→W: the lead L hands a task to a worker W branched off L's committed tip.
type DelegateRequest struct {
	FromSession string `json:"FromSession"`
	ToAgent     string `json:"ToAgent"`
	Task        string `json:"Task"`
	Role        string `json:"Role,omitempty"`
	Model       string `json:"Model,omitempty"`
}

// ReportRequest is a worker W's completion signal to its lead: W reports a summary and the coordinator delivers {session/<W> branch ref + summary} to W's parent.
type ReportRequest struct {
	FromSession string
	Summary     string
}

// MergeRequest is the typed intent for a merge L←W: the lead L aggregates worker W's committed branch (session/<W>) into L's own worktree via a real git merge.
type MergeRequest struct {
	FromSession string
	Worker      string
}

// SealRequest is a lead declaring how many workers its cohort expects, turning the best-effort join count into a deterministic barrier.
type SealRequest struct {
	FromSession string
	Expected    int
}

// FanOutRequest is a lead spawning a whole cohort in one signal: one worker per task, all children of FromSession off its committed tip, all provisioned from the single agent ToAgent.
type FanOutRequest struct {
	FromSession string
	ToAgent     string
	Tasks       []string
	Role        string
}

// RouteRequest is a lead handing off a task WITHOUT naming the agent: the host picks the best-matching agent deterministically (capability match) and delegates.
type RouteRequest struct {
	FromSession string
	Task        string
	Role        string
}

// Coordinator is the inter-session coordination port.
type Coordinator interface {
	Handoff(ctx context.Context, req HandoffRequest) (session string, err error)
	Delegate(ctx context.Context, req DelegateRequest) (worker string, err error)
	Report(ctx context.Context, req ReportRequest) (parent string, err error)
	Merge(ctx context.Context, req MergeRequest) (lead string, err error)
	Seal(ctx context.Context, req SealRequest) (lead string, err error)
	FanOut(ctx context.Context, req FanOutRequest) (spawned []string, err error)
	Route(ctx context.Context, req RouteRequest) (agent, session string, err error)
}
