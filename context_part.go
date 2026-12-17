package contracts

// ContextPart names a block the host writes into the context of every turn, beside the prompt of the vendor it drives.
type ContextPart string

// The blocks the host injects into a turn.
const (
	ContextMemory       ContextPart = "memory"
	ContextSkills       ContextPart = "skills"
	ContextDelegation   ContextPart = "delegation"
	ContextCapabilities ContextPart = "capabilities"
	ContextIdentity     ContextPart = "identity"
	ContextTurn         ContextPart = "turn"
	// ContextSelfTools is the declarations of the herrscher MCP server a session gets, which the vendor sends with every turn.
	ContextSelfTools ContextPart = "self_tools"
)

// InjectedPart is the estimated size of one block the host injected into a turn.
type InjectedPart struct {
	Part   ContextPart `json:"part"`
	Tokens int         `json:"tokens"`
	// Items is the number of entries the block carries, zero when the block is not a list.
	Items int `json:"items,omitempty"`
}
