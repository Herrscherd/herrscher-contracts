package backend

import (
	"context"
	"errors"
	"fmt"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// CompactStageBackend is the reserved stage name for the session's own backend compaction.
const CompactStageBackend = "backend"

// CompactStage is one step of a compaction stack: the name it is configured under, and the Compactor that runs it.
type CompactStage struct {
	Name      string
	Compactor Compactor
}

// ErrNoCompactStage is returned by [RunCompactStack] when it is given no stage.
var ErrNoCompactStage = errors.New("no compaction stage")

// ErrNilCompactor is returned by [RunCompactStack] when a stage has no Compactor.
var ErrNilCompactor = errors.New("nil compactor")

// RunCompactStack runs stages in order against req, and returns the result of the last stage that ran.
func RunCompactStack(ctx context.Context, stages []CompactStage, req CompactRequest, onEvent func(Event)) (CompactResult, error) {
	if len(stages) == 0 {
		return CompactResult{}, ErrNoCompactStage
	}
	if onEvent == nil {
		onEvent = dropEvent
	}
	req.UsageMeasured = req.UsageMeasured && req.TokenLimit > 0
	var result CompactResult
	var stats []contracts.CompactStats
	for _, stage := range stages {
		var err error
		result, err = runCompactStage(ctx, stage, req, onEvent)
		stats = appendStats(stats, result.Stats)
		if err != nil {
			return CompactResult{StageStats: stats}, fmt.Errorf("compaction stage %q: %w", stage.Name, err)
		}
		if result.Done {
			break
		}
		if result.TokensMeasured {
			req.TokensUsed = result.TokensAfter
			req.UsageMeasured = req.TokenLimit > 0
		}
	}
	result.StageStats = stats
	return result, nil
}

func dropEvent(Event) {}

func runCompactStage(ctx context.Context, stage CompactStage, req CompactRequest, onEvent func(Event)) (CompactResult, error) {
	if err := ctx.Err(); err != nil {
		return CompactResult{}, err
	}
	if stage.Compactor == nil {
		return CompactResult{}, ErrNilCompactor
	}
	result, err := stage.Compactor.Compact(ctx, req, onEvent)
	result.Stats = namedStats(result.Stats, stage.Name)
	return result, err
}

func namedStats(stats *contracts.CompactStats, name string) *contracts.CompactStats {
	if stats == nil || stats.Stage != "" {
		return stats
	}
	named := *stats
	named.Stage = name
	return &named
}

func appendStats(stats []contracts.CompactStats, measured *contracts.CompactStats) []contracts.CompactStats {
	if measured == nil {
		return stats
	}
	return append(stats, *measured)
}
