package contracts

import (
	"context"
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

func TestConnectorDeclaresOnlyWhatItsHookReturns(t *testing.T) {
	declared := mustName(t, "voisin")
	connector := NewConnector[int]("agenda", nil, nil).WithHooks(ConnectorHooks{
		DeclarePeers: func(settings PluginConfig) ([]ConnectorName, error) {
			if settings.Get("pairs") == "" {
				return nil, nil
			}
			return []ConnectorName{declared}, nil
		},
	})

	none, err := connector.DeclaredPeers(PluginConfig{})
	if err != nil || len(none) != 0 {
		t.Fatalf("no setting must declare no peer, got %v, %v", none, err)
	}
	some, err := connector.DeclaredPeers(PluginConfig{Settings: map[string]string{"pairs": "voisin"}})
	if err != nil || len(some) != 1 || some[0] != declared {
		t.Fatalf("the hook must declare voisin, got %v, %v", some, err)
	}
}

func TestConnectorWithoutHooksDeclaresNothingAndOffersNothing(t *testing.T) {
	connector := NewConnector[int]("agenda", nil, nil)
	if peers, err := connector.DeclaredPeers(PluginConfig{}); err != nil || peers != nil {
		t.Fatalf("a connector without DeclarePeers declares nothing, got %v, %v", peers, err)
	}
	if _, err := connector.Peer(context.Background(), ConnectorConfig{}, nil); !errors.Is(err, ErrPeerNotOffered) {
		t.Fatalf("a connector without Peer must refuse with ErrPeerNotOffered, got %v", err)
	}
}

func TestDeclarationRefusalComesBackAsTheHookError(t *testing.T) {
	refusal := errors.New("pairs is malformed")
	connector := NewConnector[int]("agenda", nil, nil).WithHooks(ConnectorHooks{
		DeclarePeers: func(PluginConfig) ([]ConnectorName, error) { return nil, refusal },
	})
	if _, err := connector.DeclaredPeers(PluginConfig{}); !errors.Is(err, refusal) {
		t.Fatalf("DeclaredPeers must return the hook error, got %v", err)
	}
}

type answerer interface{ Answer() string }

type fixedAnswer struct{}

func (fixedAnswer) Answer() string { return "ok" }

func TestPeerValueIsAssertedByTheConsumer(t *testing.T) {
	connector := NewConnector[int]("voisin", nil, nil).WithHooks(ConnectorHooks{
		Peer: func(context.Context, ConnectorConfig, ConnectorSecrets) (any, error) { return fixedAnswer{}, nil },
	})
	value, err := connector.Peer(context.Background(), ConnectorConfig{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	answering, ok := value.(answerer)
	if !ok || answering.Answer() != "ok" {
		t.Fatalf("the peer value %T must be asserted by the consumer and answer ok", value)
	}
}
