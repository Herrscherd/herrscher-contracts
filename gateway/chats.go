package gateway

import (
	"context"
	"errors"
)

// ChatGate is the optional port of a gateway that only listens to the chats it was told to admit.
type ChatGate interface {
	// AdmittedChats lists every chat the gateway listens to, in a stable order; a chat the platform could not describe keeps an empty Title.
	AdmittedChats(ctx context.Context) ([]AdmittedChat, error)
	// AdmitChat checks the chat, has keep store the settings that admit it, then listens to it at once; it admits nothing when keep fails, and a chat already admitted succeeds without calling keep.
	AdmitChat(ctx context.Context, chat string, keep KeepSetting) error
}

// KeepSetting stores the whole new value of one of the gateway's own settings, named by the key it declares in its manifest.
type KeepSetting func(key, value string) error

// ErrChatRefused reports a chat the gateway cannot admit, such as an identifier its platform would never give.
var ErrChatRefused = errors.New("this gateway cannot listen to this chat")

// AdmittedChat is one chat a gateway listens to, with the title a person reads, without any decoration, and whether several people can write in it.
type AdmittedChat struct {
	ID     string
	Title  string
	Shared bool
}

// ChatGateOf returns the chat port of gateway, looking through any wrapper that names the gateway it wraps with an Unwrap method, as [Degrade] does.
func ChatGateOf(gateway Gateway) (ChatGate, bool) {
	gate, ok := innermostGateway(gateway).(ChatGate)
	return gate, ok
}
