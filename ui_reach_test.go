package contracts

import (
	"testing"
)

func TestUIReachAllows(t *testing.T) {
	cases := map[string]struct {
		reach  UIReach
		owner  string
		caller string
		want   bool
	}{
		"zero reach serves the owner":        {UIReach{}, "drive", "drive", true},
		"zero reach refuses another plugin":  {UIReach{}, "mail", "drive", false},
		"zero reach refuses a native verb":   {UIReach{}, "", "drive", false},
		"all serves a native verb":           {UIReachAll(), "", "drive", true},
		"all serves another plugin":          {UIReachAll(), "mail", "drive", true},
		"named plugin is served":             {UIReachPlugins("drive", "mail"), "", "mail", true},
		"unnamed plugin is refused":          {UIReachPlugins("mail"), "", "drive", false},
		"none refuses the owner":             {UIReachNone(), "drive", "drive", false},
		"none refuses a native verb":         {UIReachNone(), "", "drive", false},
		"empty caller is refused everywhere": {UIReachAll(), "", "", false},
		"empty caller refused by owner":      {UIReach{}, "", "", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := tc.reach.Allows(tc.owner, tc.caller); got != tc.want {
				t.Fatalf("Allows(%q, %q) = %v, want %v", tc.owner, tc.caller, got, tc.want)
			}
		})
	}
}

func TestUIReachAllIsOnlyTheOpenReach(t *testing.T) {
	cases := map[string]struct {
		reach UIReach
		want  bool
	}{
		"all":                       {UIReachAll(), true},
		"owner only":                {UIReach{}, false},
		"none":                      {UIReachNone(), false},
		"named plugins":             {UIReachPlugins("drive"), false},
		"named plugins with a star": {UIReachPlugins("*", "drive"), false},
		"no named plugin":           {UIReachPlugins(), false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := tc.reach.All(); got != tc.want {
				t.Fatalf("All() = %v, want %v", got, tc.want)
			}
		})
	}
}
