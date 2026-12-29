package gateway

import (
	"encoding/json"
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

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
	want := ScrollbackLine{Role: "notice", Text: "The last message got no reply, send it again if needed.", Notice: &contracts.Notice{Code: contracts.CodeTurnInterrupted}}
	const wantJSON = `{"Role":"notice","Text":"The last message got no reply, send it again if needed.","Notice":{"code":47}}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got ScrollbackLine
		err := json.Unmarshal(raw, &got)
		if err == nil && (got.Notice == nil || got.Notice.Code != contracts.CodeTurnInterrupted || got.Notice.Args != nil) {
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
