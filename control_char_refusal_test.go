package contracts

import (
	"errors"
	"testing"
)

func TestNewlineNeverReachesTheEnvTransport(t *testing.T) {
	forged := "line1\nB=evil"
	if _, err := NewGatewayCreds("https://gw.example", forged); !errors.Is(err, ErrCredsTokenControl) {
		t.Fatalf("NewGatewayCreds: got %v, want ErrCredsTokenControl", err)
	}
	if err := ValidateModels("k", []ModelSpec{{ID: "x", Label: "X", Arg: forged, Route: RouteNative}}); !errors.Is(err, ErrModelControlChar) {
		t.Fatalf("ValidateModels: got %v, want ErrModelControlChar", err)
	}
}

func TestGrainNoneIsZeroValue(t *testing.T) {
	var c Capabilities
	if c.Gate != GrainNone {
		t.Fatalf("zero Capabilities.Gate = %q, want GrainNone", c.Gate)
	}
}
