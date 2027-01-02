package memory

import (
	"context"
)

// RecallLimit bounds the background recalled for one message: Items is how many memories are looked up and Tokens the cap of the text. A zero Items leaves the number to the orchestrator, and a zero Tokens leaves the text uncapped.
type RecallLimit struct {
	Items  int
	Tokens int
}

// LimitedContext is an OPTIONAL Orchestrator capability: the background recalled for the message being answered, within limit, with the nodes it was written from as CountedContext counts them.
type LimitedContext interface {
	ContextForWithin(ctx context.Context, message string, limit RecallLimit) (string, []Node)
}
