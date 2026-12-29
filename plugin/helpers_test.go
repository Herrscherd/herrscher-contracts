package plugin

import (
	"context"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/command"
)

func mustParseForgeHost(t *testing.T, text string) contracts.ForgeHost {
	t.Helper()
	host, err := contracts.ParseForgeHost(text)
	if err != nil {
		t.Fatalf("ParseForgeHost(%q) error = %v", text, err)
	}
	return host
}

func nodeName(t *testing.T, text string) command.Name {
	t.Helper()
	name, err := command.ParseName(text)
	if err != nil {
		t.Fatalf("ParseName(%q): %v", text, err)
	}
	return name
}

func nop(context.Context, command.Input) (contracts.Result, error) { return contracts.Result{}, nil }
