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

// TurnContext is what a gateway knows about the conversation an inbound message belongs to. The host renders it into the context of the turn; the message itself stays in [Inbound.Text].
type TurnContext struct {
	Place        TurnPlace     `json:"place"`
	Speaker      TurnSpeaker   `json:"speaker"`
	Shared       bool          `json:"shared,omitempty"`
	Opening      bool          `json:"opening,omitempty"`
	Capabilities []string      `json:"capabilities,omitempty"`
	Recent       []TurnMessage `json:"recent,omitempty"`
	Quoted       *TurnMessage  `json:"quoted,omitempty"`
	Playbook     string        `json:"playbook,omitempty"`
}

func turnContextWireFields() []string {
	return []string{"place", "speaker", "shared", "opening", "capabilities", "recent", "quoted", "playbook"}
}
