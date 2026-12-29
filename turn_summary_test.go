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
	summary := bodyAs[ReplyEvent](t, event.Body).Summary
	if summary == nil || *summary.Files != 3 || summary.Tests != TestsPassed || *summary.DurationMs != 1200 || !summary.ReadyToPush {
		t.Fatalf("summary = %+v", summary)
	}
}

func TestDecodeEventWithoutSummaryLeavesItUnset(t *testing.T) {
	event, err := DecodeEvent([]byte(`{"t":"reply","done":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if summary := bodyAs[ReplyEvent](t, event.Body).Summary; summary != nil {
		t.Fatalf("summary = %+v, want none", summary)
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
