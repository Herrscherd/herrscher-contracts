package gateway

import (
	"context"
	"errors"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// SessionControl is the neutral seam by which a gateway drives the running hub's session lifecycle.
type SessionControl interface {
	Dispatch(ctx context.Context, args []string) (contracts.Result, error)
	// Create starts a session and returns a refused access as an error from [contracts.AccessRefused], which a gateway renders with CodeAccessRefused, and [ErrStaySilent] for a message left unanswered.
	Create(ctx context.Context, spec CreateSession) (contracts.Result, error)
	Close(ctx context.Context, name string, force bool) (contracts.Result, error)
	Sessions() []contracts.SessionInfo
	Scrollback(name string) []ScrollbackLine
	Resume(name string) error
	Interrupt(name string) bool
	Submit(name string, in Inbound) bool
	// Send delivers a message to a session and returns a refused access as an error from [contracts.AccessRefused], which a gateway renders with CodeAccessRefused, and [ErrStaySilent] for a message left unanswered.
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
	Role   string            `json:"Role"`
	Text   string            `json:"Text"`
	Notice *contracts.Notice `json:"Notice,omitempty"`
	TurnID string            `json:"TurnID,omitempty"`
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

// ErrNoSession is returned by SessionControl.Send when no live session carries the name, so the gateway may forget its binding.
var ErrNoSession = errors.New("no such session")

// SessionControlReceiver is the opt-in seam by which a gateway receives the hub's SessionControl.
type SessionControlReceiver interface {
	BindSessionControl(SessionControl)
}
