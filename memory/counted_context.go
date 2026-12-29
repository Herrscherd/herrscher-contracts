package memory

import (
	"context"
)

// CountedContext is an OPTIONAL Orchestrator capability: the text of Context or ContextFor with the nodes it was written from, where a node counts once as soon as one of its lines is in the text, so a host counts the memories it injects; an orchestrator without it gives an unknown count (Items absent).
type CountedContext interface {
	ContextWithItems(ctx context.Context) (string, []Node)
	ContextForWithItems(ctx context.Context, message string, maxTokens int) (string, []Node)
}
