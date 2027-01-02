package protocol_test

import (
	"encoding/json"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func sessionWire(t *testing.T) map[string]any {
	t.Helper()
	list, ok := wireValue(t, protocol.SessionList{sessionRowExample()}).([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("session list wire is not a one-element array")
	}
	session, ok := list[0].(map[string]any)
	if !ok {
		t.Fatalf("session wire is not an object")
	}
	return session
}

func TestSessionListRefusesAWireOutsideTheDaemonShape(t *testing.T) {
	compiler := compiledSchema(t)
	cases := map[string]func(session map[string]any){
		"status outside the set":       func(s map[string]any) { s["status"] = "idle" },
		"host omitted":                 func(s map[string]any) { delete(s, "host") },
		"branch omitted":               func(s map[string]any) { delete(s, "branch") },
		"gateways omitted":             func(s map[string]any) { delete(s, "gateways") },
		"resumable omitted":            func(s map[string]any) { delete(s, "resumable") },
		"capitalised field":            func(s map[string]any) { s["Name"] = s["name"]; delete(s, "name") },
		"pause reason outside the set": func(s map[string]any) { s["usage"] = map[string]any{"paused_reason": "bogus"} },
		"coordination role outside": func(s map[string]any) {
			s["coordination"] = map[string]any{"role": "boss", "lead": "x", "reported": 0, "expected": 0, "complete": false}
		},
		"purpose outside the set": func(s map[string]any) { s["role"] = "lead" },
		"previous agent status outside": func(s map[string]any) {
			s["previousAgents"] = []any{map[string]any{"name": "a", "status": "gone", "ended_at": "2026-12-04T10:00:00Z"}}
		},
		"pull request state outside the set": func(s map[string]any) {
			s["pullRequest"] = map[string]any{"number": 1, "state": "queued", "draft": false}
		},
		"checks outside the set": func(s map[string]any) {
			s["pullRequest"] = map[string]any{"number": 1, "state": "open", "draft": false, "checks": "queued"}
		},
		"cut servers omitted": func(s map[string]any) {
			s["mcp"] = map[string]any{"servers": []any{}}
		},
		"wanted server unnamed": func(s map[string]any) {
			s["mcp"] = map[string]any{"servers": []any{}, "off": []any{}, "wanted": make(map[string]any)}
		},
		"pull request draft omitted": func(s map[string]any) {
			s["pullRequest"] = map[string]any{"number": 1, "state": "open"}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			session := sessionWire(t)
			mutate(session)
			if err := validatorFor(t, compiler, "SessionList").Validate([]any{session}); err == nil {
				t.Fatalf("%s was accepted", name)
			}
		})
	}
}

func TestSessionListAcceptsEveryValueOfItsEnums(t *testing.T) {
	validator := validatorFor(t, compiledSchema(t), "SessionList")
	for name, mutate := range enumRows() {
		for _, value := range mutate.values {
			session := sessionWire(t)
			mutate.set(session, value)
			if err := validator.Validate([]any{session}); err != nil {
				t.Fatalf("%s %s refused: %v", name, value, err)
			}
		}
	}
}

type enumField struct {
	values []string
	set    func(session map[string]any, value string)
}

func enumRows() map[string]enumField {
	return map[string]enumField{
		"status": {words(protocol.SessionStatuses()), func(s map[string]any, v string) { s["status"] = v }},
		"pause reason": {words(protocol.SessionPauseReasons()), func(s map[string]any, v string) {
			s["usage"] = map[string]any{"paused_reason": v}
		}},
		"role": {words(protocol.SessionRoles()), func(s map[string]any, v string) {
			s["coordination"] = map[string]any{"role": v, "lead": "alice", "reported": 1, "expected": 2, "complete": false}
		}},
		"purpose": {words(protocol.SessionPurposes()), func(s map[string]any, v string) { s["role"] = v }},
		"previous agent status": {words(protocol.SessionAgentStatuses()), func(s map[string]any, v string) {
			s["previousAgents"] = []any{map[string]any{"name": "a", "status": v, "ended_at": "2026-12-04T10:00:00Z"}}
		}},
		"checks": {words(protocol.SessionChecksStates()), func(s map[string]any, v string) {
			s["pullRequest"] = map[string]any{"number": 1, "state": "open", "draft": false, "checks": v}
		}},
		"pull request state": {words(protocol.SessionPullRequestStates()), func(s map[string]any, v string) {
			s["pullRequest"] = map[string]any{"number": 1, "state": v, "draft": false}
		}},
	}
}

func words[T ~string](values []T) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, string(value))
	}
	return out
}

func TestMentionsCarryOnlyTheWordsOfTheContract(t *testing.T) {
	frame := validatorFor(t, compiledSchema(t), "EventFrame")
	mentioning := func(kind, state, check string) map[string]any {
		return eventFrame(map[string]any{"t": "input", "session": "s", "turn": map[string]any{
			"place": map[string]any{"room": "general"}, "speaker": map[string]any{"name": "alice"},
			"mentions": []any{map[string]any{
				"repo": "studio/game", "number": 12, "kind": kind, "state": state, "title": "fix the schema",
				"checks": []any{map[string]any{"name": "build", "state": check}},
			}},
		}})
	}
	var known []map[string]any
	for _, kind := range contracts.MentionKinds() {
		known = append(known, mentioning(string(kind), "open", "passed"))
	}
	for _, state := range contracts.MentionStates() {
		known = append(known, mentioning("pull", string(state), "passed"))
	}
	for _, check := range contracts.MentionCheckStates() {
		known = append(known, mentioning("pull", "open", string(check)))
	}
	for _, mention := range known {
		if err := frame.Validate(mention); err != nil {
			t.Errorf("%v refused: %v", mention, err)
		}
	}
	for _, unknown := range []map[string]any{
		mentioning("PR", "open", "passed"), mentioning("pull", "draft", "passed"), mentioning("pull", "open", "Passed"),
	} {
		if err := frame.Validate(unknown); err == nil {
			t.Errorf("a mention with an unknown word was accepted: %v", unknown)
		}
	}
}

