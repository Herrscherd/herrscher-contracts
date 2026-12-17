package contracts

import (
	"context"
	"strings"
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

func TestCountedContextExposesBothMethodsWithTheirNodes(t *testing.T) {
	var orch Orchestrator = countedRecall{}
	counted, ok := orch.(CountedContext)
	if !ok {
		t.Fatal("an orchestrator with the item counts does not satisfy CountedContext")
	}
	text, nodes := counted.ContextWithItems(context.Background())
	if text != "digest" || nodeKeys(nodes) != "a,b" {
		t.Fatalf("ContextWithItems = %q with nodes %q, want the digest with nodes a,b", text, nodeKeys(nodes))
	}
	text, nodes = counted.ContextForWithItems(context.Background(), "deploy", 300)
	if text != "recalled for deploy" || nodeKeys(nodes) != "c" {
		t.Fatalf("ContextForWithItems = %q with nodes %q, want the recall with node c", text, nodeKeys(nodes))
	}
}

func nodeKeys(nodes []Node) string {
	keys := make([]string, 0, len(nodes))
	for _, node := range nodes {
		keys = append(keys, node.Key)
	}
	return strings.Join(keys, ",")
}
