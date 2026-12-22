package contracts

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

// ErrSignedOut is the answer of a [ModelDiscoverer] whose vendor lists nothing until the account is signed in, matched with errors.Is.
var ErrSignedOut = errors.New("signed out")

// DiscoveryAccess is what the host hands a discovery function: the gateway pair it holds, the route policy it enforces and the environment reader.
type DiscoveryAccess struct {
	Gateway GatewayCreds
	Policy  RoutePolicy
	Getenv  func(string) string
}

// ModelDiscoverer lists the models a vendor serves now; no listing on this machine means no models and no error, and an account to sign in first means [ErrSignedOut].
type ModelDiscoverer func(ctx context.Context, access DiscoveryAccess) ([]ModelSpec, error)

// PrepareDiscovered turns the answer of a [ModelDiscoverer] into the catalog of its backend: a model without a label takes its ID, a negative context window is unknown, the second of two models with the same route and argument is dropped. One invalid entry refuses the whole list.
func PrepareDiscovered(kind string, discovered []ModelSpec) ([]ModelSpec, error) {
	named := make([]ModelSpec, len(discovered))
	copy(named, discovered)
	for index := range named {
		if named[index].Label == "" {
			named[index].Label = named[index].ID
		}
		named[index].ContextWindow = max(named[index].ContextWindow, 0)
	}
	if err := ValidateModels(kind, named); err != nil {
		return nil, fmt.Errorf("discovered catalog: %w", err)
	}
	return dropRepeatedArguments(named), nil
}

func dropRepeatedArguments(models []ModelSpec) []ModelSpec {
	type invocation struct {
		route Route
		arg   string
	}
	seen := make(map[invocation]bool, len(models))
	return slices.DeleteFunc(models, func(spec ModelSpec) bool {
		key := invocation{route: spec.Route, arg: spec.Arg}
		repeated := seen[key]
		seen[key] = true
		return repeated
	})
}