func TestApprovalEventsCarryTheOutcomesAndRisksOfTheDaemon(t *testing.T) {
	compiler := compiledSchema(t)
	frame := validatorFor(t, compiler, "EventFrame")
	for _, outcome := range []string{"once", "always", "allow", "deny", "expired", "ended"} {
		event := eventFrame(map[string]any{"t": "approval_answered", "session": "s", "value": "ap1", "text": outcome})
		if err := frame.Validate(event); err != nil {
			t.Fatalf("approval outcome %s refused: %v", outcome, err)
		}
	}
	for _, risk := range contracts.ApprovalRisks() {
		event := eventFrame(map[string]any{"t": "approval_risk", "session": "s", "value": "ap1", "text": string(risk)})
		if err := frame.Validate(event); err != nil {
			t.Fatalf("approval risk %s refused: %v", risk, err)
		}
	}
	refused := eventFrame(map[string]any{"t": "approval_risk", "session": "s", "value": "ap1", "text": "maybe"})
	if err := frame.Validate(refused); err == nil {
		t.Fatal("approval risk maybe was accepted")
	}
}

func TestSessionRowCarriesTheTaskRoleReviewsAndActivityOnlyWhenKnown(t *testing.T) {
	unknown := wireOf(t, protocol.SessionRow{ID: "alice-id"})
	for _, field := range []string{"taskDone", "role", "openPullRequests", "activity"} {
		if _, present := unknown[field]; present {
			t.Fatalf("%s written for a session that does not know it: %v", field, unknown[field])
		}
	}
	known := wireOf(t, protocol.SessionRow{
		ID:               "alice-id",
		TaskDone:         true,
		Role:             protocol.SessionPurposeReview,
		OpenPullRequests: 2,
		Activity:         "lecture de envfile.go",
	})
	if known["taskDone"] != true || known["role"] != "review" || known["openPullRequests"] != float64(2) || known["activity"] != "lecture de envfile.go" {
		t.Fatalf("known fields not written as set: %v", known)
	}
}

func wireOf(t *testing.T, row protocol.SessionRow) map[string]any {
	t.Helper()
	raw, err := json.Marshal(row)
	if err != nil {
		t.Fatalf("marshal session row: %v", err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("unmarshal session row: %v", err)
	}
	return wire
}

func TestSessionRowCarriesTheFollowingConversationsOnlyWhenThereAreSome(t *testing.T) {
	if _, present := wireOf(t, protocol.SessionRow{ID: "alice-id"})["follows"]; present {
		t.Fatal("follows written for a session that no conversation follows")
	}
	known := wireOf(t, protocol.SessionRow{
		ID: "alice-id",
		Follows: []protocol.SessionFollow{
			{Gateway: "discord", Place: "salon-1", ThreadCreatedAt: "2026-12-20T10:00:00Z", Level: "all"},
			{Gateway: "mail", Place: "alice@example.test", Level: "agreements"},
			{Gateway: "chat", Level: "all"},
		},
	})
	encoded, err := json.Marshal(known["follows"])
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `[{"gateway":"discord","level":"all","place":"salon-1","threadCreatedAt":"2026-12-20T10:00:00Z"},{"gateway":"mail","level":"agreements","place":"alice@example.test"},{"gateway":"chat","level":"all"}]`
	if string(encoded) != want {
		t.Fatalf("follows = %s, want %s", encoded, want)
	}
}

func TestSessionRowCarriesTheMCPServersOfTheSession(t *testing.T) {
	if _, present := wireOf(t, protocol.SessionRow{ID: "alice-id"})["mcp"]; present {
		t.Fatal("mcp written for a session whose servers are not known")
	}
	cases := map[string]struct {
		servers protocol.SessionMCP
		want    string
	}{
		"no server": {want: `{"off":[],"servers":[]}`},
		"one cut, one awaited": {
			servers: protocol.SessionMCP{Servers: []string{"notes", "tickets"}, Off: []string{"notes"}, Wanted: &protocol.SessionMCPWanted{Server: "tickets"}},
			want:    `{"off":["notes"],"servers":["notes","tickets"],"wanted":{"server":"tickets"}}`,
		},
	}
	validator := validatorFor(t, compiledSchema(t), "SessionList")
	for name, sample := range cases {
		t.Run(name, func(t *testing.T) {
			alice := sessionRowExample()
			alice.MCP = &sample.servers
			encoded, err := json.Marshal(wireOf(t, alice)["mcp"])
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(encoded) != sample.want {
				t.Fatalf("mcp = %s, want %s", encoded, sample.want)
			}
			if err := validator.Validate(wireValue(t, protocol.SessionList{alice})); err != nil {
				t.Fatalf("the schema refuses %s: %v", encoded, err)
			}
		})
	}
}
