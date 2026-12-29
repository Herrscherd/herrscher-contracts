package gateway

import (
	"testing"
)

type ownedGateway struct {
	recGateway

	owner string
}

func (g *ownedGateway) OwnerIdentity() string { return g.owner }

type wrappingGateway struct {
	recGateway

	inner Gateway
}

func (g *wrappingGateway) Unwrap() Gateway { return g.inner }

func TestOwnerIdentityOfReadsThroughWrappers(t *testing.T) {
	owned := &ownedGateway{owner: "chat:42"}
	if got := OwnerIdentityOf(&wrappingGateway{inner: owned}); got != "chat:42" {
		t.Fatalf("OwnerIdentityOf = %q, want chat:42", got)
	}
}

func TestOwnerIdentityOfIsEmptyForAGatewayThatDeclaresNoOwner(t *testing.T) {
	if got := OwnerIdentityOf(&recGateway{}); got != "" {
		t.Fatalf("OwnerIdentityOf = %q, want empty", got)
	}
}
