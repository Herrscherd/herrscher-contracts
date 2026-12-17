package contracts

import (
	"testing"
	"time"
)

func TestCheckDurationNeedsAStartAndACompletionNotPreceding(t *testing.T) {
	start := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		check     Check
		want      time.Duration
		wantKnown bool
	}{
		{"start and completion give the elapsed time", Check{StartedAt: start, CompletedAt: start.Add(62 * time.Second)}, 62 * time.Second, true},
		{"completion at the start is a zero duration", Check{StartedAt: start, CompletedAt: start}, 0, true},
		{"no start is unknown", Check{CompletedAt: start.Add(time.Minute)}, 0, false},
		{"no completion is unknown", Check{StartedAt: start}, 0, false},
		{"neither instant is unknown", Check{}, 0, false},
		{"completion before start is unknown", Check{StartedAt: start, CompletedAt: start.Add(-time.Second)}, 0, false},
		{"no completion is unknown even when the start precedes year one", Check{StartedAt: time.Date(0, time.December, 31, 23, 0, 0, 0, time.UTC)}, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, known := tt.check.Duration()
			if got != tt.want || known != tt.wantKnown {
				t.Errorf("Duration() = %v, %v, want %v, %v", got, known, tt.want, tt.wantKnown)
			}
		})
	}
}
