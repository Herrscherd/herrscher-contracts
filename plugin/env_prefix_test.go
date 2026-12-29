package plugin

import (
	"errors"
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestRegisteringAPluginRefusesAnEnvPrefixTyped(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "bad", Category: contracts.CategoryMemory, EnvPrefixes: []string{"HOME"}}})
	want := []Refusal{{Kind: "bad", Prefix: "HOME", Rule: EnvPrefixShape}}
	if got := reg.Refusals(); !slices.Equal(got, want) {
		t.Fatalf("Refusals() = %+v, want %+v", got, want)
	}
	if len(reg.Plugins()) != 0 {
		t.Fatal("a plugin with a refused prefix was registered anyway")
	}
}

func TestRegisteringAPluginWithValidPrefixesRefusesNothing(t *testing.T) {
	var reg Registry
	reg.Register(Plugin{Manifest: contracts.Manifest{Kind: "ok", Category: contracts.CategoryMemory, EnvPrefixes: []string{"OBSIDIAN_"}}})
	if got := reg.Refusals(); len(got) != 0 {
		t.Fatalf("Refusals() = %+v, want none", got)
	}
}

func TestAnEnvPrefixIsRefusedWhenItWouldClearTooMuch(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		rule   EnvPrefixRule
	}{
		{name: "the empty prefix clears every name", prefix: "", rule: EnvPrefixEmpty},
		{name: "a single letter", prefix: "A", rule: EnvPrefixTooShort},
		{name: "two characters", prefix: "AB", rule: EnvPrefixTooShort},
		{name: "no trailing underscore", prefix: "AWS", rule: EnvPrefixShape},
		{name: "a bare system name", prefix: "HOME", rule: EnvPrefixShape},
		{name: "lower case", prefix: "aws_", rule: EnvPrefixShape},
		{name: "a leading digit", prefix: "1AB_", rule: EnvPrefixShape},
		{name: "a dash", prefix: "A-B_", rule: EnvPrefixShape},
		{name: "the loader's family", prefix: "LD_", rule: EnvPrefixReserved},
		{name: "a name inside the loader's family", prefix: "LD_PRE_", rule: EnvPrefixReserved},
		{name: "the desktop's family", prefix: "XDG_", rule: EnvPrefixReserved},
		{name: "the ssh agent's family", prefix: "SSH_", rule: EnvPrefixReserved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidEnvPrefix(tc.prefix)
			var typed *EnvPrefixError
			if !errors.As(err, &typed) || typed.Rule != tc.rule {
				t.Fatalf("ValidEnvPrefix(%q) = %v, want an *EnvPrefixError with rule %q", tc.prefix, err, tc.rule)
			}
		})
	}
}

func TestAnEnvPrefixNamingAPluginsOwnVariablesIsAccepted(t *testing.T) {
	for _, prefix := range []string{"OBSIDIAN_", "JEV_", "AWS_", "MY2_"} {
		if err := ValidEnvPrefix(prefix); err != nil {
			t.Fatalf("ValidEnvPrefix(%q) = %v, want nil", prefix, err)
		}
	}
}
