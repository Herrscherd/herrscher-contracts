package backend

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// WorkspacePreparer is implemented by a backend: it writes the files its CLI reads from an agent's working directory, from the generic inputs the host hands it.
type WorkspacePreparer interface {
	PrepareWorkspace(ctx context.Context, workspace Workspace) error
}

// Workspace is what the host gives a backend to prepare one session's working directory: the directory, already confined by the host, the MCP servers the session may use, the hooks the CLI runs at its events, the instructions the agent is given and the settings model the host provides. Agent names the agent the session runs, empty for a session without one. RequireServers makes the backend refuse a server its CLI cannot reach with an UnsupportedServerError, where it otherwise leaves the server out.
type Workspace struct {
	Dir            string
	Agent          string
	Servers        []MCPServer
	RequireServers bool
	Hooks          []Hook
	Instructions   Instructions
	Settings       []byte
}

// ErrUnsupportedServer is wrapped by an UnsupportedServerError.
var ErrUnsupportedServer = errors.New("unsupported MCP server")

// UnsupportedServerError reports an MCP server whose transport the CLI of a backend cannot reach. Backend is the name the operator knows the CLI by.
type UnsupportedServerError struct {
	Backend   string
	Server    string
	Transport string
}

func (e *UnsupportedServerError) Error() string {
	return fmt.Sprintf("%s does not support the transport %q of MCP server %q", e.Backend, e.Transport, e.Server)
}

func (e *UnsupportedServerError) Unwrap() error {
	return ErrUnsupportedServer
}

// Instructions is the agent's instructions as the host renders them: Persona is its persona text, and User is the user's notes, nil when the profile has none.
type Instructions struct {
	Persona string
	User    *string
}

// Hook is a command the CLI runs when one of its events fires, such as a tool call awaiting approval; FailClosed makes a failing command deny the call instead of letting it run. Timeout is how long the CLI lets the command run, zero leaving the CLI's own default.
type Hook struct {
	Event      string
	Command    []string
	FailClosed bool
	Timeout    time.Duration
}

// MCPServer is one MCP server a session may use, reached by a command or by a URL. ToolTimeout is how long the CLI may wait for one call to a tool of the server, zero leaving the CLI's own default. AlwaysLoad asks for the tools of the server in the context from the start, false leaving the CLI's own default.
type MCPServer struct {
	Name        string
	URL         string
	Command     string
	Args        []string
	Env         map[string]string
	EnvForward  []string
	Headers     map[string]string
	Disabled    bool
	OAuth       bool
	ToolTimeout time.Duration
	AlwaysLoad  bool
}

// TokenEvent is one usage record read from a transcript: the tokens one model call consumed, and the session and model it belongs to. CacheWriteLong counts the tokens written to a prompt cache kept for the longest retention the format declares. DedupeKey names the model call, opaque to the host: when it is not empty, the host counts the first event with that key across all transcripts of a scan and skips the others.
type TokenEvent struct {
	At             time.Time
	Session        string
	Model          string
	Fast           bool
	In             int64
	Out            int64
	CacheRead      int64
	CacheCreate    int64
	CacheWriteLong int64
	DedupeKey      string
}

// TranscriptFormat is implemented by a backend: where its CLI writes transcripts under a profile directory, and a reader for each transcript file. Dir returns that directory and true, or an empty path and false when the format does not apply to the profile, in which case the host reads no transcripts for it.
type TranscriptFormat interface {
	Dir(profileDir string) (string, bool)
	NewReader(file string) TranscriptReader
}

// TranscriptReader decodes the lines of one transcript file, in order, and emits the token events they carry. The host reuses line once Line returns, so a reader copies any part of the line it keeps.
type TranscriptReader interface {
	Line(line []byte, emit func(TokenEvent))
}

// StatefulTranscriptReader is a TranscriptReader whose state must outlive the scan that read it, such as the parent of a fork or the totals a line is compared with. State returns that state after the lines read so far, and the host stores it with the file; Restore gives it back to a reader of the same file before the next lines are read. A Restore that cannot use the bytes returns an error wrapping ErrTranscriptState.
type StatefulTranscriptReader interface {
	TranscriptReader
	State() ([]byte, error)
	Restore(state []byte) error
}

// ErrTranscriptState is wrapped by a Restore that cannot use the state it is given.
var ErrTranscriptState = errors.New("transcript reader state is invalid")

// ConversationFormat is implemented by a backend whose CLI keeps each conversation in one file of lines, so the host can move it to another machine or fork it at an earlier message. File returns the path of the file of the conversation token started in dir, relative to the directory its TranscriptFormat gives. MessageID returns the id of the message on a line, empty when the line carries none. Rename returns the line with token as the id of its conversation.
type ConversationFormat interface {
	File(dir, token string) string
	MessageID(line []byte) string
	Rename(line []byte, token string) ([]byte, error)
}

// MCPConfigFormat is implemented by a backend whose CLI keeps its MCP servers in a file that is not JSON. Extension is the extension of that file, with its dot, and Decode turns its content into the JSON document {"mcpServers": {name: {"command", "args", "url", "env"}}}.
type MCPConfigFormat interface {
	Extension() string
	Decode(content []byte) ([]byte, error)
}

// ShellSettings is implemented by a backend whose CLI reads settings files that run hooks on shell commands or put rules on them. Files lists the files that govern a project directory and a user's home, leaving out those of an empty one. Hooks lists the commands one file runs before a shell command. Governs reports whether a rule of the file may hold the command back, and is true for a file it cannot read.
type ShellSettings interface {
	Files(projectDir, home string) []string
	Hooks(settings []byte) []string
	Governs(settings []byte, command string) bool
}
