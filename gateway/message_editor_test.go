package gateway_test

import (
	"context"

	"github.com/Herrscherd/herrscher-contracts/gateway"
)

type messageEditor struct{}

func (messageEditor) Delete(context.Context, string, string) error { return nil }

func (messageEditor) Edit(context.Context, string, string, string) error { return nil }

var _ gateway.MessageEditor = messageEditor{}
