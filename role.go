package contracts

import (
	"errors"
	"fmt"
	"slices"
)

// Role is a human role. RoleOwner is the most privileged and RoleViewer the least; RoleNone is the explicit absence of a role.
type Role uint8

// The human roles, from the most privileged to the least, with RoleNone after them.
const (
	RoleOwner Role = iota + 1
	RoleOperator
	RoleMember
	RoleViewer
	RoleNone
)

// Roles lists every role, from the most privileged to the least, with RoleNone last.
func Roles() []Role {
	return []Role{RoleOwner, RoleOperator, RoleMember, RoleViewer, RoleNone}
}

// ErrUnknownRole reports a role name that is none of the roles.
var ErrUnknownRole = errors.New("unknown role")

// ParseRole returns the role named by its stored text, and an error wrapping ErrUnknownRole for any other text. The empty text is RoleNone.
func ParseRole(name string) (Role, error) {
	for _, role := range Roles() {
		if role.text() == name {
			return role, nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownRole, name)
}

// String renders the role as its stored text, the empty text for RoleNone.
func (r Role) String() string {
	if !r.known() {
		return fmt.Sprintf("Role(%d)", uint8(r))
	}
	return r.text()
}

// Covers reports whether the role is the minimum or ranks above it, the only comparison of roles.
func (r Role) Covers(minimum Role) bool {
	if !r.known() || !minimum.known() || minimum == RoleNone {
		return false
	}
	return r.rank() >= minimum.rank()
}

func (r Role) known() bool {
	return slices.Contains(Roles(), r)
}

func (r Role) text() string {
	switch r {
	case RoleOwner:
		return "owner"
	case RoleOperator:
		return "operator"
	case RoleMember:
		return "member"
	case RoleViewer:
		return "viewer"
	case RoleNone:
		return ""
	}
	return ""
}

func (r Role) rank() int {
	return int(RoleNone) - int(r)
}
