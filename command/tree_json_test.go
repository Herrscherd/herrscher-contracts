package command

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func specFixture() Spec {
	return Spec{
		Path:   []string{"agent", "create"},
		Help:   "create a durable companion agent",
		Params: []SpecParam{{Name: "name", Help: "agent name", Required: true, Value: true, Shown: ShownPlain}, {Name: "token", Shown: ShownSecret}},
		Effect: contracts.EffectWrite,
		Access: &contracts.Access{Resource: contracts.ResourceConnection, Level: contracts.LevelWrite},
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
	if back.Effect != contracts.EffectWrite || back.Bound != time.Minute || back.Params[1].Shown != ShownSecret || back.Access == nil || back.Access.Level != contracts.LevelWrite {
		t.Fatalf("round trip lost a fact: %+v", back)
	}
}

func TestEachEffectAndShownRoundTripAsText(t *testing.T) {
	for _, effect := range []contracts.Effect{contracts.EffectRead, contracts.EffectWrite, contracts.EffectSend, contracts.EffectAdmin} {
		text, err := effect.MarshalText()
		if err != nil {
			t.Fatalf("MarshalText(%v) = %v", effect, err)
		}
		var back contracts.Effect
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
	if _, err := contracts.Effect(0).MarshalText(); !errors.Is(err, contracts.ErrUnknownEffect) {
		t.Fatalf("MarshalText(zero effect) = %v, want ErrUnknownEffect", err)
	}
	if _, err := json.Marshal(Spec{Path: []string{"x"}}); !errors.Is(err, contracts.ErrUnknownEffect) {
		t.Fatalf("Marshal(Spec with no declared effect) = %v, want ErrUnknownEffect", err)
	}
	if _, err := Shown(0).MarshalText(); !errors.Is(err, ErrUnknownShown) {
		t.Fatalf("MarshalText(zero shown) = %v, want ErrUnknownShown", err)
	}
	var effect contracts.Effect
	if err := effect.UnmarshalText([]byte("lire")); !errors.Is(err, contracts.ErrUnknownEffect) {
		t.Fatalf("UnmarshalText(lire) = %v, want ErrUnknownEffect", err)
	}
	var shown Shown
	if err := shown.UnmarshalText([]byte("masqué")); !errors.Is(err, ErrUnknownShown) {
		t.Fatalf("UnmarshalText(masqué) = %v, want ErrUnknownShown", err)
	}
	var spec Spec
	if err := json.Unmarshal([]byte(`{"path":["x"],"effect":"lire","bound":0}`), &spec); !errors.Is(err, contracts.ErrUnknownEffect) {
		t.Fatalf("Unmarshal(unknown effect) = %v, want ErrUnknownEffect", err)
	}
}
