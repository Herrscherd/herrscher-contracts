package contracts

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEventCarriesTheSettledProject(t *testing.T) {
	b, err := json.Marshal(Event{Body: ReplyEvent{Project: "acme"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"project":"acme"`) {
		t.Fatalf("reply did not carry the project: %s", b)
	}
	var back Event
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	reply, ok := back.Body.(ReplyEvent)
	if !ok || reply.Project != "acme" {
		t.Fatalf("Project = %q, want %q", reply.Project, "acme")
	}
}

func TestEventWithoutAProjectStaysByteIdentical(t *testing.T) {
	b, err := json.Marshal(Event{Body: ReplyEvent{}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(b), `{"t":"reply","done":true}`; got != want {
		t.Fatalf("an unsettled reply marshalled to %s, want %s", got, want)
	}
}
