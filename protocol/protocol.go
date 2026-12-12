// Package protocol holds the wire messages between the herrscher daemon and its clients over the unix sockets of the daemon.
package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Version is the version of the protocol.
const Version = 2

// CommandRequest is the one line a client writes on the command socket: the argv of the verb, the caller token when there is one, and the language of the caller.
type CommandRequest struct {
	Argv  []string `json:"argv"`
	Token string   `json:"token,omitempty"`
	Lang  string   `json:"lang,omitempty"`
}

// CommandResponse is the one line the daemon writes back on the command socket.
type CommandResponse struct {
	Protocol int              `json:"protocol"`
	Ok       *string          `json:"ok,omitempty"`
	Err      *string          `json:"err,omitempty"`
	Code     CommandErrorCode `json:"code,omitempty"`
	Notice   string           `json:"notice,omitempty"`
	Output   string           `json:"output,omitempty"`
}

// ErrInvalidErrorCode is returned for text that names no error code of the socket it is read from.
var ErrInvalidErrorCode = errors.New("unknown error code")

// CommandErrorCode is the stable name of a failure on the command socket.
type CommandErrorCode string

// The codes the daemon writes on the command socket, and ErrorUnknown, the code a reader gives to any other text it receives.
const (
	ErrorMalformedRequest CommandErrorCode = "malformed_request"
	ErrorCommandFailed    CommandErrorCode = "command_failed"
	ErrorUnknown          CommandErrorCode = "unknown"
)

// CommandErrorCodes lists every code of the command socket this version defines, in declaration order.
func CommandErrorCodes() []CommandErrorCode {
	return []CommandErrorCode{ErrorMalformedRequest, ErrorCommandFailed, ErrorUnknown}
}

// ParseCommandErrorCode reads a code of the command socket from its text form.
func ParseCommandErrorCode(text string) (CommandErrorCode, error) {
	return parseSocketCode(text, "command", CommandErrorCodes())
}

// MarshalText writes the code.
func (c CommandErrorCode) MarshalText() ([]byte, error) {
	return marshalSocketCode(c, ParseCommandErrorCode)
}

// UnmarshalText reads the code.
func (c *CommandErrorCode) UnmarshalText(text []byte) error {
	code, err := ParseCommandErrorCode(string(text))
	if err != nil {
		code = ErrorUnknown
	}
	*c = code
	return nil
}

func parseSocketCode[T ~string](text, socket string, codes []T) (T, error) {
	code := T(text)
	if slices.Contains(codes, code) {
		return code, nil
	}
	return "", fmt.Errorf("%w: %s socket", ErrInvalidErrorCode, socket)
}

func marshalSocketCode[T ~string](code T, parse func(string) (T, error)) ([]byte, error) {
	if _, err := parse(string(code)); err != nil {
		return nil, err
	}
	return []byte(code), nil
}

// EventCursor is the first line a client may write on the events socket: the session to catch up on and the last seq it saw, or no seq for the turn in progress.
type EventCursor struct {
	Session string  `json:"session"`
	Since   *uint64 `json:"since,omitempty"`
}

// EventFrame is one line the daemon writes on the events socket: an event of a session, stamped with the protocol version, that session and a seq that grows across the daemon.
type EventFrame struct {
	contracts.Event

	Protocol int    `json:"protocol"`
	Session  string `json:"session"`
	Seq      uint64 `json:"seq,omitempty"`
}

// UIContributions is what the plugins of the daemon add to a client's interface, one bundle per plugin that has a ui folder, the ok field of a command given ui contributions --json.
type UIContributions []contracts.UIBundle

// UICatalog is the JSON a command answers with its ok field for ui catalog --json: one bundle per plugin that ui contributions serves, with its messages in the language the caller asked for.
type UICatalog []UICatalogBundle

// UICatalogBundle is the catalog of one plugin in one language, keyed by message ID.
type UICatalogBundle struct {
	Kind     string               `json:"kind"`
	Language string               `json:"language"`
	Messages map[string]UIMessage `json:"messages"`
}

// UIMessage is one message of a plugin's catalog: the text of each CLDR plural form it defines, with its go-i18n placeholders such as {{.Name}} left for the client to fill, and Other, the form every message has.
type UIMessage struct {
	Zero  string `json:"zero,omitempty"`
	One   string `json:"one,omitempty"`
	Two   string `json:"two,omitempty"`
	Few   string `json:"few,omitempty"`
	Many  string `json:"many,omitempty"`
	Other string `json:"other" jsonschema:"minLength=1"`
}

// MarshalJSON writes the messages as an object, empty when nil, so the wire never carries null where the schema names an object.
func (b UICatalogBundle) MarshalJSON() ([]byte, error) {
	type wire UICatalogBundle
	bundle := wire(b)
	if bundle.Messages == nil {
		bundle.Messages = make(map[string]UIMessage)
	}
	return json.Marshal(bundle)
}

// MarshalJSON writes the catalog as an array, empty when nil, so the wire never carries null where the schema names an array.
func (c UICatalog) MarshalJSON() ([]byte, error) {
	if c == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]UICatalogBundle(c))
}

// SessionList is the JSON a command answers with its ok field for session list --json: every session the daemon knows.
type SessionList []contracts.SessionInfo

// MarshalJSON writes the list as an array, empty when nil, so the wire never carries null where the schema names an array.
func (l SessionList) MarshalJSON() ([]byte, error) {
	if l == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]contracts.SessionInfo(l))
}
