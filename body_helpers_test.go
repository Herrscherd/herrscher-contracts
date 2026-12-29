package contracts

import (
	"testing"
)

func bodyAs[T EventBody](t *testing.T, body EventBody) T {
	t.Helper()
	typed, ok := body.(T)
	if !ok {
		t.Fatalf("body = %T, want %T", body, typed)
	}
	return typed
}
