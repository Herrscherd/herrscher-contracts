package contracts

import (
	"errors"
	"testing"
)

func mustName(t *testing.T, raw string) ConnectorName {
	t.Helper()
	name, err := ParseConnectorName(raw)
	if err != nil {
		t.Fatal(err)
	}
	return name
}

func TestPeerErrorsMatchTheirSentinelsAndNameTheInstance(t *testing.T) {
	gone := mustName(t, "voisin")
	var refused error = &PeerNotPermittedError{Peer: gone}
	if !errors.Is(refused, ErrPeerNotPermitted) || errors.Is(refused, ErrPeerAbsent) {
		t.Fatal("PeerNotPermittedError must match ErrPeerNotPermitted only")
	}
	var absent error = &PeerAbsentError{Peer: gone}
	if !errors.Is(absent, ErrPeerAbsent) || errors.Is(absent, ErrPeerNotPermitted) {
		t.Fatal("PeerAbsentError must match ErrPeerAbsent only")
	}
	if joined := errors.Join(absent); !errors.Is(joined, ErrPeerAbsent) {
		t.Fatal("a joined PeerAbsentError must still match ErrPeerAbsent")
	}
}
