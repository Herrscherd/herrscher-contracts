package contracts

import (
	"encoding/json"
)

// CompactionDone is the JSON carried in the value of a compaction_done event: the trigger, and the notice of a success the gateway renders itself, when there is one.
type CompactionDone struct {
	Trigger CompactTrigger `json:"trigger"`
	Notice  *Notice        `json:"notice,omitempty"`
}

// CompactionFailure is the JSON carried in the value of a compaction_failed event: the trigger, then either a notice or a reason.
type CompactionFailure struct {
	Trigger CompactTrigger `json:"trigger"`
	Notice  *Notice        `json:"notice,omitempty"`
	Reason  CompactReason  `json:"reason,omitempty"`
}

// UnmarshalJSON reads the failure, mapping a reason this version does not define to [CompactReasonUnknown].
func (f *CompactionFailure) UnmarshalJSON(data []byte) error {
	type wire CompactionFailure
	var decoded struct {
		wire

		Reason *string `json:"reason,omitempty"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*f = CompactionFailure(decoded.wire)
	if decoded.Reason != nil {
		f.Reason = ParseCompactReason(*decoded.Reason)
	}
	return nil
}

// EventOutboundFile names one file a turn produced for a gateway to send.
type EventOutboundFile struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type,omitempty"`
}

// OutboundFrame is the JSON carried in the value of an outbound_files event: the files a turn produced, and the names of the files the daemon refused.
type OutboundFrame struct {
	Files   []EventOutboundFile `json:"files,omitempty"`
	Refused []string            `json:"refused,omitempty"`
}

type turnFilesValue struct {
	Dir     string         `json:"dir"`
	Files   []OutboundFile `json:"files,omitempty"`
	Refused []string       `json:"refused,omitempty"`
}

type compactResultStats struct {
	Stats *CompactStats `json:"stats,omitempty"`
}

// MenuOption is one choice of a menu.
type MenuOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// MenuPayload is the JSON carried in the value of a menu event: the prompt, and the choices the TUI draws.
type MenuPayload struct {
	Prompt  string       `json:"prompt"`
	Options []MenuOption `json:"options"`
}

// MarshalJSON writes the payload with its options as an array, empty when nil, so the wire never carries null where the schema names an array.
func (p MenuPayload) MarshalJSON() ([]byte, error) {
	type wire MenuPayload
	out := wire(p)
	if out.Options == nil {
		out.Options = []MenuOption{}
	}
	return json.Marshal(out)
}
