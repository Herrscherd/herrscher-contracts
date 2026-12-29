package connector

import (
	"context"
	"errors"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// ErrPeerNotPermitted reports an instance a connector asked for without declaring it in its own settings.
var ErrPeerNotPermitted = errors.New("the connector does not declare this instance")

// ErrPeerAbsent reports an instance a connector declares that the host no longer holds.
var ErrPeerAbsent = errors.New("a declared instance is absent")

// ErrPeerNotOffered reports a peer whose connector gives no value to the instances that declare it.
var ErrPeerNotOffered = errors.New("this connector offers nothing to its peers")

// PeerNotPermittedError names the instance a connector asked for without declaring it, so the host can say which one it refused.
type PeerNotPermittedError struct {
	Peer contracts.ConnectorName
}

// Error describes the refused instance.
func (e *PeerNotPermittedError) Error() string {
	return "the instance " + e.Peer.String() + " is not declared by this connector"
}

// Is reports that the error is [ErrPeerNotPermitted].
func (e *PeerNotPermittedError) Is(target error) bool { return target == ErrPeerNotPermitted }

// PeerAbsentError names the declared instance that the host no longer holds, so the connector can tell the operator which one to fix.
type PeerAbsentError struct {
	Peer contracts.ConnectorName
}

// Error describes the absent instance.
func (e *PeerAbsentError) Error() string {
	return "the declared instance " + e.Peer.String() + " is absent"
}

// Is reports that the error is [ErrPeerAbsent].
func (e *PeerAbsentError) Is(target error) bool { return target == ErrPeerAbsent }

// PeerResolver is what the host gives a connector through [connector.Config.Peers]: Peer returns the value the peer connector offers its peers, built from that peer's own config and secrets. It answers only for an instance the connector declares in its settings, and the connector asserts the interface it needs on the value it gets.
type PeerResolver interface {
	Peer(ctx context.Context, name contracts.ConnectorName) (any, error)
}
