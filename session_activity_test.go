package contracts

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSessionInfoOmitsUnknownActivity(t *testing.T) {
	raw, err := json.Marshal(SessionInfo{Name: "lead"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"LastTs"`, `"BranchCommits"`, `"MessageCount"`} {
		if strings.Contains(string(raw), key) {
			t.Fatalf("wire %s carries %s without a known value", raw, key)
		}
	}
}

func TestSessionInfoWritesZeroActivityAsKnown(t *testing.T) {
	zero := 0
	raw, err := json.Marshal(SessionInfo{Name: "lead", BranchCommits: &zero, MessageCount: &zero})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"BranchCommits":0`) || !strings.Contains(string(raw), `"MessageCount":0`) {
		t.Fatalf("wire %s drops a known zero", raw)
	}
}

func TestSessionInfoActivityRoundTrip(t *testing.T) {
	commits, messages := 3, 12
	want := SessionInfo{Name: "lead", LastTs: "2026-12-16T09:00:00Z", BranchCommits: &commits, MessageCount: &messages}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back SessionInfo
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back.LastTs != want.LastTs || *back.BranchCommits != 3 || *back.MessageCount != 12 {
		t.Fatalf("round trip = %+v, want %+v", back, want)
	}
}
