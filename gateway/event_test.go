package gateway

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestEventSinkIsOptionalCapability(t *testing.T) {
	var _ EventSink = sinkStub{}
	e := contracts.Event{Body: contracts.ChunkEvent{Text: "hi"}}
	if e.Body.Type() != contracts.EventChunk || bodyAs[contracts.ChunkEvent](t, e.Body).Text != "hi" {
		t.Fatalf("Event fields not wired: %+v", e)
	}
}

type sinkStub struct{}

func (sinkStub) Emit(contracts.Event) {}
