package command

import (
	contracts "github.com/Herrscherd/herrscher-contracts"
)

type rootOrigin uint8

const (
	rootNative rootOrigin = iota + 1
	rootPlugin
)

func (o rootOrigin) known() bool {
	switch o {
	case rootNative, rootPlugin:
		return true
	}
	return false
}

// Root is the default of a mounted tree: native commands and plugin commands each take one, and the origin decides whether a mounted command is contributed.
type Root struct {
	origin rootOrigin
	def    Definition
}

// Native returns the root of native commands: no default role, sessions asked to the operator and every steward allowed.
func Native() Root {
	return Root{origin: rootNative, def: Definition{
		sessions:    some(SessionAsks),
		stewards:    some(SessionAll),
		daemon:      some(DaemonNone),
		stateLocked: some(false),
		tool:        some(false),
		plugins:     some(false),
		reconciled:  some(true),
		announced:   some(true),
		reach:       some(contracts.UIReach{}),
	}}
}

// PluginRoot returns the root of contributed commands: the operator floor, sessions and stewards allowed, and the host-fixed route, lock, tool, reconciliation and announcement.
func PluginRoot() Root {
	return Root{origin: rootPlugin, def: Definition{
		role:        some(contracts.RoleOperator),
		sessions:    some(SessionAll),
		stewards:    some(SessionAll),
		daemon:      some(DaemonNone),
		stateLocked: some(false),
		tool:        some(false),
		reconciled:  some(false),
		announced:   some(true),
		reach:       some(contracts.UIReach{}),
	}}
}
