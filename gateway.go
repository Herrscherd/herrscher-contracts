package contracts

import (
	"context"
	"errors"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

// Gateway is the port a chat-platform plugin implements.
type Gateway interface {
	Manifest() Manifest
	Post(ctx context.Context, conv Conversation, text string) (MessageID, error)
	Reply(ctx context.Context, conv Conversation, replyTo MessageID, text string) (MessageID, error)
	React(ctx context.Context, conv Conversation, msg MessageID, emoji string) error
	Menu(ctx context.Context, conv Conversation, replyTo MessageID, prompt string, opts []Choice) error
}

// GatewayCloser is the optional shutdown port of a gateway.
type GatewayCloser interface {
	Close(ctx context.Context) error
}

// NoticeSink is the optional port of a gateway that renders a Notice itself, in the language it is given, with its own markup and emojis.
type NoticeSink interface {
	Notify(ctx context.Context, conv Conversation, lang i18n.Language, notice Notice) (MessageID, error)
}

// OperatorPoster is the optional port of a gateway that posts a notice meant for the operator alone, such as the link of a sign in a session asked for; the gateway renders it in lang, and a MessageID returned with an error is not a successful post, but the host can still withdraw it.
type OperatorPoster interface {
	PostNoticeForOperator(ctx context.Context, conv Conversation, lang i18n.Language, notice Notice) (MessageID, error)
	WithdrawForOperator(ctx context.Context, conv Conversation, msg MessageID) error
}

// ErrNoOperatorPost reports a post for the operator asked of a gateway that cannot keep it out of a session.
var ErrNoOperatorPost = errors.New("this gateway cannot post a message that no session reads")

// ErrMessageAbsent is returned by the gateway when WithdrawForOperator finds the message already gone; the caller treats it as a successful withdrawal.
var ErrMessageAbsent = errors.New("the message to withdraw is already absent")

// OperatorPosterOf returns the operator port of gateway, looking through any wrapper that names the gateway it wraps with an Unwrap method, as [Degrade] does.
func OperatorPosterOf(gateway Gateway) (OperatorPoster, bool) {
	poster, ok := innermostGateway(gateway).(OperatorPoster)
	return poster, ok
}

func innermostGateway(gateway Gateway) Gateway {
	for {
		wrapper, wraps := gateway.(interface{ Unwrap() Gateway })
		if !wraps {
			return gateway
		}
		gateway = wrapper.Unwrap()
	}
}

// ErrNoticeFallbackPosted reports that a NoticeSink could not render a notice and posted a plain-text fallback instead.
var ErrNoticeFallbackPosted = errors.New("notice posted as a fallback text")

// FileSender is the optional port of a gateway that posts files: SendFiles posts text in reply to replyTo, with files attached.
type FileSender interface {
	SendFiles(ctx context.Context, conv Conversation, replyTo MessageID, text string, files []OutboundFile) (MessageID, error)
}

// Inbound is a message arriving from a gateway into the manager.
type Inbound struct {
	Conversation Conversation
	Author       string
	AuthorID     string
	Text         string
	Attachments  []Attachment
	MessageID    MessageID
	Context      *TurnContext
}
