package gateway

import (
	"context"
)

// TurnReactor is an OPTIONAL Orchestrator capability: it reacts to the model's reply after a turn, handling in-band memory markers (<recall> to search memory, <remember> to store a durable fact) and returning the reply with those markers stripped so the human never sees them.
type TurnReactor interface {
	React(ctx context.Context, reply string) string
}
