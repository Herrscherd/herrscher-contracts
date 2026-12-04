package protocol_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/internal/schemagen"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

const schemaFile = "../schema/protocol.schema.json"

func compiledSchema(t *testing.T) *jsonschema.Compiler {
	t.Helper()
	data, err := os.ReadFile(schemaFile)
	if err != nil {
		t.Fatalf("read %s: %v", schemaFile, err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("parse %s: %v", schemaFile, err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemagen.ID, doc); err != nil {
		t.Fatalf("add schema resource: %v", err)
	}
	return compiler
}

func validatorFor(t *testing.T, compiler *jsonschema.Compiler, definition string) *jsonschema.Schema {
	t.Helper()
	schema, err := compiler.Compile(schemagen.ID + "#/$defs/" + definition)
	if err != nil {
		t.Fatalf("compile %s: %v", definition, err)
	}
	return schema
}

func wireValue(t *testing.T, payload any) any {
	t.Helper()
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal %T: %v", payload, err)
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal %T: %v", payload, err)
	}
	return decoded
}

func TestEveryMessageExampleValidatesAgainstSchema(t *testing.T) {
	compiler := compiledSchema(t)
	for definition, examples := range messageExamples() {
		schema := validatorFor(t, compiler, definition)
		for _, example := range examples {
			if err := schema.Validate(wireValue(t, example)); err != nil {
				t.Errorf("%s example %+v: %v", definition, example, err)
			}
		}
	}
}

func TestEveryEventTypeHasAnExample(t *testing.T) {
	examples := messageExamples()["EventFrame"]
	seen := make(map[string]bool)
	for _, example := range examples {
		frame, ok := example.(protocol.EventFrame)
		if !ok {
			t.Fatalf("EventFrame example is %T", example)
		}
		seen[frame.T] = true
	}
	for _, eventType := range protocol.EventTypes {
		if !seen[eventType] {
			t.Errorf("event type %q has no example", eventType)
		}
	}
}

func TestEmbeddedValuesValidateAgainstTheirSchema(t *testing.T) {
	compiler := compiledSchema(t)
	for _, event := range messageExamples()["EventFrame"] {
		frame := event.(protocol.EventFrame)
		definition, embedded := embeddedDefinitions[frame.T]
		if !embedded {
			continue
		}
		var inner any
		if err := json.Unmarshal([]byte(frame.Value), &inner); err != nil {
			t.Fatalf("value of %s is not JSON: %v", frame.T, err)
		}
		if err := validatorFor(t, compiler, definition).Validate(inner); err != nil {
			t.Errorf("value of %s: %v", frame.T, err)
		}
	}
}

func TestSchemaRefusesWhatTheProtocolRefuses(t *testing.T) {
	compiler := compiledSchema(t)
	frame := validatorFor(t, compiler, "EventFrame")
	response := validatorFor(t, compiler, "CommandResponse")
	cases := map[string]struct {
		schema *jsonschema.Schema
		value  any
	}{
		"unknown event type":         {frame, map[string]any{"t": "history_read", "session": "s"}},
		"unknown gap value":          {frame, map[string]any{"t": "gap", "session": "s", "value": "lost"}},
		"bare compaction trigger":    {frame, map[string]any{"t": "compaction_done", "session": "s", "value": "manual"}},
		"non numeric backend notice": {frame, map[string]any{"t": "backend_notice", "session": "s", "value": "x"}},
		"other protocol version":     {response, map[string]any{"protocol": 2, "ok": "done"}},
		"unknown error code":         {response, map[string]any{"protocol": 1, "err": "x", "code": "boom"}},
	}
	for name, tc := range cases {
		if err := tc.schema.Validate(tc.value); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

var embeddedDefinitions = map[string]string{
	protocol.EventCompactionDone:   "CompactionDone",
	protocol.EventCompactionFailed: "CompactionFailure",
	protocol.EventApprovalAsk:      "ApprovalRequest",
}

func messageExamples() map[string][]any {
	okText := "done"
	errText := "no such session"
	since := uint64(7)
	return map[string][]any{
		"CommandRequest": {
			protocol.CommandRequest{Argv: []string{"session", "list", "--json"}, Token: "token", Lang: "fr"},
		},
		"CommandResponse": {
			protocol.CommandResponse{Protocol: protocol.Version, Ok: &okText},
			protocol.CommandResponse{Protocol: protocol.Version, Err: &errText, Code: protocol.ErrorCommandFailed, Output: "partial"},
			protocol.CommandResponse{Protocol: protocol.Version, Err: &errText, Code: protocol.ErrorMalformedRequest},
		},
		"EventCursor": {
			protocol.EventCursor{Session: "alice"},
			protocol.EventCursor{Session: "alice", Since: &since},
		},
		"EventFrame":      eventExamples(),
		"ApprovalRequest": {contracts.ApprovalRequest{ID: "ap1", Tool: "Bash", Subject: "rm -rf build"}},
		"ApprovalAnswer": {
			contracts.ApprovalAnswer{ID: "ap1", Decision: contracts.DecisionAllow, Reason: "approved by policy"},
			contracts.ApprovalAnswer{ID: "ap1", Decision: contracts.DecisionDeny, Reason: "timed out", Refusal: contracts.RefusalDeadline},
		},
	}
}

func eventExamples() []any {
	stamp := func(event contracts.Event) any {
		return protocol.EventFrame{Event: event, Session: "alice", Seq: 1}
	}
	return []any{
		stamp(contracts.Event{T: protocol.EventChunk, Text: "reading envfile.go"}),
		stamp(contracts.Event{T: protocol.EventThinking, Text: "planning"}),
		stamp(contracts.Event{T: protocol.EventStatus, Text: "reading envfile.go", Tokens: 120}),
		stamp(contracts.Event{T: protocol.EventToolDone, ToolCall: &contracts.ToolCall{ID: "call-1", Tool: "Read", State: contracts.ToolCallSucceeded, OutputBytes: intPtr(512)}}),
		stamp(contracts.Event{T: protocol.EventTodos, Todos: []contracts.TodoItem{{Text: "write the schema", State: "doing"}}}),
		stamp(contracts.Event{T: protocol.EventSubagent, Subagent: &contracts.Subagent{ID: "sub-1", Name: "reviewer", State: "running"}}),
		stamp(contracts.Event{T: protocol.EventReset}),
		stamp(contracts.Event{T: protocol.EventReply, Text: "done", Done: true, Cost: 0.0042, Tokens: 900, TokensIn: 4200, Models: []contracts.ModelUsage{{Model: "claude", In: 4200, Out: 900}}}),
		stamp(contracts.Event{T: protocol.EventReply, Text: "the backend failed", Done: true, Outcome: contracts.TurnFailed}),
		stamp(contracts.Event{T: protocol.EventAbandoned}),
		stamp(contracts.Event{T: protocol.EventClosed, Value: protocol.ClosedRenamed, Text: "bob"}),
		stamp(contracts.Event{T: protocol.EventNotice, Text: "session created"}),
		stamp(contracts.Event{T: protocol.EventBackendNotice, Value: "42"}),
		stamp(contracts.Event{T: protocol.EventInput, Who: "terminal", Text: "apply them"}),
		stamp(contracts.Event{T: protocol.EventHuman, Who: "alice", Text: "refactor the env loader"}),
		stamp(contracts.Event{T: protocol.EventPaused}),
		stamp(contracts.Event{T: protocol.EventInterrupt}),
		stamp(contracts.Event{T: protocol.EventPick, Value: "2"}),
		stamp(contracts.Event{T: protocol.EventLanguage, Value: "fr"}),
		stamp(contracts.Event{T: protocol.EventMenu, Text: "choose a model", Value: `{"choices":[]}`}),
		stamp(contracts.Event{T: protocol.EventApproval, Value: "ap1", Text: "2026-12-04T10:00:00Z"}),
		stamp(contracts.Event{T: protocol.EventApprovalRisk, Value: "ap1", Text: "high"}),
		stamp(contracts.Event{T: protocol.EventApprovalSubject, Value: "ap1", Text: "rm -rf build"}),
		stamp(contracts.Event{T: protocol.EventApprovalAsk, Value: encoded(contracts.ApprovalRequest{ID: "ap1", Tool: "Bash", Subject: "rm -rf build"})}),
		stamp(contracts.Event{T: protocol.EventApprovalAnswer, Value: "ap1", Text: "allow"}),
		stamp(contracts.Event{T: protocol.EventCompactNow}),
		stamp(contracts.Event{T: protocol.EventCompactionStarted, Value: contracts.TriggerManual.String(), Tokens: 180000}),
		stamp(contracts.Event{T: protocol.EventCompactionDone, Value: encoded(protocol.CompactionDone{Trigger: contracts.TriggerManual.String()}), Text: "compacted", Tokens: 40000}),
		stamp(contracts.Event{T: protocol.EventCompactionFailed, Value: encoded(protocol.CompactionFailure{Trigger: contracts.TriggerAutomatic.String(), Reason: protocol.CompactReasonHistoryTimeout})}),
		stamp(contracts.Event{T: protocol.EventOutboundFiles, Value: "report.md"}),
		stamp(contracts.Event{T: protocol.EventGap, Value: protocol.GapExpired}),
		stamp(contracts.Event{T: protocol.EventCaughtUp, Value: protocol.CaughtUpIdle}),
	}
}

func encoded(payload any) string {
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func intPtr(v int) *int {
	return &v
}
