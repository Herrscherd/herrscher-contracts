package gateway

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func bodyAs[T contracts.EventBody](t *testing.T, body contracts.EventBody) T {
	t.Helper()
	typed, ok := body.(T)
	if !ok {
		t.Fatalf("body = %T, want %T", body, typed)
	}
	return typed
}
