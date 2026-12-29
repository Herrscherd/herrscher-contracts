package plugin

import (
	"context"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/command"
)

// MemoryLender runs a function over the memory the host opens for the operator, and closes it afterwards.
type MemoryLender func(ctx context.Context, use func(contracts.Memory) (contracts.Result, error)) (contracts.Result, error)

// MemoryCommands declares the commands a plugin adds to the native families open to plugins, over the memory it borrows through lend.
type MemoryCommands func(lend MemoryLender) ([]command.FamilyNode, error)
