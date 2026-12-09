package contracts

import (
	"fmt"
	"strings"
)

// EnvPrefixRule names the rule a declared environment prefix breaks.
type EnvPrefixRule string

const (
	// EnvPrefixEmpty refuses the empty prefix, which would clear every variable.
	EnvPrefixEmpty EnvPrefixRule = "empty"
	// EnvPrefixTooShort refuses a prefix under three characters.
	EnvPrefixTooShort EnvPrefixRule = "too-short"
	// EnvPrefixShape refuses a prefix that is not upper case letters, digits and underscores, starting with a letter and ending with an underscore.
	EnvPrefixShape EnvPrefixRule = "shape"
	// EnvPrefixReserved refuses a prefix that reaches into a family of variables the host and the system read.
	EnvPrefixReserved EnvPrefixRule = "reserved"
)

const minEnvPrefixLength = 3

// EnvPrefixError refuses an environment prefix a plugin declares; Rule names the rule it breaks.
type EnvPrefixError struct {
	Prefix string
	Rule   EnvPrefixRule
}

func (e *EnvPrefixError) Error() string {
	return fmt.Sprintf("environment prefix %q refused: %s", e.Prefix, e.Rule)
}

// ValidEnvPrefix reports whether prefix may clear the environment variables it names, as an *EnvPrefixError when it may not.
func ValidEnvPrefix(prefix string) error {
	switch {
	case prefix == "":
		return &EnvPrefixError{Prefix: prefix, Rule: EnvPrefixEmpty}
	case len(prefix) < minEnvPrefixLength:
		return &EnvPrefixError{Prefix: prefix, Rule: EnvPrefixTooShort}
	case !wellFormedEnvPrefix(prefix):
		return &EnvPrefixError{Prefix: prefix, Rule: EnvPrefixShape}
	case reservedEnvPrefix(prefix):
		return &EnvPrefixError{Prefix: prefix, Rule: EnvPrefixReserved}
	}
	return nil
}

func wellFormedEnvPrefix(prefix string) bool {
	if !strings.HasSuffix(prefix, "_") || prefix[0] < 'A' || prefix[0] > 'Z' {
		return false
	}
	for index := range len(prefix) {
		char := prefix[index]
		if (char < 'A' || char > 'Z') && (char < '0' || char > '9') && char != '_' {
			return false
		}
	}
	return true
}

func reservedEnvPrefix(prefix string) bool {
	for _, reserved := range []string{"LD_", "DYLD_", "XDG_", "SSH_"} {
		if strings.HasPrefix(prefix, reserved) || strings.HasPrefix(reserved, prefix) {
			return true
		}
	}
	return false
}
