package contracts

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

func TestSessionInfoJSONKeepsGoFieldNames(t *testing.T) {
	want := SessionInfo{
		Name:               "lead",
		Incarnation:        "inc-1",
		ChannelID:          "chan-9",
		Type:               "terminal",
		Gateways:           []string{"discord", "terminal"},
		Vendor:             "claude",
		Model:              "claude-opus-5",
		Effort:             "high",
		Project:            "herrscher",
		Dir:                "/w/lead",
		Archived:           true,
		Resumable:          true,
		LastTs:             "2026-11-03T10:00:00Z",
		ContextTokens:      4200,
		AutoCompactPercent: 92,
		ContextWindow:      400000,
		Language:           i18n.French,
	}
	const wantJSON = `{"Name":"lead","Incarnation":"inc-1","ChannelID":"chan-9","Type":"terminal","Gateways":["discord","terminal"],"Vendor":"claude","Model":"claude-opus-5","Effort":"high","Project":"herrscher","Dir":"/w/lead","Archived":true,"Resumable":true,"LastTs":"2026-11-03T10:00:00Z","ContextTokens":4200,"AutoCompactPercent":92,"ContextWindow":400000,"Language":2}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got SessionInfo
		err := json.Unmarshal(raw, &got)
		if err == nil && (got.Name != want.Name || got.ChannelID != want.ChannelID || len(got.Gateways) != len(want.Gateways) || got.ContextTokens != want.ContextTokens || got.ContextWindow != want.ContextWindow) {
			t.Fatalf("SessionInfo decoded to %+v, want %+v", got, want)
		}
		return got, err
	})
}

func TestSessionInfoWithoutLanguageDecodesToUnknown(t *testing.T) {
	const oldDaemonJSON = `{"Name":"lead","Vendor":"claude","ContextWindow":400000}`
	var got SessionInfo
	if err := json.Unmarshal([]byte(oldDaemonJSON), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Language != 0 {
		t.Fatalf("Language = %v from a message without the field, want the zero value", got.Language)
	}
	if got.ContextWindow != 400000 {
		t.Fatalf("the other fields decoded to %+v", got)
	}
}

func TestPromptJSONKeepsLanguageAsItsNumber(t *testing.T) {
	want := Prompt{Content: "bonjour", Author: "alice", ChannelID: "chan-9", Language: i18n.French, Outbox: "/w/out"}
	const wantJSON = `{"Content":"bonjour","Context":"","Author":"alice","MessageID":"","ChannelID":"chan-9","Attachments":null,"Language":2,"Outbox":"/w/out"}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got Prompt
		err := json.Unmarshal(raw, &got)
		if err == nil && got.Language != want.Language {
			t.Fatalf("Prompt decoded Language %v, want %v", got.Language, want.Language)
		}
		return got, err
	})
}

func TestPromptWithoutLanguageDecodesToUnknown(t *testing.T) {
	const oldHostJSON = `{"Content":"bonjour","Author":"alice"}`
	var got Prompt
	if err := json.Unmarshal([]byte(oldHostJSON), &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Language != 0 {
		t.Fatalf("Language = %v from a message without the field, want the zero value", got.Language)
	}
}

func TestScrollbackLineJSONKeepsGoFieldNames(t *testing.T) {
	want := ScrollbackLine{Role: "user", Text: "hello"}
	const wantJSON = `{"Role":"user","Text":"hello"}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got ScrollbackLine
		err := json.Unmarshal(raw, &got)
		if err == nil && got != want {
			t.Fatalf("ScrollbackLine decoded to %+v, want %+v", got, want)
		}
		return got, err
	})
}

func TestScrollbackNoticeJSONKeepsCode(t *testing.T) {
	want := ScrollbackLine{Role: "notice", Text: "The last message got no reply, send it again if needed.", Notice: &Notice{Code: CodeTurnInterrupted}}
	const wantJSON = `{"Role":"notice","Text":"The last message got no reply, send it again if needed.","Notice":{"code":47}}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got ScrollbackLine
		err := json.Unmarshal(raw, &got)
		if err == nil && (got.Notice == nil || got.Notice.Code != CodeTurnInterrupted || got.Notice.Args != nil) {
			t.Fatalf("ScrollbackLine notice decoded to %+v, want %+v", got.Notice, want.Notice)
		}
		return got, err
	})
}

