package contracts

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// ReplyRule says when an agent answers on a chat platform.
type ReplyRule uint8

// The rules an agent can follow on a chat platform.
const (
	ReplyOnMention ReplyRule = iota
	ReplyInChannels
	ReplyNever
)

// ErrUnknownReplyRule is returned for text, or a value, that names no reply rule.
var ErrUnknownReplyRule = errors.New("unknown reply rule")

// ReplyRules lists every reply rule, in the order of their values.
func ReplyRules() []ReplyRule {
	return []ReplyRule{ReplyOnMention, ReplyInChannels, ReplyNever}
}

// ParseReplyRule reads a rule from its text form: mention, channels or never.
func ParseReplyRule(text string) (ReplyRule, error) {
	for _, rule := range ReplyRules() {
		if rule.String() == text {
			return rule, nil
		}
	}
	return 0, ErrUnknownReplyRule
}

func (r ReplyRule) known() bool { return r <= ReplyNever }

// String writes the text form of the rule, or the raw number of a value that names no rule.
func (r ReplyRule) String() string {
	switch r {
	case ReplyOnMention:
		return "mention"
	case ReplyInChannels:
		return "channels"
	case ReplyNever:
		return "never"
	}
	return strconv.Itoa(int(r))
}

// MarshalText writes the text form of the rule.
func (r ReplyRule) MarshalText() ([]byte, error) {
	if !r.known() {
		return nil, ErrUnknownReplyRule
	}
	return []byte(r.String()), nil
}

// UnmarshalText reads the text form of a rule, as [ParseReplyRule] does.
func (r *ReplyRule) UnmarshalText(text []byte) error {
	parsed, err := ParseReplyRule(string(text))
	if err != nil {
		return err
	}
	*r = parsed
	return nil
}

const redactedBotToken = "[redacted]"

// ErrEmptyBotToken is returned by [NewBotToken] for an empty secret.
var ErrEmptyBotToken = errors.New("empty bot token")

// ErrInvalidBotToken is returned by [NewBotToken] for a secret that holds anything but visible ASCII characters: a space, a line break, a byte order mark, any other Unicode character or invalid UTF-8.
var ErrInvalidBotToken = errors.New("invalid bot token")

// BotToken is the secret a gateway signs in with as one bot.
type BotToken struct {
	secret *string
}

// NewBotToken builds a token.
func NewBotToken(secret string) (BotToken, error) {
	if secret == "" {
		return BotToken{}, ErrEmptyBotToken
	}
	if strings.ContainsFunc(secret, isNotVisibleASCII) {
		return BotToken{}, ErrInvalidBotToken
	}
	return BotToken{secret: &secret}, nil
}

func isNotVisibleASCII(r rune) bool { return r <= ' ' || r > '~' }

// Secret is the token itself, for the connection that sends it.
func (t BotToken) Secret() string {
	if t.secret == nil {
		return ""
	}
	return *t.secret
}

// Valid reports whether the token holds a secret.
func (t BotToken) Valid() bool { return t.secret != nil }

// String renders a placeholder in place of the secret.
func (t BotToken) String() string { return redactedBotToken }

// GoString renders a placeholder in place of the secret for %#v.
func (t BotToken) GoString() string { return redactedBotToken }

// MarshalJSON writes a placeholder in place of the secret, and null for the zero value.
func (t BotToken) MarshalJSON() ([]byte, error) {
	if !t.Valid() {
		return []byte("null"), nil
	}
	return json.Marshal(redactedBotToken)
}

// AgentVoice is how one agent speaks on one gateway. A Paused agent answers no one and its own bot shows as offline, whatever Reply says; Presence and Answers apply only to an agent with its own bot.
type AgentVoice struct {
	Agent    string      `json:"Agent"`
	Token    BotToken    `json:"Token"`
	Reply    ReplyRule   `json:"Reply"`
	Channels []string    `json:"Channels"`
	Paused   bool        `json:"Paused"`
	Answers  BotTriggers `json:"Answers"`
	Presence BotPresence `json:"Presence"`
}

// BotTriggers lists what makes the bot of an agent answer outside the channels where it answers everything.
type BotTriggers struct {
	Mentions bool `json:"Mentions"`
	Replies  bool `json:"Replies"`
	Private  bool `json:"Private"`
}

// EveryBotTrigger is an agent that answers a mention, a reply to one of its messages and a private message.
func EveryBotTrigger() BotTriggers {
	return BotTriggers{Mentions: true, Replies: true, Private: true}
}

// BotPresence is what a bot shows next to its name: Status and Activity are values its [BotDesk] offers, where an empty one keeps the default of the platform, and Text completes the activity.
type BotPresence struct {
	Status   string `json:"Status"`
	Activity string `json:"Activity"`
	Text     string `json:"Text"`
}

// AgentDirectory is the optional capability of the [SessionControl] a gateway receives through [SessionControlReceiver], found by a type assertion.
type AgentDirectory interface {
	AgentVoices(gateway string) []AgentVoice
}
