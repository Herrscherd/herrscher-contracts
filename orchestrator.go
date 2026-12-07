package contracts

import "context"

// Orchestrator is the conversation-policy port: it decides how a turn is run.
type Orchestrator interface {
	Context(ctx context.Context) string
	Observe(ctx context.Context, p Prompt, reply string) error
	CurationHook
	Close() error
}
