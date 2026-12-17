package contracts

import (
	"errors"
	"testing"
	"time"
)

func TestBoundOrDefaultWithoutDeclaration(t *testing.T) {
	cmd, err := New("probe").Do(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := cmd.BoundOrDefault(); got != DefaultBound {
		t.Fatalf("BoundOrDefault() = %v, want %v", got, DefaultBound)
	}
}

func TestBoundDeclaredIsKept(t *testing.T) {
	cmd, err := New("probe", "slow").Bound(930 * time.Second).Do(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := cmd.BoundOrDefault(); got != 930*time.Second {
		t.Fatalf("BoundOrDefault() = %v, want 930s", got)
	}
}

func TestNegativeBoundIsRefused(t *testing.T) {
	_, err := New("probe", "bad").Bound(-time.Second).Do(nil)
	if !errors.Is(err, ErrBound) {
		t.Fatalf("Do() error = %v, want ErrBound", err)
	}
}
