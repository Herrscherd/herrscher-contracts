package contracts

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestEachEffectReachesItsOwnLevel(t *testing.T) {
	cases := map[Effect]Level{
		EffectRead:  LevelRead,
		EffectWrite: LevelWrite,
		EffectSend:  LevelSend,
		EffectAdmin: LevelAdmin,
	}
	for effect, want := range cases {
		if got := effect.Level(); got != want {
			t.Errorf("%v.Level() = %v, want %v", effect, got, want)
		}
	}
	if got := Effect(0).Level(); got.known() {
		t.Errorf("the zero effect reaches level %v, want none", got)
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
		{"zero level", Access{ResourceFolder, 0}, false},
		{"level outside the closed set", Access{ResourceFolder, Level(7)}, false},
	}
	for _, tc := range cases {
		if got := tc.access.Valid(); got != tc.want {
			t.Errorf("%s: Valid() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestLevelRoundTripsThroughItsFrenchText(t *testing.T) {
	for _, level := range []Level{LevelRead, LevelWrite, LevelSend, LevelAdmin} {
		parsed, err := ParseLevel(level.String())
		if err != nil || parsed != level {
			t.Errorf("ParseLevel(%q) = %v, %v; want %v", level.String(), parsed, err, level)
		}
	}
}

func TestLevelRefusesAnUnknownText(t *testing.T) {
	for _, text := range []string{"", "lister", "Lire"} {
		if _, err := ParseLevel(text); !errors.Is(err, ErrUnknownLevel) {
			t.Errorf("ParseLevel(%q) error = %v, want ErrUnknownLevel", text, err)
		}
	}
}

func TestLevelJSONKeepsTheFrenchText(t *testing.T) {
	data, err := json.Marshal(Access{ResourceFolder, LevelWrite})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"Resource":"dossier","Level":"écrire"}` {
		t.Errorf("JSON = %s", data)
	}
	var back Access
	if err := json.Unmarshal(data, &back); err != nil || back != (Access{ResourceFolder, LevelWrite}) {
		t.Errorf("decoded %+v, %v", back, err)
	}
	if err := json.Unmarshal([]byte(`{"Resource":"dossier","Level":"lister"}`), &back); !errors.Is(err, ErrUnknownLevel) {
		t.Errorf("unknown text decoded with error %v, want ErrUnknownLevel", err)
	}
	if _, err := Level(0).MarshalText(); !errors.Is(err, ErrUnknownLevel) {
		t.Errorf("the zero level marshalled with error %v, want ErrUnknownLevel", err)
	}
}

func TestBuilderAccessIsTheDeclaredResourceAndLevel(t *testing.T) {
	cmd, err := New("channel", "read").Access(ResourceConnection, LevelRead).Do(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Access != (Access{ResourceConnection, LevelRead}) {
		t.Errorf("Builder.Access declared %+v", cmd.Access)
	}
	bare, err := New("session", "info").Do(nil)
	if err != nil {
		t.Fatal(err)
	}
	if bare.Access.Valid() {
		t.Errorf("a command that declares no access is valid: %+v", bare.Access)
	}
}
