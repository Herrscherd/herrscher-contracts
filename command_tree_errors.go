package contracts

import (
	"errors"
	"strings"
)

// NodeError reports the invariant a node of a command tree breaks, with the path that names the node.
type NodeError struct {
	Path []string
	Err  error
}

// Error renders the path of the node, then the invariant it breaks.
func (e *NodeError) Error() string {
	path := strings.Join(e.Path, " ")
	switch {
	case e.Err == nil:
		return path
	case path == "":
		return e.Err.Error()
	default:
		return path + ": " + e.Err.Error()
	}
}

// Unwrap returns the invariant the node breaks, so errors.Is matches its sentinel.
func (e *NodeError) Unwrap() error { return e.Err }

var (
	// ErrNilNode reports a nil node given to Build or among the children of a node.
	ErrNilNode = errors.New("nil node in the command tree")
	// ErrNoRole reports a command that has no role, neither its own nor one it inherits.
	ErrNoRole = errors.New("no role on the command or on an ancestor")
	// ErrRole reports a role that is none of the four human roles.
	ErrRole = errors.New("role is none of viewer, member, operator and owner")
	// ErrRoleLowered reports a role set below the inherited one without LowerRole.
	ErrRoleLowered = errors.New("role lowered below the inherited one without LowerRole")
	// ErrAgents reports an agents answer that is none of run, ask and never.
	ErrAgents = errors.New("agents is none of run, ask and never")
	// ErrNoRun reports a command without a handler.
	ErrNoRun = errors.New("command has no handler")
	// ErrEmptyFamily reports a family declared without any command.
	ErrEmptyFamily = errors.New("family has no command")
	// ErrBranchField reports a help key, a read only mark or a parameter set on a node that has subcommands, where nothing would read it.
	ErrBranchField = errors.New("help, reads or parameter set on a node that has subcommands")
	// ErrRunOnBranch reports a handler set on a node that has subcommands.
	ErrRunOnBranch = errors.New("handler set on a node that has subcommands")
	// ErrDuplicatePath reports a path declared twice in the tree, a family included.
	ErrDuplicatePath = errors.New("path declared twice")
	// ErrDepth reports a node placed at a level its kind does not fit, or a tree deeper than family, command and subcommand.
	ErrDepth = errors.New("node is not at the level its kind requires")
	// ErrReads reports a read only command whose access reaches past reading.
	ErrReads = errors.New("read only command reaches past reading, by its own access or the inherited one")
	// ErrAccess reports an access that names no resource or a level that is none of the four levels.
	ErrAccess = errors.New("access names no resource or an unknown level")
	// ErrName reports a node name that is not a segment of lowercase letters, digits and hyphens, or a parameter without a name.
	ErrName = errors.New("name is empty or not a lowercase segment")
	// ErrDuplicateParam reports a parameter declared twice on the same node.
	ErrDuplicateParam = errors.New("parameter declared twice on the same node")
)
