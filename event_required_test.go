package contracts

import (
	"encoding/json"
	"errors"
	"reflect"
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
	} {
		t.Run(reflect.TypeOf(body).Name(), func(t *testing.T) {
			if _, err := json.Marshal(Event{Body: body}); !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("json.Marshal(%T) error = %v, want ErrInvalidEvent", body, err)
			}
		})
	}
}

func TestAMissingRequiredFieldIsRefusedAtReadTime(t *testing.T) {
	for name, wire := range map[string]string{
		"status notice":       `{"t":"status","notice":{"code":0}}`,
		"notice":              `{"t":"notice","notice":{"code":0}}`,
		"status coordination": `{"t":"status","coordination":{"kind":"","source_session":"s"}}`,
		"subagent":            `{"t":"subagent","subagent":{"id":"","state":"running"}}`,
		"approval ask":        `{"t":"approval_ask","value":"{\"ID\":\"\",\"Tool\":\"Bash\",\"Subject\":\"ls\"}"}`,
		"turn files":          `{"t":"turn_files","value":"{\"files\":[{\"Name\":\"a.pdf\"}]}"}`,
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
		t.Run(reflect.TypeOf(body).Name(), func(t *testing.T) {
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
			if !reflect.DeepEqual(got.Body, body) {
				t.Fatalf("read back %#v, want %#v", got.Body, body)
			}
		})
	}
}
