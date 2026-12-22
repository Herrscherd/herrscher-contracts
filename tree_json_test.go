package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func specFixture() Spec {
	return Spec{
		Path:   []string{"agent", "create"},
		Help:   "create a durable companion agent",
		Params: []SpecParam{{Name: "name", Help: "agent name", Required: true, Value: true, Shown: ShownPlain}, {Name: "token", Shown: ShownSecret}},
		Effect: EffectWrite,
		Access: &Access{Resource: ResourceConnection, Level: LevelWrite},
		Tool:   true,
		Bound:  time.Minute,
	}
}

func TestSpecJSONHasTheWireShape(t *testing.T) {
	raw, err := json.Marshal(specFixture())
	if err != nil {
		t.Fatalf("Marshal(Spec) = %v", err)
	}
	const want = `{"path":["agent","create"],"help":"create a durable companion agent","params":[{"name":"name","help":"agent name","required":true,"value":true,"shown":"plain"},{"name":"token","shown":"secret"}],"effect":"write","access":{"Resource":"connexion","Level":"écrire"},"tool":true,"bound":60000000000}`
	if string(raw) != want {
		t.Fatalf("Marshal(Spec) =\n%s\nwant\n%s", raw, want)
	}
}

func TestSpecJSONRoundTrips(t *testing.T) {
	raw, err := json.Marshal(specFixture())
	if err != nil {
		t.Fatalf("Marshal(Spec) = %v", err)
	}
	var back Spec
	if unmarshalErr := json.Unmarshal(raw, &back); unmarshalErr != nil {
		t.Fatalf("Unmarshal(Spec) = %v", unmarshalErr)
	}
	again, remarshalErr := json.Marshal(back)
	if remarshalErr != nil {
		t.Fatalf("Marshal(back) = %v", remarshalErr)
	}
	if !bytes.Equal(again, raw) {
		t.Fatalf("round trip = %s, want %s", again, raw)
	}
	if back.Effect != EffectWrite || back.Bound != time.Minute || back.Params[1].Shown != ShownSecret || back.Access == nil || back.Access.Level != LevelWrite {
		t.Fatalf("round trip lost a fact: %+v", back)
	}
}

func TestEachEffectAndShownRoundTripAsText(t *testing.T) {
	for _, effect := range []Effect{EffectRead, EffectWrite, EffectSend, EffectAdmin} {
		text, err := effect.MarshalText()
		if err != nil {
			t.Fatalf("MarshalText(%v) = %v", effect, err)
		}
		var back Effect
		if err := back.UnmarshalText(text); err != nil || back != effect {
			t.Fatalf("UnmarshalText(%q) = %v, %v, want %v", text, back, err, effect)
		}
	}
	for _, shown := range []Shown{ShownPlain, ShownSecret, ShownCredentialURL, ShownCommand} {
		text, err := shown.MarshalText()
		if err != nil {
			t.Fatalf("MarshalText(%v) = %v", shown, err)
		}
		var back Shown
		if err := back.UnmarshalText(text); err != nil || back != shown {
			t.Fatalf("UnmarshalText(%q) = %v, %v, want %v", text, back, err, shown)
		}
	}
}

func TestAnUnknownEffectOrShownIsRefused(t *testing.T) {
	if _, err := Effect(0).MarshalText(); !errors.Is(err, ErrUnknownEffect) {
		t.Fatalf("MarshalText(zero effect) = %v, want ErrUnknownEffect", err)
	}
	raw, err := json.Marshal(Spec{Path: []string{"x"}})
	if err != nil {
		t.Fatalf("Marshal(Spec with no declared effect) = %v, want no error", err)
	}
	if bytes.Contains(raw, []byte(`"effect"`)) {
		t.Fatalf("Marshal(Spec with no declared effect) = %s, want the effect omitted", raw)
	}
	if _, err := Shown(0).MarshalText(); !errors.Is(err, ErrUnknownShown) {
		t.Fatalf("MarshalText(zero shown) = %v, want ErrUnknownShown", err)
	}
	var effect Effect
	if err := effect.UnmarshalText([]byte("lire")); !errors.Is(err, ErrUnknownEffect) {
		t.Fatalf("UnmarshalText(lire) = %v, want ErrUnknownEffect", err)
	}
	var shown Shown
	if err := shown.UnmarshalText([]byte("masqué")); !errors.Is(err, ErrUnknownShown) {
		t.Fatalf("UnmarshalText(masqué) = %v, want ErrUnknownShown", err)
	}
	var spec Spec
	if err := json.Unmarshal([]byte(`{"path":["x"],"effect":"lire","bound":0}`), &spec); !errors.Is(err, ErrUnknownEffect) {
		t.Fatalf("Unmarshal(unknown effect) = %v, want ErrUnknownEffect", err)
	}
}
