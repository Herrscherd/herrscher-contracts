package contracts

import "context"

// MemoryLender runs a function over the memory the host opens for the operator, and closes it afterwards.
type MemoryLender func(ctx context.Context, use func(Memory) (Result, error)) (Result, error)

// MemoryCommands declares the commands a plugin adds to the native families open to plugins, over the memory it borrows through lend.
type MemoryCommands func(lend MemoryLender) ([]FamilyNode, error)
