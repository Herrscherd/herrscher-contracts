package memory

import (
	"time"
)

// Node lifecycle states, stored in Node.Meta[MetaState].
const (
	StateActive   = "active"
	StateStale    = "stale"
	StateArchived = "archived"
)

// Reserved Meta keys: the staleness machine, the approval that shares a skill with the other agents of a project, and the refusal that keeps a skill archived until it is restored, approved or written again.
const (
	MetaState    = "state"
	MetaLastSeen = "lastSeen"
	MetaApproved = "approved"
	MetaRejected = "rejected"
)

// NextState derives a node's lifecycle state purely from how long ago it was last seen.
func NextState(lastSeen, now time.Time, staleAfter, archiveAfter time.Duration) string {
	age := now.Sub(lastSeen)
	if archiveAfter > 0 && age >= archiveAfter {
		return StateArchived
	}
	if staleAfter > 0 && age >= staleAfter {
		return StateStale
	}
	return StateActive
}
