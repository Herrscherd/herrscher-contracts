package protocol_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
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
	compiler.AssertContent()
	if err := compiler.AddResource(schemagen.SchemaID, doc); err != nil {
		t.Fatalf("add schema resource: %v", err)
	}
	return compiler
}

func validatorFor(t *testing.T, compiler *jsonschema.Compiler, definition string) *jsonschema.Schema {
	t.Helper()
	schema, err := compiler.Compile(schemagen.SchemaID + "#/$defs/" + definition)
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

func TestHubApprovalAnswerExampleCarriesARefusalNotACode(t *testing.T) {
	examples := messageExamples()["HubApprovalAnswer"]
	if len(examples) == 0 {
		t.Fatal("no HubApprovalAnswer example: the refusal shape is unguarded")
	}
	for _, example := range examples {
		answer, ok := example.(contracts.ApprovalAnswer)
		if !ok {
			t.Fatalf("example %T, want contracts.ApprovalAnswer", example)
		}
		if answer.Refusal != contracts.RefusalInvalid {
			t.Errorf("Refusal %q, want %q: the refusal of another protocol version travels in Refusal", answer.Refusal, contracts.RefusalInvalid)
		}
		if answer.Reason == "" || strings.Contains(answer.Reason, ".") {
			t.Errorf("Reason %q, want text for the person, not a dotted key", answer.Reason)
		}
		if _, err := contracts.ParseApprovalRefusal(answer.Reason); err == nil {
			t.Errorf("Reason %q names a refusal code: codes travel in Refusal", answer.Reason)
		}
	}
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
	seen := make(map[string]bool)
	for _, example := range messageExamples()["EventFrame"] {
		frame, ok := example.(protocol.EventFrame)
		if !ok {
			t.Fatalf("EventFrame example is %T", example)
		}
		seen[frame.T] = true
	}
	for _, eventType := range protocol.EventTypes() {
		if !seen[eventType] {
			t.Errorf("event type %q has no example", eventType)
		}
	}
}

func TestEmbeddedValuesValidateAgainstTheirSchema(t *testing.T) {
	compiler := compiledSchema(t)
	for _, example := range messageExamples()["EventFrame"] {
		frame, ok := example.(protocol.EventFrame)
		if !ok {
			t.Fatalf("EventFrame example is %T", example)
		}
		definition, embedded := embeddedDefinitions()[frame.T]
		if !embedded {
			continue
		}
		if err := validateEmbedded(t, compiler, definition, frame.Value); err != nil {
			t.Errorf("value of %s: %v", frame.T, err)
		}
	}
}

func validateEmbedded(t *testing.T, compiler *jsonschema.Compiler, definition, value string) error {
	t.Helper()
	var inner any
	if err := json.Unmarshal([]byte(value), &inner); err != nil {
		return err
	}
	return validatorFor(t, compiler, definition).Validate(inner)
}

func TestSchemaRefusesWhatTheProtocolRefuses(t *testing.T) {
	compiler := compiledSchema(t)
	frame := validatorFor(t, compiler, "EventFrame")
	response := validatorFor(t, compiler, "CommandResponse")
	cases := map[string]struct {
		schema *jsonschema.Schema
		value  any
	}{
		"unknown event type":                     {frame, eventFrame(map[string]any{"t": "history_seen", "session": "s"})},
		"unknown gap value":                      {frame, eventFrame(map[string]any{"t": "gap", "session": "s", "value": "lost"})},
		"bare compaction trigger":                {frame, eventFrame(map[string]any{"t": "compaction_done", "session": "s", "value": "manual"})},
		"non numeric backend notice":             {frame, eventFrame(map[string]any{"t": "backend_notice", "session": "s", "value": "x"})},
		"unknown compact trigger":                {frame, eventFrame(map[string]any{"t": "compact", "session": "s", "value": "bogus"})},
		"unknown history failure":                {frame, eventFrame(map[string]any{"t": "history_error", "session": "s", "value": "boom"})},
		"unknown error event code":               {frame, eventFrame(map[string]any{"t": "error", "session": "s", "value": "boom"})},
		"frame without version":                  {frame, map[string]any{"t": "chunk", "session": "s"}},
		"event frame of another version":         {frame, map[string]any{"protocol": 1, "t": "chunk", "session": "s"}},
		"bridge event on the socket":             {frame, eventFrame(map[string]any{"t": "history_read", "session": "s"})},
		"compact result on the socket":           {frame, eventFrame(map[string]any{"t": "compact_result", "session": "s"})},
		"command code on the socket":             {frame, eventFrame(map[string]any{"t": "error", "session": "s", "value": "command_failed"})},
		"approval refusal on the socket":         {frame, eventFrame(map[string]any{"t": "error", "session": "s", "value": "invalid"})},
		"other protocol version":                 {response, map[string]any{"protocol": 1, "ok": "done"}},
		"unknown error code":                     {response, map[string]any{"protocol": protocol.Version, "err": "x", "code": "boom"}},
		"event error code in a command response": {response, map[string]any{"protocol": protocol.Version, "err": "x", "code": "malformed_cursor"}},
		"approval refusal in a command response": {response, map[string]any{"protocol": protocol.Version, "err": "x", "code": "invalid"}},
		"event frame in a command response":      {response, map[string]any{"protocol": protocol.Version, "t": "chunk", "session": "s"}},
		"command code on the approval socket":    {validatorFor(t, compiler, "ApprovalAnswer"), map[string]any{"ID": "ap1", "Decision": "deny", "Reason": "", "Refusal": "malformed_request", "protocol": protocol.Version}},
		"approval answer without version":        {validatorFor(t, compiler, "ApprovalAnswer"), map[string]any{"ID": "ap1", "Decision": "allow", "Reason": ""}},
		"approval answer of another version":     {validatorFor(t, compiler, "ApprovalAnswer"), map[string]any{"ID": "ap1", "Decision": "allow", "Reason": "", "protocol": 1}},
		"approval request of another version":    {validatorFor(t, compiler, "ApprovalRequest"), map[string]any{"ID": "ap1", "Tool": "Bash", "Subject": "x", "protocol": 1}},
		"approval request without version":       {validatorFor(t, compiler, "ApprovalRequest"), map[string]any{"ID": "ap1", "Tool": "Bash", "Subject": "x"}},
		"hub approval answer of another version": {validatorFor(t, compiler, "HubApprovalAnswer"), map[string]any{"ID": "ap1", "Decision": "allow", "Reason": "", "protocol": 1}},
		"hub approval ask without version":       {validatorFor(t, compiler, "HubApprovalAsk"), map[string]any{"ID": "ap1", "Tool": "Bash", "Subject": "x"}},
		"approval outcome outside the set":       {frame, eventFrame(map[string]any{"t": "approval_answered", "session": "s", "value": "ap1", "text": "maybe"})},
		"approval answered without outcome":      {frame, eventFrame(map[string]any{"t": "approval_answered", "session": "s", "value": "ap1"})},
		"queue event without operation":          {frame, eventFrame(map[string]any{"t": "queue", "session": "s", "value": "q1"})},
		"queue event with empty identifier":      {frame, eventFrame(map[string]any{"t": "queue", "session": "s", "value": "", "queue": map[string]any{"op": "added"}})},
		"queue event with empty payload":         {frame, eventFrame(map[string]any{"t": "queue", "session": "s", "value": "q1", "queue": make(map[string]any)})},
		"queue event without session":            {frame, eventFrame(map[string]any{"t": "queue", "value": "q1", "queue": map[string]any{"op": "added"}})},
		"queue operation outside the set":        {frame, eventFrame(map[string]any{"t": "queue", "session": "s", "value": "q1", "queue": map[string]any{"op": "moved"}})},
		"queue event without message identifier": {frame, eventFrame(map[string]any{"t": "queue", "session": "s", "queue": map[string]any{"op": "added"}})},
		"cursor with an empty session":           {validatorFor(t, compiler, "EventCursor"), map[string]any{"session": ""}},
		"cursor without a session":               {validatorFor(t, compiler, "EventCursor"), map[string]any{"since": 3}},
		"capitalised approval field":             {validatorFor(t, compiler, "ApprovalAnswer"), map[string]any{"ID": "ap1", "Decision": "allow", "Reason": "", "Note": "x", "protocol": protocol.Version}},
		"unknown approval refusal":               {validatorFor(t, compiler, "ApprovalAnswer"), map[string]any{"ID": "ap1", "Decision": "deny", "Reason": "", "Refusal": "boom", "protocol": protocol.Version}},
		"notice name over 256 chars":             {validatorFor(t, compiler, "Notice"), map[string]any{"code": 1, "args": []any{map[string]any{"name": strings.Repeat("n", 257), "kind": 1, "value": "x"}}}},
		"notice with 17 arguments":               {validatorFor(t, compiler, "Notice"), map[string]any{"code": 1, "args": repeatedArgs(17)}},
		"session list of a bad state":            {validatorFor(t, compiler, "SessionList"), badPullRequestState(t)},
	}
	for name, tc := range cases {
		if err := tc.schema.Validate(tc.value); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestEmbeddedValuesRefusedWhenTheyBreakTheirSchema(t *testing.T) {
	compiler := compiledSchema(t)
	cases := map[string]struct {
		definition string
		value      string
	}{
		"text that is not json":       {"CompactionDone", "{not json"},
		"bogus trigger in a payload":  {"CompactionDone", `{"trigger":"bogus"}`},
		"bogus reason in a failure":   {"CompactionFailure", `{"trigger":"manual","reason":"x"}`},
		"empty reason in a failure":   {"CompactionFailure", `{"trigger":"manual","reason":""}`},
		"unknown field in a menu":     {"MenuPayload", `{"prompt":"p","options":[],"extra":1}`},
		"unknown field in an outbox":  {"OutboundFrame", `{"files":[{"name":"a","dir":"/x"}]}`},
		"history outcome as a string": {"OutboundFrame", `"done"`},
	}
	for name, tc := range cases {
		if err := validateEmbedded(t, compiler, tc.definition, tc.value); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func badPullRequestState(t *testing.T) any {
	t.Helper()
	list, ok := wireValue(t, protocol.SessionList{sessionRowExample()}).([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("session list example is not a one-element array")
	}
	session, ok := list[0].(map[string]any)
	if !ok {
		t.Fatalf("session example is not an object")
	}
	pullRequest, ok := session["pullRequest"].(map[string]any)
	if !ok {
		t.Fatalf("session example has no pull request object")
	}
	pullRequest["state"] = "bogus"
	return list
}

func eventFrame(fields map[string]any) map[string]any {
	fields["protocol"] = protocol.Version
	return fields
}

func repeatedArgs(count int) []any {
	args := make([]any, 0, count)
	for range count {
		args = append(args, map[string]any{"name": "n", "kind": 1, "value": "x"})
	}
	return args
}

func embeddedDefinitions() map[string]string {
	return map[string]string{
		protocol.EventCompactionDone:   "CompactionDone",
		protocol.EventCompactionFailed: "CompactionFailure",
		protocol.EventMenu:             "MenuPayload",
		protocol.EventOutboundFiles:    "OutboundFrame",
	}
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
		"SessionList": {
			protocol.SessionList{sessionRowExample()},
			protocol.SessionList{},
		},
		"UICatalog": {
			protocol.UICatalog{{Kind: "album", Language: "fr", Messages: map[string]protocol.UIMessage{
				"album.count": {Zero: "aucun album", One: "{{.Count}} album", Other: "{{.Count}} albums"},
				"album.label": {Other: "Albums"},
			}}},
			protocol.UICatalog{},
		},
		"EventCursor": {
			protocol.EventCursor{Session: "alice"},
			protocol.EventCursor{Session: "alice", Since: &since},
		},
		"EventFrame":      eventExamples(),
		"ApprovalRequest": {contracts.ApprovalRequest{ID: "ap1", Tool: "Bash", Subject: "rm -rf build", Protocol: protocol.Version}},
		"ApprovalAnswer": {
			contracts.ApprovalAnswer{ID: "ap1", Decision: contracts.DecisionAllow, Reason: "approved by policy", Protocol: protocol.Version},
			contracts.ApprovalAnswer{ID: "ap1", Decision: contracts.DecisionDeny, Reason: "timed out", Refusal: contracts.RefusalDeadline, Protocol: protocol.Version},
		},
		"HubApprovalAsk": {contracts.ApprovalRequest{ID: "ap1", Tool: "Bash", Subject: "rm -rf build", Protocol: protocol.Version}},
		"HubApprovalAnswer": {
			contracts.ApprovalAnswer{ID: "ap1", Decision: contracts.DecisionDeny, Reason: "the daemon refused the approval as malformed or of another protocol version", Refusal: contracts.RefusalInvalid, Protocol: protocol.Version},
		},
		"CompactionDone":    {protocol.CompactionDone{Trigger: contracts.TriggerManual}},
		"CompactionFailure": {protocol.CompactionFailure{Trigger: contracts.TriggerAutomatic, Reason: protocol.CompactReasonHistoryTimeout}},
		"OutboundFrame": {
			protocol.OutboundFrame{Files: []protocol.OutboundFile{{Name: "report.md", ContentType: "text/markdown"}}, Refused: []string{"huge.bin"}},
		},
		"MenuPayload": {protocol.MenuPayload{Prompt: "choose a model", Options: []protocol.MenuOption{{Label: "fast", Value: "1"}}}},
	}
}

func TestEmptyUICatalogIsAnArrayNotNull(t *testing.T) {
	encoded, err := json.Marshal(protocol.UICatalog(nil))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(encoded) != "[]" {
		t.Fatalf("empty catalog = %s, want []", encoded)
	}
}

func TestUICatalogBundleWithoutMessagesIsAnEmptyObject(t *testing.T) {
	compiler := compiledSchema(t)
	encoded, err := json.Marshal(protocol.UICatalog{{Kind: "album", Language: "fr"}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(encoded), `"messages":{}`) {
		t.Fatalf("wire %s does not carry an empty messages object", encoded)
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := validatorFor(t, compiler, "UICatalog").Validate(decoded); err != nil {
		t.Fatalf("wire %s refused: %v", encoded, err)
	}
}

func TestUIMessageSerializesOnlyItsOtherForm(t *testing.T) {
	encoded, err := json.Marshal(protocol.UIMessage{Other: "x"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(encoded) != `{"other":"x"}` {
		t.Fatalf("message = %s, want {\"other\":\"x\"}", encoded)
	}
}

func TestUICatalogMessageWithoutAnOtherFormIsRefused(t *testing.T) {
	compiler := compiledSchema(t)
	cases := map[string]map[string]any{
		"one form only":       {"one": "{{.Count}} album"},
		"zero form only":      {"zero": "aucun album"},
		"other form is empty": {"other": ""},
	}
	for name, message := range cases {
		t.Run(name, func(t *testing.T) {
			catalog := []any{map[string]any{"kind": "album", "language": "fr", "messages": map[string]any{"album.count": message}}}
			if err := validatorFor(t, compiler, "UICatalog").Validate(catalog); err == nil {
				t.Fatalf("message %v was accepted", message)
			}
		})
	}
}

func TestSessionListWithoutPullRequestAndNilGatewaysValidates(t *testing.T) {
	compiler := compiledSchema(t)
	bob := sessionRowExample()
	bob.Name = "bob"
	bob.Gateways = nil
	bob.PullRequest = nil
	list := protocol.SessionList{sessionRowExample(), bob}
	encoded, err := json.Marshal(list)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := validatorFor(t, compiler, "SessionList").Validate(decoded); err != nil {
		t.Fatalf("wire %s refused: %v", encoded, err)
	}
	var back protocol.SessionList
	if err := json.Unmarshal(encoded, &back); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(back) != 2 || back[0].PullRequest == nil || back[1].PullRequest != nil {
		t.Fatalf("round trip = %+v", back)
	}
}

func TestNilSessionListValidatesAsAnEmptyArray(t *testing.T) {
	compiler := compiledSchema(t)
	if err := validatorFor(t, compiler, "SessionList").Validate(wireValue(t, protocol.SessionList(nil))); err != nil {
		t.Fatalf("nil session list refused: %v", err)
	}
}

func sessionRowExample() protocol.SessionRow {
	return protocol.SessionRow{
		ID:          "alice-id",
		Incarnation: "inc-1",
		Name:        "alice",
		Agent:       "alpha",
		Host:        "local",
		Branch:      "feat/session-list",
		Account:     "main",
		Project:     "herrscher",
		Repo:        "herrscher",
		Status:      protocol.SessionRunning,
		Worktree:    "/work/herrscher",
		Gateways:    []string{"terminal"},
		Resumable:   true,
		PullRequest: &protocol.SessionPullRequest{Number: 452, State: protocol.SessionPullRequestOpen, URL: "https://github.com/Herrscherd/herrscher/pull/452"},
	}
}

func eventExamples() []any {
	stamp := func(event contracts.Event) any {
		return protocol.EventFrame{Event: event, Protocol: protocol.Version, Session: "alice", Seq: 1}
	}
	return []any{
		stamp(contracts.Event{T: protocol.EventChunk, Text: "reading envfile.go"}),
		stamp(contracts.Event{T: protocol.EventThinking, Text: "planning"}),
		stamp(contracts.Event{T: protocol.EventStatus, Text: "reading envfile.go", Tokens: 120}),
		stamp(contracts.Event{T: protocol.EventToolDone, ToolCall: &contracts.ToolCall{ID: "call-1", Tool: "Read", State: contracts.ToolCallSucceeded, OutputBytes: intPointer(512)}}),
		stamp(contracts.Event{T: protocol.EventTodos, Todos: []contracts.TodoItem{{Text: "write the schema", State: "doing"}}}),
		stamp(contracts.Event{T: protocol.EventSubagent, Subagent: &contracts.Subagent{ID: "sub-1", Name: "reviewer", State: "running"}}),
		stamp(contracts.Event{T: protocol.EventReset}),
		stamp(contracts.Event{T: protocol.EventReply, Text: "done", Done: true, Cost: 0.0042, Tokens: 900, TokensIn: 4200, Models: []contracts.ModelUsage{{Model: "alpha", In: 4200, Out: 900}}}),
		stamp(contracts.Event{T: protocol.EventReply, Text: "the backend failed", Done: true, Outcome: contracts.TurnFailed}),
		stamp(contracts.Event{T: protocol.EventAbandoned}),
		stamp(contracts.Event{T: protocol.EventClosed, Value: protocol.ClosedRenamed, Text: "bob"}),
		stamp(contracts.Event{T: protocol.EventNotice, Text: "session created"}),
		stamp(contracts.Event{T: protocol.EventNotice, Notice: &contracts.Notice{Code: contracts.CodeTurnInterrupted}}),
		stamp(contracts.Event{T: protocol.EventProject, Project: "acme", Notice: &contracts.Notice{Code: contracts.CodeSessionProjectSet, Args: []contracts.Arg{contracts.Text("Name", "api"), contracts.Text("Project", "acme")}}}),
		stamp(contracts.Event{T: protocol.EventBackendNotice, Value: "42"}),
		stamp(contracts.Event{T: protocol.EventInput, Who: "terminal", Text: "apply them"}),
		stamp(contracts.Event{T: protocol.EventHuman, Who: "alice", Text: "refactor the env loader"}),
		stamp(contracts.Event{T: protocol.EventHuman, Who: "lead", Text: "inventory the clients", Delegated: true}),
		stamp(contracts.Event{T: protocol.EventPaused}),
		stamp(contracts.Event{T: protocol.EventInterrupt}),
		stamp(contracts.Event{T: protocol.EventPick, Value: "2"}),
		stamp(contracts.Event{T: protocol.EventLanguage, Value: "fr"}),
		stamp(contracts.Event{T: protocol.EventMenu, Text: "choose a model\n  • 1: fast", Value: encoded(protocol.MenuPayload{Prompt: "choose a model", Options: []protocol.MenuOption{{Label: "fast", Value: "1"}}})}),
		stamp(contracts.Event{T: protocol.EventApproval, Value: "ap1", Text: "2026-12-04T10:00:00Z"}),
		stamp(contracts.Event{T: protocol.EventApprovalRisk, Value: "ap1", Text: "high"}),
		stamp(contracts.Event{T: protocol.EventApprovalSubject, Value: "ap1", Text: "rm -rf build"}),
		stamp(contracts.Event{T: protocol.EventApprovalAnswered, Value: "ap1", Text: "allow"}),
		stamp(contracts.Event{T: protocol.EventCompactionStarted, Value: contracts.TriggerManual.String(), Tokens: 180000}),
		stamp(contracts.Event{T: protocol.EventCompactionDone, Value: encoded(protocol.CompactionDone{Trigger: contracts.TriggerManual}), Text: "compacted", Tokens: 40000}),
		stamp(contracts.Event{T: protocol.EventCompactionFailed, Value: encoded(protocol.CompactionFailure{Trigger: contracts.TriggerAutomatic, Reason: protocol.CompactReasonHistoryTimeout})}),
		stamp(contracts.Event{T: protocol.EventOutboundFiles, Value: encoded(protocol.OutboundFrame{Files: []protocol.OutboundFile{{Name: "report.md", ContentType: "text/markdown"}}})}),
		stamp(contracts.Event{T: protocol.EventGap, Value: protocol.GapExpired}),
		stamp(contracts.Event{T: protocol.EventCaughtUp, Value: protocol.CaughtUpIdle}),
		stamp(contracts.Event{T: protocol.EventQueue, Value: "q1", Queue: &contracts.QueueChange{Op: contracts.QueueAdded}}),
		stamp(contracts.Event{T: protocol.EventQueue, Value: "q1", Queue: &contracts.QueueChange{Op: contracts.QueueTaken}}),
		stamp(contracts.Event{T: protocol.EventQueue, Value: "q1", Queue: &contracts.QueueChange{Op: contracts.QueueDropped}}),
		stamp(contracts.Event{T: protocol.EventQueue, Value: "q1", Queue: &contracts.QueueChange{Op: contracts.QueueEdited}}),
		stamp(contracts.Event{T: protocol.EventError, Value: string(protocol.ErrorMalformedCursor)}),
	}
}

func encoded(payload any) string {
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func intPointer(v int) *int {
	return &v
}

func TestSessionFollowsValidateAgainstTheSchema(t *testing.T) {
	compiler := compiledSchema(t)
	alice := sessionRowExample()
	alice.Follows = []protocol.SessionFollow{{Gateway: "discord", Place: "salon-1", ThreadCreatedAt: "2026-12-20T10:00:00Z", Level: "all"}, {Gateway: "mail", Place: "alice@example.test", Level: "agreements"}, {Gateway: "chat", Level: "all"}}
	encoded, err := json.Marshal(protocol.SessionList{alice})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := validatorFor(t, compiler, "SessionList").Validate(decoded); err != nil {
		t.Fatalf("wire %s refused: %v", encoded, err)
	}
}
