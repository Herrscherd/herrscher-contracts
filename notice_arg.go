package contracts

import (
	"fmt"
	"slices"
)

// ArgKind is the closed set of argument kinds.
type ArgKind uint8

const (
	// ArgText is a string shown as it is.
	ArgText ArgKind = iota + 1
	// ArgCount is an integer that also selects the plural form of the text.
	ArgCount
	// ArgRef is the identifier of a platform object, such as a channel.
	ArgRef
	// ArgList is an ordered list of texts that the text shows as alternatives, such as the kinds a placement accepts.
	ArgList
)

// Arg is one named argument of a Notice.
type Arg struct {
	name  string
	kind  ArgKind
	value any
}

// Text returns a string argument named name.
func Text(name, value string) Arg {
	return Arg{name: name, kind: ArgText, value: value}
}

// Count returns the count argument, named Count, that selects the plural form.
func Count(n int) Arg {
	return Arg{name: countName, kind: ArgCount, value: n}
}

// Ref returns the identifier argument named name of a platform object.
func Ref(name, id string) Arg {
	return Arg{name: name, kind: ArgRef, value: id}
}

// List returns the list argument named name, whose values the text shows as alternatives: "a, b or c" in English.
func List(name string, values []string) Arg {
	return Arg{name: name, kind: ArgList, value: slices.Clone(values)}
}

// Name returns the name the text refers to the argument by.
func (a Arg) Name() string { return a.name }

// Kind returns the kind the argument was built with.
func (a Arg) Kind() ArgKind { return a.kind }

// Value returns the string of a text or ref argument, the int of a count, the []string of a list, or the json.RawMessage of an argument whose kind is unknown; that value is not comparable with ==.
func (a Arg) Value() any { return a.value }

func (a Arg) checkKind() error {
	if (a.name == countName) != (a.kind == ArgCount) {
		return fmt.Errorf("argument of kind %d: %w", uint8(a.kind), ErrNoticeArgs)
	}
	return nil
}

func (a Arg) param() (any, bool) {
	switch a.kind {
	case ArgText, ArgRef, ArgCount, ArgList:
		return a.value, true
	}
	return nil, false
}
