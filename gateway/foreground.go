package gateway

import (
	"context"
)

// Foreground is an optional gateway capability for a gateway that must own the process's main thread.
type Foreground interface {
	RunForeground(ctx context.Context, cancel context.CancelFunc) error
}
