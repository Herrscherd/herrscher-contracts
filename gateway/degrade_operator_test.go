package gateway

import (
	"context"
	"errors"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/i18n"
)

func operatorNotice() contracts.Notice {
	return contracts.Notice{Code: contracts.CodeConnectorReconnect, Args: []contracts.Arg{contracts.Text("Family", "family-c"), contracts.Text("Instance", "instance-1"), contracts.Text("Kind", "kind-x")}}
}

type operatorGateway struct {
	recGateway

	private   []contracts.Notice
	withdrawn []contracts.MessageID
}

func (g *operatorGateway) PostNoticeForOperator(_ context.Context, _ contracts.Conversation, _ i18n.Language, notice contracts.Notice) (contracts.MessageID, error) {
	g.private = append(g.private, notice)
	return "p1,p2", nil
}

func (g *operatorGateway) WithdrawForOperator(_ context.Context, _ contracts.Conversation, msg contracts.MessageID) error {
	g.withdrawn = append(g.withdrawn, msg)
	return nil
}

type operatorSink struct {
	operatorGateway
}

func (s *operatorSink) EmitTo(contracts.Conversation, contracts.Event) {}

func TestDegradeKeepsTheOperatorPortOfAGatewayThatHasIt(t *testing.T) {
	ctx, conv := context.Background(), contracts.Conversation{Gateway: "discord", ID: "c"}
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
		id, err := poster.PostNoticeForOperator(ctx, conv, i18n.English, operatorNotice())
		if err != nil || id != "p1,p2" {
			t.Fatalf("%s: PostNoticeForOperator = %q, %v", tc.name, id, err)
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
	ctx, conv := context.Background(), contracts.Conversation{Gateway: "term", ID: "c"}
	inner := &recGateway{manifest: contracts.Manifest{Capabilities: full()}}
	wrapped := Degrade(inner)
	if _, ok := OperatorPosterOf(wrapped); ok {
		t.Fatal("OperatorPosterOf(Degrade(g)) = true for a gateway without the port")
	}
	poster, ok := wrapped.(OperatorPoster)
	if !ok {
		t.Fatal("the Degrade wrapper does not carry the port")
	}
	if _, err := poster.PostNoticeForOperator(ctx, conv, i18n.English, operatorNotice()); !errors.Is(err, ErrNoOperatorPost) {
		t.Fatalf("PostNoticeForOperator = %v, want ErrNoOperatorPost", err)
	}
	if err := poster.WithdrawForOperator(ctx, conv, "m"); !errors.Is(err, ErrNoOperatorPost) {
		t.Fatalf("WithdrawForOperator = %v, want ErrNoOperatorPost", err)
	}
	if len(inner.posts)+len(inner.replies)+len(inner.menus) != 0 {
		t.Fatalf("the text went through another port: posts %v, replies %v, menus %v", inner.posts, inner.replies, inner.menus)
	}
}
