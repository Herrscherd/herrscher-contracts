package contracts

import (
	"errors"
	"testing"
)

func TestDecodeEventReadsTurnSummary(t *testing.T) {
	event, err := DecodeEvent([]byte(`{"t":"reply","done":true,"summary":{"files":3,"tests":"passed","duration_ms":1200,"ready_to_push":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if event.Summary == nil || *event.Summary.Files != 3 || event.Summary.Tests != TestsPassed || *event.Summary.DurationMs != 1200 || !event.Summary.ReadyToPush {
		t.Fatalf("summary = %+v", event.Summary)
	}
}

func TestDecodeEventWithoutSummaryLeavesItUnset(t *testing.T) {
	event, err := DecodeEvent([]byte(`{"t":"reply","done":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if event.Summary != nil {
		t.Fatalf("summary = %+v, want none", event.Summary)
	}
}

func TestDecodeEventRefusesAnInvalidSummary(t *testing.T) {
	for _, raw := range []string{
		`{"t":"reply","summary":{"tests":"skipped"}}`,
		`{"t":"reply","summary":{"files":-1}}`,
		`{"t":"reply","summary":{"duration_ms":-5}}`,
	} {
		if _, err := DecodeEvent([]byte(raw)); !errors.Is(err, ErrInvalidEvent) {
			t.Errorf("DecodeEvent(%s) = %v, want ErrInvalidEvent", raw, err)
		}
	}
}
