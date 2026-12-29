package gateway

import (
	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Message is an inbound chat message a gateway surfaces to the bridge.
type Message struct {
	ID          string
	ChannelID   string
	Content     string
	AuthorID    string
	AuthorName  string
	AuthorBot   bool
	Attachments []contracts.Attachment
}
