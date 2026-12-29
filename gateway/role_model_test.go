package gateway

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDelegateRequestRoleAndModelOmittedWhenEmpty(t *testing.T) {
	encoded, err := json.Marshal(DelegateRequest{FromSession: "lead", ToAgent: "beta", Task: "résume"})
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
	want := DelegateRequest{FromSession: "lead", ToAgent: "beta", Task: "résume", Role: "search", Model: "model-haiku-5-5"}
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
