package gateway

import (
	"context"
	"fmt"
	"strings"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/i18n"
)

// Degrade wraps a Gateway and falls back to a simpler action for each action the plugin does not announce.
func Degrade(gateway Gateway) Gateway {
	wrapped := degrading{g: gateway, renderer: contracts.NewRenderer()}
	if isEventSink(gateway) {
		return degradingSink{wrapped}
	}
	return wrapped
}

func isEventSink(gateway Gateway) bool {
	if _, ok := gateway.(contracts.RoutedEventSink); ok {
		return true
	}
	_, ok := gateway.(contracts.EventSink)
	return ok
}

type degrading struct {
	g        Gateway
	renderer *contracts.Renderer
}

func (d degrading) Manifest() contracts.Manifest { return d.g.Manifest() }

func (d degrading) Unwrap() Gateway { return d.g }

func (d degrading) PostNoticeForOperator(ctx context.Context, conv contracts.Conversation, lang i18n.Language, notice contracts.Notice) (contracts.MessageID, error) {
	poster, ok := d.g.(OperatorPoster)
	if !ok {
		return "", ErrNoOperatorPost
	}
	return poster.PostNoticeForOperator(ctx, conv, lang, notice)
}

func (d degrading) WithdrawForOperator(ctx context.Context, conv contracts.Conversation, msg contracts.MessageID) error {
	poster, ok := d.g.(OperatorPoster)
	if !ok {
		return ErrNoOperatorPost
	}
	return poster.WithdrawForOperator(ctx, conv, msg)
}

func (d degrading) Post(ctx context.Context, conv contracts.Conversation, text string) (contracts.MessageID, error) {
	return d.g.Post(ctx, conv, text)
}

func (d degrading) Reply(ctx context.Context, conv contracts.Conversation, replyTo contracts.MessageID, text string) (contracts.MessageID, error) {
	if !d.g.Manifest().Capabilities.Replies {
		return d.g.Post(ctx, conv, text)
	}
	return d.g.Reply(ctx, conv, replyTo, text)
}

func (d degrading) React(ctx context.Context, conv contracts.Conversation, msg contracts.MessageID, emoji string) error {
	if !d.g.Manifest().Capabilities.Reactions {
		return nil
	}
	return d.g.React(ctx, conv, msg, emoji)
}

func (d degrading) Menu(ctx context.Context, conv contracts.Conversation, replyTo contracts.MessageID, prompt string, opts []contracts.Choice) error {
	if !d.g.Manifest().Capabilities.SelectMenus {
		var body strings.Builder
		_, _ = body.WriteString(prompt)
		for i, o := range opts {
			fmt.Fprintf(&body, "\n%d. %s", i+1, o.Label)
		}
		_, err := d.g.Post(ctx, conv, body.String())
		return err
	}
	return d.g.Menu(ctx, conv, replyTo, prompt, opts)
}

func (d degrading) Notify(ctx context.Context, conv contracts.Conversation, lang i18n.Language, notice contracts.Notice) (contracts.MessageID, error) {
	if s, ok := d.g.(NoticeSink); ok {
		return s.Notify(ctx, conv, lang, notice)
	}
	text, err := d.renderer.Render(lang, notice)
	if err != nil {
		return "", err
	}
	return d.g.Post(ctx, conv, text)
}

func (d degrading) SendFiles(ctx context.Context, conv contracts.Conversation, replyTo contracts.MessageID, text string, files []contracts.OutboundFile) (contracts.MessageID, error) {
	if s, ok := d.g.(FileSender); ok {
		return s.SendFiles(ctx, conv, replyTo, text, files)
	}
	return d.Reply(ctx, conv, replyTo, filesAsText(text, files))
}

func filesAsText(text string, files []contracts.OutboundFile) string {
	lines := make([]string, 0, len(files)+1)
	if text != "" {
		lines = append(lines, text)
	}
	for _, file := range files {
		lines = append(lines, file.Name+": "+file.Path)
	}
	return strings.Join(lines, "\n")
}

func (d degrading) BindSessionControl(control SessionControl) {
	if r, ok := d.g.(SessionControlReceiver); ok {
		r.BindSessionControl(control)
	}
}

type degradingSink struct{ degrading }

func (d degradingSink) Emit(event contracts.Event) {
	if s, ok := d.g.(contracts.EventSink); ok {
		s.Emit(event)
	}
}

func (d degradingSink) EmitTo(conv contracts.Conversation, event contracts.Event) {
	if s, ok := d.g.(contracts.RoutedEventSink); ok {
		s.EmitTo(conv, event)
		return
	}
	if s, ok := d.g.(contracts.EventSink); ok {
		s.Emit(event)
	}
}
