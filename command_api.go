package contracts

import (
	"slices"
	"time"
)

// DefaultBound is how long a command may take to answer when its declaration sets no Bound.
const DefaultBound = time.Minute

// Param is one declared input. Operand says that its value may also be given by position, in the order the operands are declared.
type Param struct {
	Name          string
	Help          string
	Required      bool
	ValueRequired bool
	Operand       bool
	Shown         Shown
}

// Input is the parsed, format-agnostic invocation handed to a handler.
type Input struct {
	Args map[string]string
	Rest []string
	JSON bool
}

// Lookup returns a param value and whether it was supplied.
func (in Input) Lookup(name string) (string, bool) {
	v, ok := in.Args[name]
	return v, ok
}

// Get returns a param value, empty if absent.
func (in Input) Get(name string) string { return in.Args[name] }

// Bool reports whether a param was supplied as the literal "true".
func (in Input) Bool(name string) bool { return in.Args[name] == "true" }

func newParam(name, helpKey string, required, valueRequired bool) Param {
	return Param{Name: name, Help: helpKey, Required: required, ValueRequired: valueRequired, Shown: ShownPlain}
}

type paramSet struct {
	list             []Param
	markWithoutParam bool
}

func (p paramSet) with(param Param) paramSet {
	return paramSet{list: append(slices.Clone(p.list), param), markWithoutParam: p.markWithoutParam}
}

func (p paramSet) mark(shown Shown) paramSet {
	return p.changeLast(func(param *Param) { param.Shown = shown })
}

func (p paramSet) operand() paramSet {
	return p.changeLast(func(param *Param) { param.Operand = true })
}

func (p paramSet) changeLast(change func(*Param)) paramSet {
	if len(p.list) == 0 {
		p.markWithoutParam = true
		return p
	}
	marked := slices.Clone(p.list)
	change(&marked[len(marked)-1])
	p.list = marked
	return p
}
