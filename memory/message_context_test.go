package memory

import (
	"context"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type fixedDigest struct{}

func (fixedDigest) Context(context.Context) string { return "digest" }

func (fixedDigest) Observe(context.Context, contracts.Prompt, string) error { return nil }

func (fixedDigest) Consolidate(context.Context) error { return nil }

func (fixedDigest) Close() error { return nil }

type targetedRecall struct {
	fixedDigest

	gotMessage string
	gotCap     int
}

func (r *targetedRecall) ContextFor(_ context.Context, message string, maxTokens int) string {
	r.gotMessage = message
	r.gotCap = maxTokens
	return "recalled for " + message
}

func TestMessageContextIsAbsentFromAnOrchestratorThatOnlyDigests(t *testing.T) {
	var orch Orchestrator = fixedDigest{}
	if _, ok := orch.(contracts.MessageContext); ok {
		t.Fatal("an orchestrator without ContextFor satisfies MessageContext")
	}
}

func TestMessageContextPassesTheMessageAndTheCap(t *testing.T) {
	recall := &targetedRecall{}
	var orch Orchestrator = recall
	targeted, ok := orch.(contracts.MessageContext)
	if !ok {
		t.Fatal("an orchestrator with ContextFor does not satisfy MessageContext")
	}
	if got := targeted.ContextFor(context.Background(), "deploy the api", 300); got != "recalled for deploy the api" {
		t.Fatalf("ContextFor = %q", got)
	}
	if recall.gotMessage != "deploy the api" || recall.gotCap != 300 {
		t.Fatalf("ContextFor received message %q and cap %d", recall.gotMessage, recall.gotCap)
	}
}
