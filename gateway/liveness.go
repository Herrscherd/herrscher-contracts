package gateway

import (
	"time"
)

// Liveness sinks transport-level keepalives (e.g.
type Liveness interface {
	HeartbeatAck(t time.Time)
}
