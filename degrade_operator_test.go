package contracts

import (
	"context"
	"errors"
	"testing"
)

type operatorGateway struct {
	recGateway

	private   []string
	withdrawn []MessageID
}

func (g *operatorGateway) PostForOperator(_ context.Context, _ Conversation, text string) (MessageID, error) {
	g.private = append(g.private, text)
	return "p1,p2", nil
}

func (g *operatorGateway) WithdrawForOperator(_ context.Context, _ Conversation, msg MessageID) error {
	g.withdrawn = append(g.withdrawn, msg)
	return nil
}

type operatorSink struct {
	operatorGateway
}

func (s *operatorSink) EmitTo(Conversation, Event) {}

func TestDegradeKeepsTheOperatorPortOfAGatewayThatHasIt(t *testing.T) {
	ctx, conv := context.Background(), Conversation{Gateway: "discord", ID: "c"}
	plain, sink := &operatorGateway{}, &operatorSink{}
	for _, tc := range []struct {
		name  string
		inner *operatorGateway
		outer Gateway
	}{{"plain", plain, Degrade(plain)}, {"event sink", &sink.operatorGateway, Degrade(sink)}} {
		poster, ok := OperatorPosterOf(tc.outer)
		if !ok {
			t.Fatalf("%s: OperatorPosterOf(Degrade(g)) = false, want the port of g", tc.name)
		}
		id, err := poster.PostForOperator(ctx, conv, "link")
		if err != nil || id != "p1,p2" {
			t.Fatalf("%s: PostForOperator = %q, %v", tc.name, id, err)
		}
		if err := poster.WithdrawForOperator(ctx, conv, id); err != nil {
			t.Fatalf("%s: WithdrawForOperator: %v", tc.name, err)
		}
		if len(tc.inner.private) != 1 || len(tc.inner.withdrawn) != 1 || tc.inner.withdrawn[0] != "p1,p2" || len(tc.inner.posts) != 0 {
			t.Fatalf("%s: inner saw private %v, withdrawn %v, posts %v", tc.name, tc.inner.private, tc.inner.withdrawn, tc.inner.posts)
		}
	}
}

func TestDegradeNeverPostsForTheOperatorThroughAnotherPort(t *testing.T) {
	ctx, conv := context.Background(), Conversation{Gateway: "term", ID: "c"}
	inner := &recGateway{manifest: Manifest{Capabilities: full()}}
	wrapped := Degrade(inner)
	if _, ok := OperatorPosterOf(wrapped); ok {
		t.Fatal("OperatorPosterOf(Degrade(g)) = true for a gateway without the port")
	}
	poster, ok := wrapped.(OperatorPoster)
	if !ok {
		t.Fatal("the Degrade wrapper does not carry the port")
	}
	if _, err := poster.PostForOperator(ctx, conv, "link"); !errors.Is(err, ErrNoOperatorPost) {
		t.Fatalf("PostForOperator = %v, want ErrNoOperatorPost", err)
	}
	if err := poster.WithdrawForOperator(ctx, conv, "m"); !errors.Is(err, ErrNoOperatorPost) {
		t.Fatalf("WithdrawForOperator = %v, want ErrNoOperatorPost", err)
	}
	if len(inner.posts)+len(inner.replies)+len(inner.menus) != 0 {
		t.Fatalf("the text went through another port: posts %v, replies %v, menus %v", inner.posts, inner.replies, inner.menus)
	}
}
