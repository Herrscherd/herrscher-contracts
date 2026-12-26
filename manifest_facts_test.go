package contracts

import (
	"errors"
	"testing"
)

func TestManifestCarriesItsMakerAndAccess(t *testing.T) {
	m := Manifest{Kind: "claude", Maker: "Anthropic", Access: AccessBoth}
	if m.Maker != "Anthropic" || m.Access != AccessBoth {
		t.Fatalf("Maker and Access not carried by manifest: %q, %q", m.Maker, m.Access)
	}
	var none Manifest
	if none.Maker != "" || none.Access != "" {
		t.Fatalf("Maker and Access must default to empty, got %q and %q", none.Maker, none.Access)
	}
}

func TestValidateManifestFactsAcceptsTheClosedAccessModes(t *testing.T) {
	for _, access := range []AccessMode{"", AccessSubscription, AccessKey, AccessBoth} {
		if err := ValidateManifestFacts(Manifest{Kind: "claude", Access: access}); err != nil {
			t.Fatalf("access %q refused: %v", access, err)
		}
	}
}

func TestValidateManifestFactsRefusesAnAccessOutsideTheClosedSet(t *testing.T) {
	for _, access := range []AccessMode{"oauth", "Subscription", "free text", "both "} {
		err := ValidateManifestFacts(Manifest{Kind: "claude", Access: access})
		if !errors.Is(err, ErrManifestAccess) {
			t.Fatalf("access %q: got %v, want ErrManifestAccess", access, err)
		}
	}
}

func TestValidateManifestFactsRefusesAMakerWithAControlCharacter(t *testing.T) {
	err := ValidateManifestFacts(Manifest{Kind: "claude", Maker: "Anthro\npic"})
	if !errors.Is(err, ErrManifestMaker) {
		t.Fatalf("got %v, want ErrManifestMaker", err)
	}
	if err := ValidateManifestFacts(Manifest{Kind: "claude", Maker: "Anthropic"}); err != nil {
		t.Fatalf("plain maker refused: %v", err)
	}
}
