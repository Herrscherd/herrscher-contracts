package memory

import (
	"testing"
)

func TestCountedContextIsAbsentFromAnOrchestratorThatOnlyDigests(t *testing.T) {
	var orch Orchestrator = fixedDigest{}
	if _, ok := orch.(CountedContext); ok {
		t.Fatal("an orchestrator without the item counts satisfies CountedContext")
	}
}
