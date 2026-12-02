package contracts

import "context"

// MessageContext is an OPTIONAL Orchestrator capability: the background recalled
// for the message being answered, within a token cap, instead of the fixed digest
// that Context returns. The host type-asserts it when a memory budget is set. An
// orchestrator that does not implement it keeps the fixed digest, and the host cuts
// that digest to the cap. Like Context it never fails the turn.
type MessageContext interface {
	// ContextFor returns the background recalled for message, estimated within
	// maxTokens. The host calls it only with a positive maxTokens. It returns ""
	// when nothing is recalled for the message.
	ContextFor(ctx context.Context, message string, maxTokens int) string
}
