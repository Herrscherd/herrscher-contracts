package contracts

import "context"

// Curation is what an orchestrator plugin offers on the memory it curates when no session runs: restoring an archived node and approving or revoking a skill.
type Curation interface {
	Restore(ctx context.Context, mem Memory, key string, force bool) (string, error)
	ApproveSkill(ctx context.Context, mem Memory, key string, approve bool) error
	Approved(n Node) bool
}
