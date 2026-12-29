package memory

import (
	"encoding/json"
	"testing"
)

func TestLocationJSONKeepsGoFieldNames(t *testing.T) {
	want := Location{Link: "obsidian://open?vault=herrscher", File: "/vault/n.md"}
	const wantJSON = `{"Link":"obsidian://open?vault=herrscher","File":"/vault/n.md"}`
	assertJSONRoundTrip(t, want, wantJSON, func(raw []byte) (any, error) {
		var got Location
		err := json.Unmarshal(raw, &got)
		if err == nil && got != want {
			t.Fatalf("Location decoded to %+v, want %+v", got, want)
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
