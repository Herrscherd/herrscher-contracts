package memory

import (
	"testing"
)

func TestLimitedContextIsAbsentFromAnOrchestratorThatTakesNoItemLimit(t *testing.T) {
	var orch Orchestrator = &targetedRecall{}
	if _, ok := orch.(LimitedContext); ok {
		t.Fatal("an orchestrator without an item limit satisfies LimitedContext")
	}
}
