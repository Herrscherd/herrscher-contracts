package contracts

import "testing"

func TestEachEffectReachesItsOwnLevel(t *testing.T) {
	cases := map[Effect]Level{
		EffectRead:  LevelRead,
		EffectWrite: LevelWrite,
		EffectSend:  LevelSend,
		EffectAdmin: LevelAdmin,
	}
	for effect, want := range cases {
		if got := effect.Level(); got != want {
			t.Errorf("%v.Level() = %q, want %q", effect, got, want)
		}
	}
	if got := Effect(0).Level(); got != "" {
		t.Errorf("the zero effect reaches level %q, want none", got)
	}
}

func TestAnOperationAccessIsItsResourceAtItsEffectLevel(t *testing.T) {
	spec := OperationSpec{Name: "put", Help: "h", Resource: Resource("boîte"), Effect: EffectSend}
	want := Access{Resource: Resource("boîte"), Level: LevelSend}
	if got := spec.Access(); got != want {
		t.Errorf("Access() = %+v, want %+v", got, want)
	}
}

func TestAccessIsValidOnlyWithAResourceAndAKnownLevel(t *testing.T) {
	cases := []struct {
		name   string
		access Access
		want   bool
	}{
		{"connection read", Access{ResourceConnection, LevelRead}, true},
		{"plugin resource admin", Access{Resource("boîte"), LevelAdmin}, true},
		{"no resource", Access{"", LevelRead}, false},
		{"no level", Access{ResourceFolder, ""}, false},
		{"unknown level", Access{ResourceFolder, Level("lister")}, false},
	}
	for _, tc := range cases {
		if got := tc.access.Valid(); got != tc.want {
			t.Errorf("%s: Valid() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestBuilderAccessIsTheDeclaredResourceAndLevel(t *testing.T) {
	cmd := New("channel", "read").Access(ResourceConnection, LevelRead).Do(nil)
	if cmd.Access != (Access{ResourceConnection, LevelRead}) {
		t.Errorf("Builder.Access declared %+v", cmd.Access)
	}
	if bare := New("session", "info").Do(nil); bare.Access.Valid() {
		t.Errorf("a command that declares no access is valid: %+v", bare.Access)
	}
}
