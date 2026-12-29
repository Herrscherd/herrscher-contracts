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

// MentionKind is the kind of item a [TurnMention] names.
type MentionKind string

// The kinds of item a message can name by its number.
const (
	MentionPullRequest MentionKind = "pull"
	MentionIssue       MentionKind = "issue"
)

// MentionKinds lists every kind of item a mention names.
func MentionKinds() []MentionKind {
	return []MentionKind{MentionPullRequest, MentionIssue}
}

// MentionState is where a mentioned item stands. The host sends [MentionMerged] for a pull request only.
type MentionState string

// The states a mentioned item can be in.
const (
	MentionOpen   MentionState = "open"
	MentionClosed MentionState = "closed"
	MentionMerged MentionState = "merged"
)

// MentionStates lists every state a mentioned item can be in.
func MentionStates() []MentionState {
	return []MentionState{MentionOpen, MentionClosed, MentionMerged}
}

// MentionCheckState is where one check on a mentioned pull request stands.
type MentionCheckState string

// The states a check on a mentioned pull request can be in.
const (
	MentionCheckPending        MentionCheckState = "pending"
	MentionCheckPassed         MentionCheckState = "passed"
	MentionCheckFailed         MentionCheckState = "failed"
	MentionCheckActionRequired MentionCheckState = "action_required"
)

// MentionCheckStates lists every state a check on a mentioned pull request can be in.
func MentionCheckStates() []MentionCheckState {
	return []MentionCheckState{MentionCheckPending, MentionCheckPassed, MentionCheckFailed, MentionCheckActionRequired}
}

// TurnCheck is one check on the head commit of a mentioned pull request.
type TurnCheck struct {
	Name  string            `json:"name"`
	State MentionCheckState `json:"state"`
}

// TurnMention is what the forge says of a pull request or an issue the message names by its number. Title, Body and the names of the Checks are text a third party wrote, so the host renders them as untrusted. The host leaves out a mention it could not read.
type TurnMention struct {
	Repo   string       `json:"repo"`
	Number int          `json:"number"`
	Kind   MentionKind  `json:"kind"`
	State  MentionState `json:"state"`
	Title  string       `json:"title"`
	Body   string       `json:"body,omitempty"`
	Checks []TurnCheck  `json:"checks,omitempty"`
}

// TurnContext is what is known about the conversation an inbound message belongs to. The gateway fills it, except Mentions, which the host alone reads from the forge. The host renders it into the context of the turn; the message itself stays in [gateway.Inbound.Text].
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
