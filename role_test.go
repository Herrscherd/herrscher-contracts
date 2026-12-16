package contracts

import (
	"errors"
	"testing"
)

func TestRoleRoundTripsThroughItsStoredText(t *testing.T) {
	for _, role := range []Role{RoleOwner, RoleOperator, RoleMember, RoleViewer, RoleNone} {
		parsed, err := ParseRole(role.String())
		if err != nil || parsed != role {
			t.Errorf("ParseRole(%q) = %v, %v; want %v", role.String(), parsed, err, role)
		}
	}
}

func TestParseRoleRefusesAnUnknownText(t *testing.T) {
	for _, text := range []string{"agent", "steward", "Owner"} {
		if _, err := ParseRole(text); !errors.Is(err, ErrUnknownRole) {
			t.Errorf("ParseRole(%q) error = %v, want ErrUnknownRole", text, err)
		}
	}
	if role, err := ParseRole(""); err != nil || role != RoleNone {
		t.Errorf("ParseRole(\"\") = %v, %v; want RoleNone", role, err)
	}
}

func TestCoversIsTheOnlyRoleComparison(t *testing.T) {
	cases := []struct {
		role, minimum Role
		want          bool
	}{
		{RoleOwner, RoleOwner, true},
		{RoleOwner, RoleViewer, true},
		{RoleOperator, RoleOwner, false},
		{RoleOperator, RoleOperator, true},
		{RoleMember, RoleOperator, false},
		{RoleViewer, RoleMember, false},
		{RoleViewer, RoleViewer, true},
		{RoleNone, RoleViewer, false},
		{RoleOwner, RoleNone, false},
		{Role(0), RoleViewer, false},
		{Role(9), RoleViewer, false},
	}
	for _, tc := range cases {
		if got := tc.role.Covers(tc.minimum); got != tc.want {
			t.Errorf("%v.Covers(%v) = %v, want %v", tc.role, tc.minimum, got, tc.want)
		}
	}
}
