package contracts

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
		{"approval answer decision unknown", ApprovalAnswerEvent{Answer: ApprovalAnswer{ID: "ap-1", Decision: "bogus"}}},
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

func TestAMissingRequiredFieldIsRefusedAtWriteTime(t *testing.T) {
	for _, body := range []EventBody{
		StatusNoticeEvent{},
		NoticeEvent{},
		StatusCoordinationEvent{},
		SubagentEvent{},
		ApprovalAskEvent{},
		TurnFilesEvent{Files: []OutboundFile{{Name: "a.pdf"}}},
		ApprovalAnswerEvent{Answer: ApprovalAnswer{Decision: DecisionAllow}},
		CompactEvent{Trigger: TriggerManual},
		CompactProgressEvent{Line: "x"},
		CompactResultEvent{Note: "x"},
		CompactErrorEvent{Text: "x"},
		HistoryReadEvent{},
		HistoryEvent{Text: "x"},
		HistoryPruneEvent{Text: "x"},
		HistoryPrunedEvent{Text: "x"},
		HistoryErrorEvent{Failure: HistoryFailureOther},
		ContextProbeEvent{},
		ContextSizesEvent{},
	} {
		t.Run(fmt.Sprintf("%T", body), func(t *testing.T) {
			if _, err := json.Marshal(Event{Body: body}); !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("json.Marshal(%T) error = %v, want ErrInvalidEvent", body, err)
			}
		})
	}
}

func TestAMissingRequiredFieldIsRefusedAtReadTime(t *testing.T) {
	for name, wire := range map[string]string{
		"status notice":            `{"t":"status","notice":{"code":0}}`,
		"notice":                   `{"t":"notice","notice":{"code":0}}`,
		"status coordination":      `{"t":"status","coordination":{"kind":"","source_session":"s"}}`,
		"subagent":                 `{"t":"subagent","subagent":{"id":"","state":"running"}}`,
		"approval ask":             `{"t":"approval_ask","value":"{\"ID\":\"\",\"Tool\":\"Bash\",\"Subject\":\"ls\"}"}`,
		"approval answer id":       `{"t":"approval_answer","value":"{\"ID\":\"\",\"Decision\":\"allow\"}"}`,
		"approval answer decision": `{"t":"approval_answer","value":"{\"ID\":\"ap-1\"}"}`,
		"approval answer unknown":  `{"t":"approval_answer","value":"{\"ID\":\"ap-1\",\"Decision\":\"bogus\"}"}`,
		"compact":                  `{"t":"compact","value":"manual"}`,
		"compact progress":         `{"t":"compact_progress","text":"x"}`,
		"compact result":           `{"t":"compact_result","text":"x"}`,
		"compact error":            `{"t":"compact_error","text":"x"}`,
		"history read":             `{"t":"history_read"}`,
		"history":                  `{"t":"history","text":"x"}`,
		"history prune":            `{"t":"history_prune","text":"x"}`,
		"history pruned":           `{"t":"history_pruned","text":"x"}`,
		"history error":            `{"t":"history_error","value":"invalid_edit"}`,
		"context probe":            `{"t":"context_probe"}`,
		"context sizes":            `{"t":"context_sizes"}`,
		"turn files":               `{"t":"turn_files","value":"{\"files\":[{\"Name\":\"a.pdf\"}]}"}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodeEvent([]byte(wire)); !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("DecodeEvent(%s) error = %v, want ErrInvalidEvent", wire, err)
			}
		})
	}
}

func TestACallAnswerKeepsItsCallID(t *testing.T) {
	for _, body := range []EventBody{
		CompactProgressEvent{CallID: "c1", Line: "x"},
		CompactResultEvent{CallID: "c1", Note: "x"},
		CompactErrorEvent{CallID: "c1", Text: "x"},
		CompactErrorEvent{CallID: "c1", NoCompactor: true},
		HistoryEvent{CallID: "c1", Text: "x"},
		HistoryPrunedEvent{CallID: "c1", Text: "x"},
		HistoryErrorEvent{CallID: "c1", Failure: HistoryFailures()[0]},
	} {
		t.Run(fmt.Sprintf("%T", body), func(t *testing.T) {
			wire, err := json.Marshal(Event{Body: body})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(wire), `"who":"c1"`) {
				t.Fatalf("wire = %s, want the call id in who", wire)
			}
			got, err := DecodeEvent(wire)
			if err != nil {
				t.Fatal(err)
			}
			if got.Body != body {
				t.Fatalf("read back %#v, want %#v", got.Body, body)
			}
		})
	}
}
