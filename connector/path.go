package connector

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Herrscherd/herrscher-contracts/internal/pathtext"
)

const (
	maxScopedPathBytes = 1024
)

// ErrInvalidScopedPath reports a path inside a connector instance that is absolute, too long, not UTF-8, or that holds a backslash, an empty, .
var ErrInvalidScopedPath = errors.New("not a path inside a connector instance")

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
