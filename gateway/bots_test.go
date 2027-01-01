package gateway

import (
	"context"
	"errors"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

type deskGateway struct{ Gateway }

func (deskGateway) BotStanding(context.Context, string, i18n.Language) (BotStanding, error) {
	return BotStanding{Handle: "rin"}, nil
}

func (deskGateway) WriteBotProfile(context.Context, string, BotProfileChange) error { return nil }

func (deskGateway) RefreshBot(context.Context, string) error { return nil }

func (deskGateway) RenameBot(context.Context, string, string) error { return nil }

func (deskGateway) FindBotPlace(context.Context, string, string) (string, error) { return "42", nil }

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

type renamingGateway struct{ Gateway }

func (renamingGateway) RenameBot(context.Context, string, string) error { return ErrNoOwnBot }

func TestAGatewayThatOnlyRenamesIsFoundThroughAWrapper(t *testing.T) {
	wrapped := wrappedDeskGateway{inner: renamingGateway{}}
	renamer, ok := BotRenamerOf(wrapped)
	if !ok {
		t.Fatal("the renaming port of the wrapped gateway is not found")
	}
	if err := renamer.RenameBot(t.Context(), "rin", "ran"); !errors.Is(err, ErrNoOwnBot) {
		t.Fatalf("error = %v, want the one of the wrapped gateway", err)
	}
	if _, ok := BotDeskOf(wrapped); ok {
		t.Fatal("a gateway that only renames was given a whole desk")
	}
}

func TestADeskRenamesAndAGatewayWithoutBotsDoesNot(t *testing.T) {
	if _, ok := BotRenamerOf(deskGateway{}); !ok {
		t.Fatal("a desk has no renaming port")
	}
	if _, ok := BotRenamerOf(wrappedDeskGateway{}); ok {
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
