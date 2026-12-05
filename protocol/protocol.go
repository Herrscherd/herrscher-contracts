// Package protocol holds the wire messages between the herrscher daemon and its clients over the unix sockets of the daemon. Its types are the forms the daemon writes and reads; schema/protocol.schema.json is generated from them.
package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Version is the version of the protocol. The daemon writes it in every command response and every event frame, and a client refuses a daemon whose version it does not speak.
const Version = 2

// CommandRequest is the one line a client writes on the command socket: the argv of the verb, the caller token when there is one, and the language of the caller.
type CommandRequest struct {
	Argv  []string `json:"argv"`
	Token string   `json:"token,omitempty"`
	Lang  string   `json:"lang,omitempty"`
}

// CommandResponse is the one line the daemon writes back on the command socket. Exactly one of Ok and Err is set. Code is set with Err and names the failure for a program; Err stays the text for a person.
type CommandResponse struct {
	Protocol int              `json:"protocol"`
	Ok       *string          `json:"ok,omitempty"`
	Err      *string          `json:"err,omitempty"`
	Code     CommandErrorCode `json:"code,omitempty"`
	Notice   string           `json:"notice,omitempty"`
	Output   string           `json:"output,omitempty"`
}

// ErrInvalidErrorCode is returned for text that names no error code of the socket it is read from. Match it with errors.Is.
var ErrInvalidErrorCode = errors.New("unknown error code")

// CommandErrorCode is the stable name of a failure on the command socket. The set grows only by addition, and reading a code refuses any other text.
type CommandErrorCode string

// The codes the daemon writes on the command socket, and ErrorUnknown, the code a
// reader gives to any other text it receives.
const (
	ErrorMalformedRequest CommandErrorCode = "malformed_request"
	ErrorCommandFailed    CommandErrorCode = "command_failed"
	ErrorUnknown          CommandErrorCode = "unknown"
)

// CommandErrorCodes lists every code of the command socket this version defines, in declaration order.
func CommandErrorCodes() []CommandErrorCode {
	return []CommandErrorCode{ErrorMalformedRequest, ErrorCommandFailed, ErrorUnknown}
}

// ParseCommandErrorCode reads a code of the command socket from its text form. Any other text, the empty string included, returns an error matching [ErrInvalidErrorCode].
func ParseCommandErrorCode(text string) (CommandErrorCode, error) {
	return parseSocketCode(text, "command", CommandErrorCodes())
}

// MarshalText writes the code. A value that names no code of the command socket returns an error matching [ErrInvalidErrorCode].
func (c CommandErrorCode) MarshalText() ([]byte, error) {
	return marshalSocketCode(c, ParseCommandErrorCode)
}

// UnmarshalText reads the code. Text that names no code of the command socket, the
// empty text included, is read as [ErrorUnknown], so a response from a newer daemon
// keeps its error text, and it never echoes the text received.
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

// SessionList is the JSON a command answers with its ok field for session list --json: every session the daemon knows.
type SessionList []contracts.SessionInfo

// MarshalJSON writes the list as an array, empty when nil, so the wire never carries null where the schema names an array.
func (l SessionList) MarshalJSON() ([]byte, error) {
	if l == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]contracts.SessionInfo(l))
}
