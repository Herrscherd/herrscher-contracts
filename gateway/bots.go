package gateway

import (
	"context"
	"errors"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/i18n"
)

// BotDesk is the optional port of a gateway that signs agents in as bots of their own; every text it returns is written in the language it is given, and an agent without a bot of its own is refused with [ErrNoOwnBot].
type BotDesk interface {
	BotRenamer

	// BotStanding reads what the platform can tell, and marks the standing Partial when a part of it could not be read.
	BotStanding(ctx context.Context, agent string, lang i18n.Language) (BotStanding, error)
	// WriteBotProfile checks the whole change before it writes any of it, then writes its fields one by one: a caller reads the profile again after an error.
	WriteBotProfile(ctx context.Context, agent string, change BotProfileChange) error
	// RefreshBot applies at once what [AgentDirectory] now says of the agent: its presence, whether it is paused, and where it answers.
	RefreshBot(ctx context.Context, agent string) error
	// FindBotPlace returns the identifier of the one conversation that text names, by its name or its identifier, among those the bot reads and writes in; it refuses with [ErrUnknownBotPlace] or [ErrAmbiguousBotPlace].
	FindBotPlace(ctx context.Context, agent, text string) (string, error)
}

// BotRenamer is the optional port of a gateway that signs agents in as bots of their own and can rename one while it stays connected. A gateway may have it without the rest of [BotDesk].
type BotRenamer interface {
	// RenameBot moves the live bot of agent to newName without cutting its connection, and answers [ErrNoOwnBot] when agent has none. The host calls it once [AgentDirectory] lists newName.
	RenameBot(ctx context.Context, agent, newName string) error
}

// ErrNoOwnBot reports an agent that speaks through the gateway's own bot, or not at all.
var ErrNoOwnBot = errors.New("this agent has no bot of its own on this gateway")

// ErrUnknownBotPlace reports a conversation that does not exist, that the bot cannot see, or where it cannot write.
var ErrUnknownBotPlace = errors.New("this bot reaches no such conversation")

// ErrAmbiguousBotPlace reports a name that several conversations share, so only an identifier tells them apart.
var ErrAmbiguousBotPlace = errors.New("several conversations have this name")

// ErrBotProfileRefused reports a profile that does not fit the platform, such as a picture in a format it does not know, whether the gateway or the platform itself refused it.
var ErrBotProfileRefused = errors.New("this bot profile does not fit the platform")

// ErrStaySilent is returned by [SessionControl] for a message the agent must leave unanswered, such as one past its limits: the gateway posts nothing, not even a refusal.
var ErrStaySilent = errors.New("the agent leaves this message unanswered")

// BotDeskOf returns the bot port of gateway, looking through any wrapper that names the gateway it wraps with an Unwrap method, as [Degrade] does.
func BotDeskOf(gateway Gateway) (BotDesk, bool) {
	desk, ok := innermostGateway(gateway).(BotDesk)
	return desk, ok
}

// BotRenamerOf returns the renaming port of gateway, looking through any wrapper as [BotDeskOf] does.
func BotRenamerOf(gateway Gateway) (BotRenamer, bool) {
	renamer, ok := innermostGateway(gateway).(BotRenamer)
	return renamer, ok
}

// BotStanding is how the bot of one agent stands on its platform, read when it is asked: ConnectedAt is zero while the bot is signed out, Latency is zero when it was not measured, and Limits holds what the platform accepts. Partial is true when a part could not be read, and that part is then empty without meaning there is nothing.
type BotStanding struct {
	Partial     bool
	Handle      string
	Server      string
	ConnectedAt time.Time
	Latency     time.Duration
	Profile     BotProfile
	Statuses    []BotStatus
	Activities  []BotOption
	Application BotApplication
	Places      []BotPlace
	Commands    BotCommands
	Limits      BotLimits
	Permissions []BotPermission
	Groups      []BotGroup
	Events      []BotEvent
}

// BotProfile is the public face of a bot as the platform shows it.
type BotProfile struct {
	About    string
	Nickname string
	Banner   Picture
}

// Picture is an image with its format, such as png, and its size in pixels; it has no Data when there is no image.
type Picture struct {
	Data   []byte
	Format string
	Width  int
	Height int
}

// BotProfileChange lists what to write in the public face of a bot: a nil field is left as it is, and an empty text or picture clears it.
type BotProfileChange struct {
	About    *string
	Nickname *string
	Image    *Picture
	Banner   *Picture
}

// BotOption is one value a bot setting accepts, with the label a person reads.
type BotOption struct {
	Value string
	Label string
}

// BotStatus is one presence a bot can show.
type BotStatus struct {
	BotOption

	Tone contracts.Tone
}

// BotApplication is the platform application a bot belongs to; InviteURL adds the bot to a server.
type BotApplication struct {
	ID        string
	InviteURL string
	Intents   []BotIntent
}

// BotIntent is one kind of event a bot asks its platform for.
type BotIntent struct {
	Name    string
	Granted bool
}

// BotPlace is one place where people can reach a bot: Trigger says what makes it answer, Who names the people the gateway itself lets through and is empty when it lets everyone through, Reply says where the answer goes, and Answers is false where it stays silent.
type BotPlace struct {
	Name    string
	Trigger string
	Who     string
	Reply   string
	Answers bool
}

// BotCommands lists the commands of a bot, and whether the platform registered them.
type BotCommands struct {
	Registered bool
	Items      []BotCommand
}

// BotCommand is one command a person can run through a bot.
type BotCommand struct {
	Name        string
	Description []BotText
}

// BotLimits holds the longest texts a platform accepts, in characters, where zero is unknown.
type BotLimits struct {
	Message  int
	About    int
	Nickname int
}

// BotPermission is one thing a bot may be allowed to do on its server; Consequence says what stops working without it.
type BotPermission struct {
	Name        string
	Granted     bool
	Consequence string
}

// BotGroup is one group of people on the server of a bot: ID is the group a message carries, as [contracts.WithPrincipalGroups] takes it, and Name is what a person reads.
type BotGroup struct {
	ID   string
	Name string
}

// BotEvent is one thing that happened to the connection of a bot.
type BotEvent struct {
	At   time.Time
	Text []BotText
}

// BotText is a run of text with one emphasis.
type BotText struct {
	Text string
	Kind BotTextKind
}

// BotTextKind is the emphasis of a [BotText].
type BotTextKind uint8

// The emphases a [BotText] can carry.
const (
	BotTextPlain BotTextKind = iota
	BotTextStrong
	BotTextCode
)

// String writes the text form of the emphasis: plain, strong or code, and plain for a value that names none.
func (k BotTextKind) String() string {
	switch k {
	case BotTextStrong:
		return "strong"
	case BotTextCode:
		return "code"
	case BotTextPlain:
	}
	return "plain"
}
