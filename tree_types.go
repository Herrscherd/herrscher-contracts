package contracts

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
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

func (s Shown) known() bool {
	switch s {
	case ShownPlain, ShownSecret, ShownCredentialURL, ShownCommand:
		return true
	}
	return false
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
	Path   []string
	Help   string
	Params []SpecParam
	Effect Effect
	Access *Access
	Tool   bool
	Bound  time.Duration
}

// SpecParam is one parameter of a Spec.
type SpecParam struct {
	Name     string
	Help     string
	Required bool
	Value    bool
	Shown    Shown
}
