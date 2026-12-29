package connector

import (
	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Access is the access an operation declares: the resource it names and the level its effect implies.
func (s *OperationSpec) Access() contracts.Access {
	return contracts.Access{Resource: s.Resource, Level: s.Effect.Level()}
}
