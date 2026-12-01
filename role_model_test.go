package contracts

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAgentInfoRoleAndModelOmittedWhenEmpty(t *testing.T) {
	encoded, err := json.Marshal(AgentInfo{Name: "codex", Backend: "codex"})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	for _, key := range []string{`"Role"`, `"Model"`} {
		if strings.Contains(string(encoded), key) {
			t.Fatalf("Marshal(AgentInfo without role) = %s, want no %s key", encoded, key)
		}
	}
}

func TestAgentInfoRoleAndModelRoundTrip(t *testing.T) {
	want := AgentInfo{Name: "codex", Backend: "codex", Role: "search", Model: "claude-haiku-5-5"}
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var got AgentInfo
	if err = json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("Unmarshal(%s) error = %v", encoded, err)
	}
	if got.Role != "search" || got.Model != "claude-haiku-5-5" {
		t.Fatalf("round trip of %s = Role %q, Model %q; want search, claude-haiku-5-5", encoded, got.Role, got.Model)
	}
}

func TestDelegateRequestRoleAndModelOmittedWhenEmpty(t *testing.T) {
	encoded, err := json.Marshal(DelegateRequest{FromSession: "lead", ToAgent: "codex", Task: "résume"})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	for _, key := range []string{`"Role"`, `"Model"`} {
		if strings.Contains(string(encoded), key) {
			t.Fatalf("Marshal(DelegateRequest without role) = %s, want no %s key", encoded, key)
		}
	}
}

func TestDelegateRequestRoleAndModelRoundTrip(t *testing.T) {
	want := DelegateRequest{FromSession: "lead", ToAgent: "codex", Task: "résume", Role: "search", Model: "claude-haiku-5-5"}
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var got DelegateRequest
	if err = json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("Unmarshal(%s) error = %v", encoded, err)
	}
	if got != want {
		t.Fatalf("round trip of %s = %+v, want %+v", encoded, got, want)
	}
}
