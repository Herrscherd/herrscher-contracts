package gateway

import (
	"context"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type recGateway struct {
	manifest contracts.Manifest
	posts    []string
	replies  []string
	reacts   []string
	menus    []string
}

func (g *recGateway) Manifest() contracts.Manifest { return g.manifest }

func (g *recGateway) Post(_ context.Context, _ contracts.Conversation, text string) (contracts.MessageID, error) {
	g.posts = append(g.posts, text)
	return "mid", nil
}

func (g *recGateway) Reply(_ context.Context, _ contracts.Conversation, _ contracts.MessageID, text string) (contracts.MessageID, error) {
	g.replies = append(g.replies, text)
	return "mid", nil
}

func (g *recGateway) React(_ context.Context, _ contracts.Conversation, _ contracts.MessageID, emoji string) error {
	g.reacts = append(g.reacts, emoji)
	return nil
}

func (g *recGateway) Menu(_ context.Context, _ contracts.Conversation, _ contracts.MessageID, prompt string, _ []contracts.Choice) error {
	g.menus = append(g.menus, prompt)
	return nil
}

var _ Gateway = (*recGateway)(nil)

var _ Closer = closerStub{}

type closerStub struct{}

func (closerStub) Close(context.Context) error { return nil }

func TestInboundCarriesConversation(t *testing.T) {
	in := Inbound{Conversation: contracts.Conversation{Gateway: "discord", ID: "c1"}, Author: "leo", Text: "hi"}
	if in.Conversation.ID != "c1" || in.Author != "leo" {
		t.Fatalf("unexpected inbound %+v", in)
	}
}
