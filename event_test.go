package contracts

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEventJSONLegacyPayloadIsUnchanged(t *testing.T) {
	e := Event{Body: ReplyEvent{Text: "done", Spend: Spend{Cost: 0.0042}}}

	got, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal legacy event: %v", err)
	}
	const want = `{"t":"reply","text":"done","done":true,"cost":0.0042}`
	if string(got) != want {
		t.Fatalf("legacy JSON changed:\n got %s\nwant %s", got, want)
	}
}

func TestEventJSONPreservesCoordinationOutcome(t *testing.T) {
	want := Event{Body: StatusCoordinationEvent{Coordination: &CoordinationEvent{
		Kind: "delegated", SourceSession: "lead",
		TargetSession: "lead-roblox-scripter", Agent: "roblox-scripter",
	}}}
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Event
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	gotBody, ok := got.Body.(StatusCoordinationEvent)
	wantBody, wantOK := want.Body.(StatusCoordinationEvent)
	if !ok || !wantOK || *gotBody.Coordination != *wantBody.Coordination {
		t.Fatalf("coordination mismatch: got %+v want %+v", got.Body, want.Body)
	}
}

func TestEventJSONPreservesTurnIdentity(t *testing.T) {
	want := Event{
		Body:               ReplyEvent{Text: "done"},
		SessionIncarnation: "session-42-v3",
		TurnID:             "turn-8f31",
		Agent:              "reviewer",
	}

	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal enriched event: %v", err)
	}
	const wantJSON = `{"t":"reply","text":"done","done":true,"session_incarnation":"session-42-v3","turn_id":"turn-8f31","agent":"reviewer"}`
	if string(encoded) != wantJSON {
		t.Fatalf("enriched JSON mismatch:\n got %s\nwant %s", encoded, wantJSON)
	}

	var got Event
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("unmarshal enriched event: %v", err)
	}
	if bodyAs[ReplyEvent](t, got.Body).Text != "done" || got.SessionIncarnation != want.SessionIncarnation || got.TurnID != want.TurnID || got.Agent != want.Agent {
		t.Fatalf("turn identity was not preserved:\n got %+v\nwant %+v", got, want)
	}
}

func TestEventDelegatedIsOmittedWhenFalseAndRoundTripsWhenTrue(t *testing.T) {
	legacy, err := json.Marshal(Event{Body: HumanEvent{Who: "alice", Text: "hi"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(legacy), `"delegated"`) {
		t.Fatalf("a false delegated must be omitted: %s", legacy)
	}

	encoded, err := json.Marshal(Event{Body: HumanEvent{Who: "lead", Text: "inventory the clients", Delegated: true}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"delegated":true`) {
		t.Fatalf("delegated is missing from the wire: %s", encoded)
	}
	got, err := DecodeEvent(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bodyAs[HumanEvent](t, got.Body).Delegated {
		t.Fatalf("delegated did not survive the round trip: %+v", got)
	}
}

func TestEventSinkIsOptionalCapability(t *testing.T) {
	var _ EventSink = sinkStub{}
	e := Event{Body: ChunkEvent{Text: "hi"}}
	if e.Body.Type() != EventChunk || bodyAs[ChunkEvent](t, e.Body).Text != "hi" {
		t.Fatalf("Event fields not wired: %+v", e)
	}
}

type sinkStub struct{}

func (sinkStub) Emit(Event) {}

func TestEventCarriesTokenBreakdown(t *testing.T) {
	e := Event{Body: ReplyEvent{Spend: Spend{Cost: 0.004, Tokens: 55, TokensIn: 30, CacheRead: 12, CacheCreate: 3}}}
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var got Event
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	spend := bodyAs[ReplyEvent](t, got.Body).Spend
	if spend.TokensIn != 30 || spend.CacheRead != 12 || spend.CacheCreate != 3 {
		t.Fatalf("token breakdown lost: %+v", got)
	}
}

func TestEventJSONCarriesTheHandoffSenderAndTheAuthorIdentifier(t *testing.T) {
	raw, err := json.Marshal(Event{Body: InputEvent{Who: "Ana", AuthorID: "42", From: "alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	for _, want := range []string{`"from":"alpha"`, `"author_id":"42"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("wire %s lacks %s", got, want)
		}
	}
	raw, err = json.Marshal(Event{Body: InputEvent{Who: "Ana"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "from") || strings.Contains(string(raw), "author_id") {
		t.Fatalf("wire %s carries an unknown sender or author", raw)
	}
}
