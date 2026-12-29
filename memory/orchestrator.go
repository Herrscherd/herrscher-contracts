package memory

import (
	"context"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Orchestrator is the conversation-policy port: it decides how a turn is run.
type Orchestrator interface {
	Context(ctx context.Context) string
	Observe(ctx context.Context, p contracts.Prompt, reply string) error
	CurationHook
	Close() error
}
