package backend

import (
	"context"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// HistoryEditor is an OPTIONAL capability of a live backend instance: it reads the conversation the model sees on its next turn, and prunes tool calls from it in place.
type HistoryEditor interface {
	ReadHistory(ctx context.Context) (contracts.History, error)
	PruneHistory(ctx context.Context, edits []contracts.HistoryEdit) (contracts.PruneOutcome, error)
}
