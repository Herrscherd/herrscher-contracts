package plugin

import (
	"context"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func mustParseForgeHost(t *testing.T, text string) contracts.ForgeHost {
	t.Helper()
	host, err := contracts.ParseForgeHost(text)
	if err != nil {
		t.Fatalf("ParseForgeHost(%q) error = %v", text, err)
	}
	return host
}

func nodeName(t *testing.T, text string) contracts.Name {
	t.Helper()
	name, err := contracts.ParseName(text)
	if err != nil {
		t.Fatalf("ParseName(%q): %v", text, err)
	}
	return name
}

func nop(context.Context, contracts.Input) (contracts.Result, error) { return contracts.Result{}, nil }
