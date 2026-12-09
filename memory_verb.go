package contracts

import "context"

// MemoryVerb is a verb a plugin offers over the memory the host opens for the operator when the verb runs. Cmd declares its path, parameters, help and access, and Run receives that memory.
type MemoryVerb struct {
	Cmd Cmd
	Run func(ctx context.Context, mem Memory, in Input) (Result, error)
}
