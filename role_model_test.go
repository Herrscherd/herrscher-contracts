package contracts

import (
	"context"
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

func TestFanOutAndRouteRequestsCarryTheRole(t *testing.T) {
	fake := &fakeCoordinator{}
	var c Coordinator = fake
	fan := FanOutRequest{FromSession: "lead", ToAgent: "scripter", Tasks: []string{"a"}, Role: "search"}
	if _, err := c.FanOut(context.Background(), fan); err != nil {
		t.Fatalf("FanOut() error = %v", err)
	}
	if got := fake.gotFan; got.Role != "search" {
		t.Fatalf("FanOut received Role %q, want search", got.Role)
	}
	route := RouteRequest{FromSession: "lead", Task: "résume", Role: "search"}
	if _, _, err := c.Route(context.Background(), route); err != nil {
		t.Fatalf("Route() error = %v", err)
	}
	if got := fake.gotRoute; got.Role != "search" {
		t.Fatalf("Route received Role %q, want search", got.Role)
	}
}
