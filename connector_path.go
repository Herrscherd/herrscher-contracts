package contracts

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/internal/connectorword"
	"github.com/Herrscherd/herrscher-contracts/internal/pathtext"
)

const (
	maxScopedPathBytes = 1024
)

var (
	// ErrInvalidConnectorWord reports a connector instance, family, kind, operation, parameter or setting name outside [a-z0-9][a-z0-9_-]{0,31}.
	ErrInvalidConnectorWord = errors.New("a connector name is 1 to 32 lowercase letters, digits, - or _, starting with a letter or a digit")
	// ErrInvalidScopedPath reports a path inside a connector instance that is absolute, too long, not UTF-8, or that holds a backslash, an empty, .
	ErrInvalidScopedPath = errors.New("not a path inside a connector instance")
)

// ConnectorName is a checked connector instance name, such as the name an operator gives an instance.
type ConnectorName struct {
	value string
}

// ParseConnectorName checks an instance name: 1 to 32 lowercase letters, digits, - or _, starting with a letter or a digit.
func ParseConnectorName(raw string) (ConnectorName, error) {
	if !connectorword.Valid(raw) {
		return ConnectorName{}, ErrInvalidConnectorWord
	}
	return ConnectorName{value: raw}, nil
}

// String renders the name as the operator wrote it.
func (n ConnectorName) String() string { return n.value }

// IsZero reports whether the name is the zero value, which names no instance.
func (n ConnectorName) IsZero() bool { return n.value == "" }

// ScopedPath is a checked path inside a connector instance: relative, slash separated, UTF-8, at most 1024 bytes, with no empty, .
type ScopedPath struct {
	clean string
}

// ParseScopedPath checks a path inside a connector instance and drops a trailing slash, keeping every other byte as given.
func ParseScopedPath(raw string) (ScopedPath, error) {
	if reason := scopedPathFault(raw); reason != "" {
		return ScopedPath{}, fmt.Errorf("%w: %s", ErrInvalidScopedPath, reason)
	}
	return ScopedPath{clean: strings.TrimRight(raw, "/")}, nil
}

func scopedPathFault(raw string) string {
	switch {
	case len(raw) > maxScopedPathBytes:
		return "longer than 1024 bytes"
	case strings.HasPrefix(raw, "/"):
		return "absolute"
	}
	trimmed := strings.TrimRight(raw, "/")
	if trimmed == "" {
		return ""
	}
	return pathtext.Fault(trimmed)
}

// String renders the path, empty for the root.
func (p ScopedPath) String() string { return p.clean }

// IsRoot reports whether the path is the root of the instance.
func (p ScopedPath) IsRoot() bool { return p.clean == "" }

// Within reports whether p is scope or sits under it.
func (p ScopedPath) Within(scope ScopedPath) bool {
	return scope.IsRoot() || p.clean == scope.clean || strings.HasPrefix(p.clean, scope.clean+"/")
}
