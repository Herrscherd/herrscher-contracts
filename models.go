package contracts

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode"
)

// Errors returned by ValidateModels and NewGatewayCreds, matched with errors.Is.
var (
	ErrModelEmptyID        = errors.New("empty ID")
	ErrModelDuplicateID    = errors.New("duplicate ID")
	ErrModelEmptyLabel     = errors.New("empty label")
	ErrModelEmptyArg       = errors.New("empty argument")
	ErrModelControlChar    = errors.New("control character")
	ErrModelUnknownRoute   = errors.New("unknown route")
	ErrModelNegative       = errors.New("negative number")
	ErrModelNotFinite      = errors.New("number is not finite")
	ErrCredsMissing        = errors.New("gateway credentials: neither base URL nor token available")
	ErrCredsTokenNoURL     = errors.New("gateway credentials: token without a base URL")
	ErrCredsURLNoToken     = errors.New("gateway credentials: base URL without a token, refusing to run on the user's own subscription")
	ErrCredsURLControlChar = errors.New("gateway credentials: base URL contains a control character")
	ErrCredsTokenControl   = errors.New("gateway credentials: token contains a control character")
)

func hasControlChar(s string) bool {
	return strings.ContainsFunc(s, unicode.IsControl)
}

// Route says who serves a model.
type Route string

const (
	// RouteNative is the route on which the CLI uses the user's own authentication.
	RouteNative Route = "native"
	// RouteGateway is the route on which the CLI is pointed at the Neublox gateway.
	RouteGateway Route = "gateway"
)

// RoutePolicy bounds the routes a host is willing to serve.
type RoutePolicy string

const (
	// PolicyAll is the zero value: a host that configures nothing behaves as it did before this change.
	PolicyAll RoutePolicy = ""
	// PolicyGatewayOnly exposes only models served by the gateway.
	PolicyGatewayOnly RoutePolicy = "gateway-only"
)

// Allows reports whether the policy accepts this route.
func (p RoutePolicy) Allows(route Route) bool {
	if p == PolicyGatewayOnly {
		return route == RouteGateway
	}
	return true
}

// ModelSpec is a model a backend declares it knows how to run.
type ModelSpec struct {
	ID              string
	Label           string
	Arg             string
	Efforts         []string
	Route           Route
	InputPrice      float64
	OutputPrice     float64
	CacheReadPrice  float64
	CacheWritePrice float64
	ContextWindow   int
	Hidden          bool
}

// ValidateModels checks the integrity of a backend's catalog.
func ValidateModels(kind string, models []ModelSpec) error {
	seen := make(map[string]int, len(models))
	for index := range models {
		spec := &models[index]
		if err := validateModelIdentity(kind, index, spec, seen); err != nil {
			return err
		}
		if err := validateModelRequiredFields(kind, index, spec); err != nil {
			return err
		}
		if err := validateModelControlChars(kind, index, spec); err != nil {
			return err
		}
		if err := validateModelRoute(kind, index, spec); err != nil {
			return err
		}
		if err := validateModelNumbers(kind, index, spec); err != nil {
			return err
		}
	}
	return nil
}

func validateModelNumbers(kind string, index int, spec *ModelSpec) error {
	for _, price := range []struct {
		name  string
		value float64
	}{
		{"InputPrice", spec.InputPrice},
		{"OutputPrice", spec.OutputPrice},
		{"CacheReadPrice", spec.CacheReadPrice},
		{"CacheWritePrice", spec.CacheWritePrice},
	} {
		if err := validateModelPrice(kind, index, price.name, price.value); err != nil {
			return err
		}
	}
	if spec.ContextWindow < 0 {
		return fmt.Errorf("backend %q: model #%d, field ContextWindow: %w", kind, index, ErrModelNegative)
	}
	return nil
}

func validateModelPrice(kind string, index int, name string, price float64) error {
	if math.IsNaN(price) || math.IsInf(price, 0) {
		return fmt.Errorf("backend %q: model #%d, field %s: %w", kind, index, name, ErrModelNotFinite)
	}
	if price < 0 {
		return fmt.Errorf("backend %q: model #%d, field %s: %w", kind, index, name, ErrModelNegative)
	}
	return nil
}

