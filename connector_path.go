package contracts

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	maxConnectorWordBytes = 32
	maxScopedPathBytes    = 1024
)

var (
	// ErrInvalidConnectorWord reports a connector instance, family, kind,
	// operation, parameter or setting name outside [a-z0-9][a-z0-9_-]{0,31}.
	// The refusal does not repeat the text.
	ErrInvalidConnectorWord = errors.New("a connector name is 1 to 32 lowercase letters, digits, - or _, starting with a letter or a digit")
	// ErrInvalidScopedPath reports a path inside a connector instance that is
	// absolute, too long, not UTF-8, or that holds a backslash, an empty, . or
	// .. segment, a control character or an invisible or format character. The
	// refusal names the rule broken and does not repeat the text.
	ErrInvalidScopedPath = errors.New("not a path inside a connector instance")
)

// ConnectorName is a checked connector instance name, such as the name an
// operator gives a drive. Build one with [ParseConnectorName]. The zero value
// names no instance.
type ConnectorName struct {
	value string
}

// ParseConnectorName checks an instance name: 1 to 32 lowercase letters,
// digits, - or _, starting with a letter or a digit. Any other text returns an
// error matching [ErrInvalidConnectorWord].
func ParseConnectorName(raw string) (ConnectorName, error) {
	if !validConnectorWord(raw) {
		return ConnectorName{}, ErrInvalidConnectorWord
	}
	return ConnectorName{value: raw}, nil
}

// String renders the name as the operator wrote it.
func (n ConnectorName) String() string { return n.value }

// IsZero reports whether the name is the zero value, which names no instance.
func (n ConnectorName) IsZero() bool { return n.value == "" }

func validConnectorWord(raw string) bool {
	if raw == "" || len(raw) > maxConnectorWordBytes {
		return false
	}
	for index, char := range raw {
		lowerOrDigit := (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9')
		if !lowerOrDigit && (index == 0 || (char != '-' && char != '_')) {
			return false
		}
	}
	return true
}

// ScopedPath is a checked path inside a connector instance: relative, slash
// separated, UTF-8 in Unicode normalization form C, at most 1024 bytes, with
// no empty, . or .. segment, no backslash, no control character and no
// invisible or format character. Two canonically equivalent spellings, such as
// a precomposed é and an e followed by a combining accent, are one path. Two
// paths that only look alike, such as a Latin a and a Cyrillic а, stay two
// paths. Build one with [ParseScopedPath]. The zero value is the root of the
// instance.
type ScopedPath struct {
	clean string
}

// ParseScopedPath checks a path inside a connector instance, brings it to
// normalization form C and drops a trailing slash. The rules apply to the text
// as given and to its normalized form, so normalizing never lets a refused
// path through. A refused path returns an error matching
// [ErrInvalidScopedPath] that names the rule it breaks.
func ParseScopedPath(raw string) (ScopedPath, error) {
	if reason := scopedPathFault(raw); reason != "" {
		return ScopedPath{}, fmt.Errorf("%w: %s", ErrInvalidScopedPath, reason)
	}
	normalized := norm.NFC.String(raw)
	if reason := scopedPathFault(normalized); reason != "" {
		return ScopedPath{}, fmt.Errorf("%w: %s", ErrInvalidScopedPath, reason)
	}
	return ScopedPath{clean: strings.TrimRight(normalized, "/")}, nil
}

func scopedPathFault(raw string) string {
	switch {
	case len(raw) > maxScopedPathBytes:
		return "longer than 1024 bytes"
	case strings.HasPrefix(raw, "/"):
		return "absolute"
	case strings.ContainsRune(raw, '\\'):
		return "holds a backslash"
	case !utf8.ValidString(raw):
		return "not UTF-8"
	case strings.ContainsFunc(raw, unicode.IsControl):
		return "holds a control character"
	case strings.ContainsFunc(raw, invisibleRune):
		return "holds an invisible or format character"
	}
	trimmed := strings.TrimRight(raw, "/")
	if trimmed == "" {
		return ""
	}
	for segment := range strings.SplitSeq(trimmed, "/") {
		switch segment {
		case "":
			return "holds an empty segment"
		case ".", "..":
			return "holds a . or .. segment"
		}
	}
	return ""
}

func invisibleRune(char rune) bool {
	if char == ' ' {
		return false
	}
	return unicode.In(char, unicode.Cf, unicode.Co, unicode.Cs, unicode.Zs, unicode.Zl, unicode.Zp,
		unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector, unicode.Noncharacter_Code_Point)
}

// String renders the path, empty for the root.
func (p ScopedPath) String() string { return p.clean }

// IsRoot reports whether the path is the root of the instance.
func (p ScopedPath) IsRoot() bool { return p.clean == "" }

// Within reports whether p is scope or sits under it. Every path is within the
// root. A sibling that only shares a prefix is not: a/bc is not within a/b.
func (p ScopedPath) Within(scope ScopedPath) bool {
	return scope.IsRoot() || p.clean == scope.clean || strings.HasPrefix(p.clean, scope.clean+"/")
}
