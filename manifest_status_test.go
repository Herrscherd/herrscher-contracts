package contracts

import (
	"testing"
)

func TestStatusZeroValueIsLive(t *testing.T) {
	var m Manifest
	if m.Status != StatusLive {
		t.Fatalf("zero Status = %q, want StatusLive", m.Status)
	}
	if got := m.Status.String(); got != "live" {
		t.Fatalf("zero Status.String() = %q, want %q", got, "live")
	}
}

func TestStatusString(t *testing.T) {
	for _, tc := range []struct {
		status Status
		want   string
	}{
		{StatusLive, "live"},
		{StatusWIP, "wip"},
		{StatusExperimental, "experimental"},
		{StatusDeprecated, "deprecated"},
	} {
		if got := tc.status.String(); got != tc.want {
			t.Errorf("Status(%q).String() = %q, want %q", string(tc.status), got, tc.want)
		}
	}
}
