// Package protocol holds the wire messages between the herrscher daemon and its clients over the unix sockets of the daemon. Its types are the forms the daemon writes and reads; schema/protocol.schema.json is generated from them.
package protocol

import (
	contracts "github.com/Herrscherd/herrscher-contracts"
)

// Version is the version of the protocol. The daemon writes it in every command response and every event frame, and a client refuses a daemon whose version it does not speak.
const Version = 1

// CommandRequest is the one line a client writes on the command socket: the argv of the verb, the caller token when there is one, and the language of the caller.
type CommandRequest struct {
	Argv  []string `json:"argv"`
	Token string   `json:"token,omitempty"`
	Lang  string   `json:"lang,omitempty"`
}

// CommandResponse is the one line the daemon writes back on the command socket. Exactly one of Ok and Err is set. Code is set with Err and names the failure for a program; Err stays the text for a person.
type CommandResponse struct {
	Protocol int       `json:"protocol"`
	Ok       *string   `json:"ok,omitempty"`
	Err      *string   `json:"err,omitempty"`
	Code     ErrorCode `json:"code,omitempty"`
	Notice   string    `json:"notice,omitempty"`
	Output   string    `json:"output,omitempty"`
}

// ErrorCode is the stable name of a failure on a socket. The set grows only by addition.
type ErrorCode string

// The codes a daemon writes on the sockets.
const (
	ErrorMalformedRequest ErrorCode = "malformed_request"
	ErrorCommandFailed    ErrorCode = "command_failed"
	ErrorMalformedCursor  ErrorCode = "malformed_cursor"
)

// ErrorCodes lists every code this version defines, in declaration order.
func ErrorCodes() []ErrorCode {
	return []ErrorCode{ErrorMalformedRequest, ErrorCommandFailed, ErrorMalformedCursor}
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
