package contracts

import (
	"encoding/json"
	"testing"
)

func TestEventResumeJSON(t *testing.T) {
	b, err := json.Marshal(Event{Body: ReplyEvent{Resume: "sid-1"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != `{"t":"reply","done":true,"resume":"sid-1"}` {
		t.Fatalf("marshal: got %s", got)
	}
	b, err = json.Marshal(Event{Body: ReplyEvent{}})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != `{"t":"reply","done":true}` {
		t.Fatalf("omitempty: got %s", got)
	}
}
