package contracts

import (
	"errors"
	"fmt"
	"strings"
)

// ErrNoRole reports a command whose effective role is absent or RoleNone, or a family without one.
var ErrNoRole = errors.New("command has no role")

// ErrPluginProperty reports a contributed command that sets a property only the host decides, such as its daemon route.
var ErrPluginProperty = errors.New("plugin command sets a host property")

// ErrPluginRole reports a contributed command whose role is below the floor of plugins, RoleOperator.
var ErrPluginRole = errors.New("plugin command role is below the plugin floor")

// ErrPluginAccess reports a contributed command that declares no resource, on its own node or on an ancestor, the owner included.
var ErrPluginAccess = errors.New("plugin command declares no access")

// ErrShape reports a node whose shape breaks the tree rules: a leaf without handler, a group without leaf, a family without command, or an empty name.
var ErrShape = errors.New("command node has an invalid shape")

// ErrEffect reports a leaf without a valid effect.
var ErrEffect = errors.New("command leaf has no valid effect")

// ErrOverride reports a property set to a value outside its closed type.
var ErrOverride = errors.New("command property set to a value outside its type")

// ErrParam reports a parameter mark without a declared parameter before it, a parameter with an unknown mark, or a session parameter that is empty or names no declared parameter.
var ErrParam = errors.New("command parameter mark has no parameter")

// ErrBound reports a command declared with a negative bound, or a leaf declared with a bound that is not positive or below its Wait.
var ErrBound = errors.New("command bound is not valid")

// ErrSelf reports a self leaf whose role is not viewer.
var ErrSelf = errors.New("self command must be viewer")

// ErrSession reports a session access that is not set, or a plugin admin command that sets a session or steward access other than never.
var ErrSession = errors.New("command session access is invalid")

// ErrSessionOwn reports a leaf limited to the calling session for which no session parameter names the target.
var ErrSessionOwn = errors.New("session runs a command on itself only, but the leaf names no session parameter")

// ErrSessionReads reports a leaf limited to reads for sessions whose effect is not a read.
var ErrSessionReads = errors.New("session reads only a command that does not write")

// ErrPathTaken reports a command path already mounted.
var ErrPathTaken = errors.New("command path is already taken")

// ErrPluginPathTaken reports a contributed path already contributed.
var ErrPluginPathTaken = errors.New("plugin command path is already taken")

// ErrPathOverlap reports a command path that is a prefix of another mounted path, or the other way round.
var ErrPathOverlap = errors.New("command path overlaps another command")

// ErrPluginPathOverlap reports a contributed command path that overlaps a native command path.
var ErrPluginPathOverlap = errors.New("plugin command path overlaps a native command")

// ErrPluginFamily reports a contributed command under a native family that does not open its plugins.
var ErrPluginFamily = errors.New("plugins may not contribute under this family")

func commandError(path []string, err error) error {
	return fmt.Errorf("command %s: %w", strings.Join(path, " "), err)
}
