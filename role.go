package contracts

import (
	"errors"
	"fmt"
)

// Role is a human role, from the least to the most privileged: viewer, member, operator and owner. RoleNone is the explicit absence of a role.
type Role uint8

// The human roles, in the order of the constants: RoleOwner is the most privileged and RoleNone holds no role.
const (
	RoleOwner Role = iota + 1
	RoleOperator
	RoleMember
	RoleViewer
	RoleNone
)

// ErrUnknownRole reports a role name that is none of the roles.
var ErrUnknownRole = errors.New("unknown role")

var roleNames = map[Role]string{
	RoleOwner:    "owner",
	RoleOperator: "operator",
	RoleMember:   "member",
	RoleViewer:   "viewer",
	RoleNone:     "",
}

var roleRanks = map[Role]int{
	RoleNone:     0,
	RoleViewer:   1,
	RoleMember:   2,
	RoleOperator: 3,
	RoleOwner:    4,
}

// ParseRole returns the role named by its stored text, and an error wrapping ErrUnknownRole for any other text. The empty text is RoleNone.
func ParseRole(name string) (Role, error) {
	for role, text := range roleNames {
		if text == name {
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
	return roleNames[r]
}

// Covers reports whether the role is the minimum or ranks above it: the only comparison of roles, since the constants are not numbered by rank.
func (r Role) Covers(minimum Role) bool {
	if !r.known() || !minimum.known() || minimum == RoleNone {
		return false
	}
	return roleRanks[r] >= roleRanks[minimum]
}

func (r Role) known() bool {
	_, ok := roleNames[r]
	return ok
}
