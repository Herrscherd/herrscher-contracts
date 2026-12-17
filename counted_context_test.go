package contracts

import (
	"context"
	"testing"
)

type countedRecall struct {
	fixedDigest
}

func (countedRecall) ContextWithItems(context.Context) (string, []Node) {
	return "digest", []Node{{Key: "a"}, {Key: "b"}}
}

func (countedRecall) ContextForWithItems(_ context.Context, message string, _ int) (string, []Node) {
	return "recalled for " + message, []Node{{Key: "c"}}
}

func TestCountedContextIsAbsentFromAnOrchestratorThatOnlyDigests(t *testing.T) {
	var orch Orchestrator = fixedDigest{}
	if _, ok := orch.(CountedContext); ok {
		t.Fatal("an orchestrator without the item counts satisfies CountedContext")
	}
}

func TestCountedContextReturnsTheTextWithItsNodes(t *testing.T) {
	var orch Orchestrator = countedRecall{}
	counted, ok := orch.(CountedContext)
	if !ok {
		t.Fatal("an orchestrator with the item counts does not satisfy CountedContext")
	}
	text, nodes := counted.ContextWithItems(context.Background())
	if text != "digest" || len(nodes) != 2 {
		t.Fatalf("ContextWithItems = %q, %d nodes, want the digest with 2 nodes", text, len(nodes))
	}
	text, nodes = counted.ContextForWithItems(context.Background(), "deploy", 300)
	if text != "recalled for deploy" || len(nodes) != 1 {
		t.Fatalf("ContextForWithItems = %q, %d nodes, want the recall with 1 node", text, len(nodes))
	}
}
