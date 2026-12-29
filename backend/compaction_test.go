package backend

import (
	"errors"
	"testing"
)

func TestValidateAutoCompactPercentAcceptsZeroAndTheRange(t *testing.T) {
	for _, percent := range []int{0, 1, 92, 100} {
		if err := ValidateAutoCompactPercent(percent); err != nil {
			t.Fatalf("ValidateAutoCompactPercent(%d) error = %v, want nil", percent, err)
		}
	}
}

func TestValidateAutoCompactPercentRefusesOutOfRange(t *testing.T) {
	for _, percent := range []int{-1, 101, 250} {
		if err := ValidateAutoCompactPercent(percent); !errors.Is(err, ErrAutoCompactPercentOutOfRange) {
			t.Fatalf("ValidateAutoCompactPercent(%d) error = %v, want ErrAutoCompactPercentOutOfRange", percent, err)
		}
	}
}
