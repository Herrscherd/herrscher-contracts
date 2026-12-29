package gateway

import (
	contracts "github.com/Herrscherd/herrscher-contracts"
)

// EventSink is an optional gateway capability: a gateway that renders the live turn event stream itself (the terminal TUI does) implements it.
type EventSink interface {
	Emit(contracts.Event)
}

// RoutedEventSink is an optional gateway capability for a gateway that renders more than one conversation's live stream itself (the multi-session terminal TUI).
type RoutedEventSink interface {
	EmitTo(conv contracts.Conversation, e contracts.Event)
}
