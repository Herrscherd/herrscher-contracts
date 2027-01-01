package gateway

import (
	"context"
	"testing"
)

type gatedGateway struct{ Gateway }

func (gatedGateway) AdmittedChats(context.Context) ([]AdmittedChat, error) {
	return []AdmittedChat{{ID: "7", Title: "ops", Shared: true}}, nil
}

func (gatedGateway) AdmitChat(context.Context, string, KeepSetting) error { return nil }

func TestChatGateIsFoundThroughAWrapper(t *testing.T) {
	gate, ok := ChatGateOf(wrappedDeskGateway{inner: gatedGateway{}})
	if !ok {
		t.Fatal("the port of the wrapped gateway is not found")
	}
	chats, err := gate.AdmittedChats(t.Context())
	if err != nil || len(chats) != 1 || chats[0].ID != "7" {
		t.Fatalf("chats = %+v, %v", chats, err)
	}
}

func TestAGatewayOpenToAllHasNoChatGate(t *testing.T) {
	if _, ok := ChatGateOf(wrappedDeskGateway{inner: wrappedDeskGateway{}}); ok {
		t.Fatal("a gateway without the port was given one")
	}
}
