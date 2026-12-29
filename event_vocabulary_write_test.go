package contracts

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestClosedVocabularyIsRefusedAtWriteTime(t *testing.T) {
	cases := []struct {
		name string
		body EventBody
	}{
		{"closed reason", ClosedEvent{Reason: "bogus"}},
		{"approval risk empty", ApprovalRiskEvent{Risk: ""}},
		{"approval risk unknown", ApprovalRiskEvent{Risk: "bogus"}},
		{"approval outcome empty", ApprovalAnsweredEvent{Outcome: ""}},
		{"approval outcome unknown", ApprovalAnsweredEvent{Outcome: "bogus"}},
		{"compaction started trigger unknown", CompactionStartedEvent{Trigger: CompactTrigger(99)}},
		{"compaction done trigger unknown", CompactionDoneEvent{Trigger: CompactTrigger(99)}},
		{"compaction failed trigger unknown", CompactionFailedEvent{Trigger: CompactTrigger(99)}},
		{"compaction failed reason unknown", CompactionFailedEvent{Trigger: TriggerManual, Reason: "bogus"}},
		{"gap reason empty", GapEvent{Reason: ""}},
		{"gap reason unknown", GapEvent{Reason: "bogus"}},
		{"caught up state empty", CaughtUpEvent{State: ""}},
		{"caught up state unknown", CaughtUpEvent{State: "bogus"}},
		{"error code empty", ErrorEvent{Code: ""}},
		{"error code unknown", ErrorEvent{Code: "bogus"}},
		{"compact trigger zero", CompactEvent{Trigger: 0}},
		{"compact trigger unknown", CompactEvent{Trigger: CompactTrigger(99)}},
		{"history failure empty", HistoryErrorEvent{Failure: ""}},
		{"history failure unknown", HistoryErrorEvent{Failure: "bogus"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := json.Marshal(Event{Body: tc.body})
			if !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("json.Marshal(%T) error = %v, want ErrInvalidEvent", tc.body, err)
			}
		})
	}
}

func TestClosedReasonEmptyIsAcceptedAtWriteTime(t *testing.T) {
	if _, err := json.Marshal(Event{Body: ClosedEvent{}}); err != nil {
		t.Fatalf("json.Marshal(ClosedEvent{}) error = %v", err)
	}
}
