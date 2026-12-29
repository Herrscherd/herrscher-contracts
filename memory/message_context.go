package memory

import (
	"context"
)

// MessageContext is an OPTIONAL Orchestrator capability: the background recalled for the message being answered, within a token cap, instead of the fixed digest that Context returns.
type MessageContext interface {
	ContextFor(ctx context.Context, message string, maxTokens int) string
}
