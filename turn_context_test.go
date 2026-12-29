package contracts

import (
	"encoding/json"
	"testing"
)

func fullTurnContext() TurnContext {
	return TurnContext{
		Place:        TurnPlace{Platform: "Discord", PlatformKind: "discord", Server: "herrscher", Room: "general", RoomKind: RoomChannel},
		Speaker:      TurnSpeaker{Name: "jane", ID: "42"},
		Shared:       true,
		Opening:      true,
		Capabilities: []string{"dm", "reactions"},
		Recent:       []TurnMessage{{Author: "leo", Text: "hello"}},
		Quoted:       &TurnMessage{Author: "leo", Text: "earlier"},
		Mentions: []TurnMention{{
			Repo: "studio/game", Number: 12, Kind: MentionPullRequest, State: MentionOpen, Title: "fix the schema", Body: "why it broke",
			Checks: []TurnCheck{{Name: "build", State: MentionCheckFailed}},
		}},
		Playbook: "pr-job",
	}
}

func TestTurnContextKeepsItsWire(t *testing.T) {
	want := Event{Body: InputEvent{Who: "jane", Text: "salut", Turn: func() *TurnContext { turn := fullTurnContext(); return &turn }()}}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	const wire = `{"t":"input","who":"jane","text":"salut","turn":{"place":{"platform":"Discord","platform_kind":"discord","server":"herrscher","room":"general","room_kind":"channel"},"speaker":{"name":"jane","id":"42"},"shared":true,"opening":true,"capabilities":["dm","reactions"],"recent":[{"author":"leo","text":"hello"}],"quoted":{"author":"leo","text":"earlier"},"mentions":[{"repo":"studio/game","number":12,"kind":"pull","state":"open","title":"fix the schema","body":"why it broke","checks":[{"name":"build","state":"failed"}]}],"playbook":"pr-job"}}`
	if string(raw) != wire {
		t.Fatalf("wire JSON:\n got %s\nwant %s", raw, wire)
	}
	got, err := DecodeEvent(raw)
	if err != nil {
		t.Fatalf("DecodeEvent() error = %v", err)
	}
	again, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(again) != wire {
		t.Fatalf("decoded then re-encoded turn:\n got %s\nwant %s", again, wire)
	}
}

func TestTurnContextOmitsWhatItDoesNotKnow(t *testing.T) {
	raw, err := json.Marshal(Event{Body: InputEvent{Turn: &TurnContext{Speaker: TurnSpeaker{Name: "jane"}}}})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	const wire = `{"t":"input","turn":{"place":{},"speaker":{"name":"jane"}}}`
	if string(raw) != wire {
		t.Fatalf("wire JSON:\n got %s\nwant %s", raw, wire)
	}
}

func TestTurnMentionOmitsItsEmptyBodyAndChecks(t *testing.T) {
	raw, err := json.Marshal(TurnMention{Repo: "studio/game", Number: 7, Kind: MentionIssue, State: MentionClosed, Title: "crash on load"})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	const wire = `{"repo":"studio/game","number":7,"kind":"issue","state":"closed","title":"crash on load"}`
	if string(raw) != wire {
		t.Fatalf("wire JSON:\n got %s\nwant %s", raw, wire)
	}
}

func TestEventWithoutTurnHasNoTurnKey(t *testing.T) {
	raw, err := json.Marshal(Event{Body: InputEvent{Text: "salut"}})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	const wire = `{"t":"input","text":"salut"}`
	if string(raw) != wire {
		t.Fatalf("wire JSON:\n got %s\nwant %s", raw, wire)
	}
}
