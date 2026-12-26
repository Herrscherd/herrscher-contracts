package contracts

import (
	"context"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

type deskGateway struct{ Gateway }

func (deskGateway) BotStanding(context.Context, string, i18n.Language) (BotStanding, error) {
	return BotStanding{Handle: "rin"}, nil
}

func (deskGateway) WriteBotProfile(context.Context, string, BotProfileChange) error { return nil }

func (deskGateway) RefreshBot(context.Context, string) error { return nil }

type wrappedDeskGateway struct {
	Gateway

	inner Gateway
}

func (w wrappedDeskGateway) Unwrap() Gateway { return w.inner }

func TestBotDeskIsFoundThroughAWrapper(t *testing.T) {
	desk, ok := BotDeskOf(wrappedDeskGateway{inner: deskGateway{}})
	if !ok {
		t.Fatal("the port of the wrapped gateway is not found")
	}
	standing, err := desk.BotStanding(t.Context(), "rin", i18n.English)
	if err != nil || standing.Handle != "rin" {
		t.Fatalf("standing = %+v, %v", standing, err)
	}
}

func TestAGatewayWithoutBotsHasNoDesk(t *testing.T) {
	if _, ok := BotDeskOf(wrappedDeskGateway{inner: wrappedDeskGateway{}}); ok {
		t.Fatal("a gateway without the port was given one")
	}
}

func TestBotTextKindNamesItsEmphasis(t *testing.T) {
	names := map[BotTextKind]string{BotTextPlain: "plain", BotTextStrong: "strong", BotTextCode: "code", BotTextCode + 1: "plain"}
	for kind, want := range names {
		if got := kind.String(); got != want {
			t.Errorf("kind %d = %q, want %q", kind, got, want)
		}
	}
}

func TestEveryBotTriggerIsOn(t *testing.T) {
	if got := EveryBotTrigger(); !got.Mentions || !got.Replies || !got.Private {
		t.Fatalf("triggers = %+v", got)
	}
}
