package contracts_test

import (
	"context"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type messageEditor struct{}

func (messageEditor) Delete(context.Context, string, string) error { return nil }

func (messageEditor) Edit(context.Context, string, string, string) error { return nil }

var _ contracts.MessageEditor = messageEditor{}