func TestScrollbackLineTurnIDJSONRoundTrip(t *testing.T) {
	want := ScrollbackLine{Role: "assistant", Text: "ok", TurnID: "turn-8f31"}
	const wantJSON = `{"Role":"assistant","Text":"ok","TurnID":"turn-8f31"}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got ScrollbackLine
		err := json.Unmarshal(raw, &got)
		if err == nil && got != want {
			t.Fatalf("ScrollbackLine decoded to %+v, want %+v", got, want)
		}
		return got, err
	})
}

func TestScrollbackLinesOfOneTurnRoundTripWithTheirRoles(t *testing.T) {
	want := []ScrollbackLine{
		{Role: "user", Text: "bonjour", TurnID: "turn-8f31"},
		{Role: "assistant", Text: "salut", TurnID: "turn-8f31"},
	}
	const wantJSON = `[{"Role":"user","Text":"bonjour","TurnID":"turn-8f31"},{"Role":"assistant","Text":"salut","TurnID":"turn-8f31"}]`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got []ScrollbackLine
		err := json.Unmarshal(raw, &got)
		if err == nil && !slices.Equal(got, want) {
			t.Fatalf("lines of one turn decoded to %+v, want %+v", got, want)
		}
		return got, err
	})
}

func TestScrollbackLineWithoutTurnIDJSON(t *testing.T) {
	const oldJSON = `{"Role":"user","Text":"hello"}`
	var got ScrollbackLine
	if err := json.Unmarshal([]byte(oldJSON), &got); err != nil {
		t.Fatalf("unmarshal old format: %v", err)
	}
	if got.TurnID != "" {
		t.Fatalf("TurnID = %q from a line without the field, want the zero value", got.TurnID)
	}
	again, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(again) != oldJSON {
		t.Fatalf("old format re-marshalled as %s, want %s", again, oldJSON)
	}
}

func TestLocationJSONKeepsGoFieldNames(t *testing.T) {
	want := Location{Obsidian: "obsidian://open?vault=herrscher", File: "/vault/n.md"}
	const wantJSON = `{"Obsidian":"obsidian://open?vault=herrscher","File":"/vault/n.md"}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got Location
		err := json.Unmarshal(raw, &got)
		if err == nil && got != want {
			t.Fatalf("Location decoded to %+v, want %+v", got, want)
		}
		return got, err
	})
}

func TestOutboundFileJSONKeepsGoFieldNames(t *testing.T) {
	want := OutboundFile{Path: "/w/out/pixel.png", Name: "pixel.png", ContentType: "image/png"}
	const wantJSON = `{"Path":"/w/out/pixel.png","Name":"pixel.png","ContentType":"image/png"}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got OutboundFile
		err := json.Unmarshal(raw, &got)
		if err == nil && got != want {
			t.Fatalf("OutboundFile decoded to %+v, want %+v", got, want)
		}
		return got, err
	})
}

func TestCompactStatsJSONKeepsGoFieldNames(t *testing.T) {
	want := CompactStats{
		Stage:         "prune",
		Outcome:       CompactShort,
		Calls:         4,
		Kept:          2,
		Truncated:     1,
		Pruned:        1,
		Pinned:        0,
		CharsBefore:   900,
		CharsAfter:    300,
		TokensRemoved: 150,
		Requests:      0,
		RequestTokens: 0,
		Duration:      2 * time.Second,
	}
	const wantJSON = `{"Stage":"prune","Outcome":"short","Calls":4,"Kept":2,"Truncated":1,"Pruned":1,"Pinned":0,"CharsBefore":900,"CharsAfter":300,"TokensRemoved":150,"Requests":0,"RequestTokens":0,"Duration":2000000000}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got CompactStats
		err := json.Unmarshal(raw, &got)
		if err == nil && got != want {
			t.Fatalf("CompactStats decoded to %+v, want %+v", got, want)
		}
		return got, err
	})
}

func assertJSONRoundTrip(t *testing.T, value any, wantJSON string, decode func([]byte) (any, error)) {
	t.Helper()
	got, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(got) != wantJSON {
		t.Fatalf("wire JSON changed:\n got %s\nwant %s", got, wantJSON)
	}
	decoded, err := decode([]byte(wantJSON))
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	again, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("re-marshal: %v", err)
	}
	if string(again) != wantJSON {
		t.Fatalf("round trip changed the wire JSON:\n got %s\nwant %s", again, wantJSON)
	}
}

func TestSessionInfoBaseIsOmittedWhenUnset(t *testing.T) {
	encoded, err := json.Marshal(SessionInfo{Name: "s1"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, present := fields["Base"]; present {
		t.Fatalf("wire JSON = %s, want no Base key", encoded)
	}
}

func TestSessionInfoBaseRoundTripsWhenSet(t *testing.T) {
	const want = "origin/master"
	encoded, err := json.Marshal(SessionInfo{Name: "s1", Base: want})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if fields["Base"] != want {
		t.Fatalf("wire JSON = %s, want Base %q", encoded, want)
	}
	var back SessionInfo
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("unmarshal %s: %v", encoded, err)
	}
	if back.Base != want {
		t.Fatalf("Base = %q, want %q", back.Base, want)
	}
}

func TestSessionInfoWithoutBaseDecodesToEmptyAndStaysAbsent(t *testing.T) {
	const oldJSON = `{"Name":"s1","Vendor":"claude","ContextWindow":400000}`
	var got SessionInfo
	if err := json.Unmarshal([]byte(oldJSON), &got); err != nil {
		t.Fatalf("unmarshal old format: %v", err)
	}
	if got.Base != "" {
		t.Fatalf("Base = %q from a payload without the field, want the zero value", got.Base)
	}
	again, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var fields map[string]any
	if err := json.Unmarshal(again, &fields); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, present := fields["Base"]; present {
		t.Fatalf("re-marshalled old payload = %s, want no Base key", again)
	}
}
