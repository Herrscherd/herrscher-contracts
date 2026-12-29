package command

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

// SessionAccess is what an agent or steward session may do with a command.
type SessionAccess uint8

// The five answers a session can get for a command: run it, run only the reads, run it on the session itself only, hand it to the operator, or refuse it.
const (
	SessionAll SessionAccess = iota + 1
	SessionReads
	SessionAsks
	SessionNever
	SessionOwn
)

func (s SessionAccess) known() bool {
	switch s {
	case SessionAll, SessionReads, SessionAsks, SessionNever, SessionOwn:
		return true
	}
	return false
}

// Daemon is where a command runs: in the calling process, in the daemon when it runs, or only in the daemon.
type Daemon uint8

// The three routes a command can take to the daemon.
const (
	DaemonNone Daemon = iota + 1
	DaemonIfRunning
	DaemonRequired
)

func (d Daemon) known() bool {
	switch d {
	case DaemonNone, DaemonIfRunning, DaemonRequired:
		return true
	}
	return false
}

// Shown is how the rendered output shows a parameter's value.
type Shown uint8

// The four ways a parameter's value is shown.
const (
	ShownPlain Shown = iota + 1
	ShownSecret
	ShownCredentialURL
	ShownCommand
)

func shownModes() []Shown {
	return []Shown{ShownPlain, ShownSecret, ShownCredentialURL, ShownCommand}
}

func (s Shown) known() bool {
	return slices.Contains(shownModes(), s)
}

// ErrUnknownShown reports a shown word that is none of the four ways a value is shown.
var ErrUnknownShown = errors.New("unknown shown")

// MarshalText writes the wire word of the way a value is shown, and refuses a value that is none of the four.
func (s Shown) MarshalText() ([]byte, error) {
	if !s.known() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownShown, uint8(s))
	}
	return []byte(s.text()), nil
}

// UnmarshalText reads the wire word of a way a value is shown and refuses any other word.
func (s *Shown) UnmarshalText(text []byte) error {
	for _, candidate := range shownModes() {
		if candidate.text() == string(text) {
			*s = candidate
			return nil
		}
	}
	return fmt.Errorf("%w: %q", ErrUnknownShown, text)
}

func (s Shown) text() string {
	switch s {
	case ShownPlain:
		return "plain"
	case ShownSecret:
		return "secret"
	case ShownCredentialURL:
		return "credential-url"
	case ShownCommand:
		return "command"
	}
	return ""
}

// ErrInvalidName reports a command name that is empty, has a space or a star, or is not lower case.
var ErrInvalidName = errors.New("invalid command name")

// Name is one segment of a command path, valid by construction.
type Name struct{ text string }

// ParseName returns the name for a non empty, lower case segment without spaces or stars.
func ParseName(text string) (Name, error) {
	if text == "" || text != strings.ToLower(text) || strings.ContainsAny(text, "*") || strings.IndexFunc(text, unicode.IsSpace) >= 0 {
		return Name{}, fmt.Errorf("%w: %q", ErrInvalidName, text)
	}
	return Name{text: text}, nil
}

// String returns the segment as it is written in a command path.
func (n Name) String() string { return n.text }

func (n Name) valid() bool { return n.text != "" }

type optional[T any] struct {
	value T
	set   bool
}

func some[T any](value T) optional[T] { return optional[T]{value: value, set: true} }

func (o optional[T]) or(inherited optional[T]) optional[T] {
	if o.set {
		return o
	}
	return inherited
}

// Spec is one mounted command as a catalog, a help screen or a tool list reads it.
type Spec struct {
	Path   []string          `json:"path"`
	Help   string            `json:"help,omitempty"`
	Params []SpecParam       `json:"params,omitempty"`
	Effect contracts.Effect  `json:"effect"`
	Access *contracts.Access `json:"access,omitempty"`
	Tool   bool              `json:"tool,omitempty"`
	Bound  time.Duration     `json:"bound"`
}

// SpecParam is one parameter of a Spec.
type SpecParam struct {
	Name     string `json:"name"`
	Help     string `json:"help,omitempty"`
	Required bool   `json:"required,omitempty"`
	Value    bool   `json:"value,omitempty"`
	Operand  bool   `json:"operand,omitempty"`
	Shown    Shown  `json:"shown,omitempty"`
}