func validateModelIdentity(kind string, index int, spec *ModelSpec, seen map[string]int) error {
	if strings.TrimSpace(spec.ID) == "" {
		return fmt.Errorf("backend %q: model #%d: %w", kind, index, ErrModelEmptyID)
	}
	if first, repeated := seen[spec.ID]; repeated {
		return fmt.Errorf("backend %q: model #%d repeats model #%d: %w", kind, index, first, ErrModelDuplicateID)
	}
	seen[spec.ID] = index
	return nil
}

func validateModelRequiredFields(kind string, index int, spec *ModelSpec) error {
	if strings.TrimSpace(spec.Label) == "" {
		return fmt.Errorf("backend %q: model #%d, field Label: %w", kind, index, ErrModelEmptyLabel)
	}
	if strings.TrimSpace(spec.Arg) == "" {
		return fmt.Errorf("backend %q: model #%d, field Arg: %w", kind, index, ErrModelEmptyArg)
	}
	return nil
}

func validateModelControlChars(kind string, index int, spec *ModelSpec) error {
	for _, field := range []struct{ name, value string }{
		{"ID", spec.ID}, {"Label", spec.Label}, {"Arg", spec.Arg},
	} {
		if hasControlChar(field.value) {
			return fmt.Errorf("backend %q: model #%d, field %s: %w", kind, index, field.name, ErrModelControlChar)
		}
	}
	for effortIndex, effort := range spec.Efforts {
		if hasControlChar(effort) {
			return fmt.Errorf("backend %q: model #%d, effort #%d: %w", kind, index, effortIndex, ErrModelControlChar)
		}
	}
	return nil
}

func validateModelRoute(kind string, index int, spec *ModelSpec) error {
	if spec.Route != RouteNative && spec.Route != RouteGateway {
		return fmt.Errorf("backend %q: model #%d, field Route: %w", kind, index, ErrModelUnknownRoute)
	}
	return nil
}

// FilterModels is the resolution view: it keeps the models the policy allows, Hidden ones included, so a session or agent recorded with a hidden model still finds its route by ID.
func FilterModels(models []ModelSpec, policy RoutePolicy) []ModelSpec {
	out := make([]ModelSpec, 0, len(models))
	for index := range models {
		if policy.Allows(models[index].Route) {
			out = append(out, models[index])
		}
	}
	return out
}

// SelectableModels is the selector view: the models the policy allows, minus the Hidden ones.
func SelectableModels(models []ModelSpec, policy RoutePolicy) []ModelSpec {
	allowed := FilterModels(models, policy)
	out := make([]ModelSpec, 0, len(allowed))
	for index := range allowed {
		if !allowed[index].Hidden {
			out = append(out, allowed[index])
		}
	}
	return out
}

// GatewayCreds is the (base URL, token) pair a gateway route requires.
type GatewayCreds struct {
	baseURL string
	token   string
}

// BaseURL is the gateway URL.
func (c GatewayCreds) BaseURL() string { return c.baseURL }

// Token is the authentication token.
func (c GatewayCreds) Token() string { return c.token }

// NewGatewayCreds builds a complete pair, or fails.
func NewGatewayCreds(baseURL, token string) (GatewayCreds, error) {
	baseURL, token = strings.TrimSpace(baseURL), strings.TrimSpace(token)
	switch {
	case baseURL == "" && token == "":
		return GatewayCreds{}, ErrCredsMissing
	case baseURL == "":
		return GatewayCreds{}, ErrCredsTokenNoURL
	case token == "":
		return GatewayCreds{}, ErrCredsURLNoToken
	case hasControlChar(baseURL):
		return GatewayCreds{}, ErrCredsURLControlChar
	case hasControlChar(token):
		return GatewayCreds{}, ErrCredsTokenControl
	}
	return GatewayCreds{baseURL: baseURL, token: token}, nil
}
