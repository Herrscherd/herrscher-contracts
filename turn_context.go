package contracts

// Room kinds a [TurnPlace] can name.
const (
	RoomChannel = "channel"
	RoomThread  = "thread"
	RoomDirect  = "direct"
)

// TurnPlace names where an inbound message was said.
type TurnPlace struct {
	Platform     string `json:"platform,omitempty"`
	PlatformKind string `json:"platform_kind,omitempty"`
	Server       string `json:"server,omitempty"`
	Room         string `json:"room,omitempty"`
	RoomKind     string `json:"room_kind,omitempty"`
}

// TurnSpeaker is the person whose message a turn answers.
type TurnSpeaker struct {
	Name string `json:"name,omitempty"`
	ID   string `json:"id,omitempty"`
}

// TurnMessage is one message of a conversation, as the gateway read it.
type TurnMessage struct {
	Author string `json:"author"`
	Text   string `json:"text"`
}

// Kinds of item a [TurnMention] can name.
const (
	MentionPullRequest = "pull"
	MentionIssue       = "issue"
)

// TurnCheck is one check on the head commit of a mentioned pull request, with its state as [ChecksState.String] writes it.
type TurnCheck struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// TurnMention is what the forge says of a pull request or an issue the message names by its number. The host leaves out a mention it could not read.
type TurnMention struct {
	Repo   string      `json:"repo"`
	Number int         `json:"number"`
	Kind   string      `json:"kind"`
	State  string      `json:"state"`
	Title  string      `json:"title"`
	Body   string      `json:"body,omitempty"`
	Checks []TurnCheck `json:"checks,omitempty"`
}

// TurnContext is what a gateway knows about the conversation an inbound message belongs to. The host renders it into the context of the turn; the message itself stays in [Inbound.Text].
type TurnContext struct {
	Place        TurnPlace     `json:"place"`
	Speaker      TurnSpeaker   `json:"speaker"`
	Shared       bool          `json:"shared,omitempty"`
	Opening      bool          `json:"opening,omitempty"`
	Capabilities []string      `json:"capabilities,omitempty"`
	Recent       []TurnMessage `json:"recent,omitempty"`
	Quoted       *TurnMessage  `json:"quoted,omitempty"`
	Mentions     []TurnMention `json:"mentions,omitempty"`
	Playbook     string        `json:"playbook,omitempty"`
}

func turnContextWireFields() []string {
	return []string{"place", "speaker", "shared", "opening", "capabilities", "recent", "quoted", "mentions", "playbook"}
}
