package contracts

import (
	"context"
	"slices"
	"time"
)

// DefaultBound is how long a command may take to answer when its declaration sets no Bound.
const DefaultBound = time.Minute

// Cmd is the one neutral command concept the platform exposes.
type Cmd struct {
	Path     []string
	Params   []Param
	Help     string
	Run      func(ctx context.Context, in Input) (Result, error)
	ReadOnly bool
	Access   Access
	UIReach  UIReach
	Bound    time.Duration
}

// BoundOrDefault returns the longest time the command may take to answer, DefaultBound when its declaration sets none.
func (c Cmd) BoundOrDefault() time.Duration {
	if c.Bound == 0 {
		return DefaultBound
	}
	return c.Bound
}

// Param is one declared input.
type Param struct {
	Name          string
	Help          string
	Required      bool
	ValueRequired bool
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

// Builder fluently declares a Cmd.
type Builder struct {
	c      Cmd
	params paramSet
}

// New starts a command declaration under the given namespace path.
func New(path ...string) *Builder { return &Builder{c: Cmd{Path: path}} }

// Help sets the catalog key of the command's help text and returns the builder for chaining.
func (b *Builder) Help(key string) *Builder { b.c.Help = key; return b }

// Param declares a parameter the command accepts, with the catalog key of its help text and whether the caller must supply it.
func (b *Builder) Param(name, helpKey string, required bool) *Builder {
	b.params = b.params.with(newParam(name, helpKey, required, required))
	return b
}

// ValueParam declares a parameter that requires a value whenever it is supplied.
func (b *Builder) ValueParam(name, helpKey string, required bool) *Builder {
	b.params = b.params.with(newParam(name, helpKey, required, true))
	return b
}

// Secret hides the value of the last declared parameter from every output.
func (b *Builder) Secret() *Builder { return b.mark(ShownSecret) }

// CredentialURL shows the last declared parameter without the user and password of its URL.
func (b *Builder) CredentialURL() *Builder { return b.mark(ShownCredentialURL) }

// CommandLine shows the last declared parameter as a command line, with its secret forms masked.
func (b *Builder) CommandLine() *Builder { return b.mark(ShownCommand) }

func (b *Builder) mark(shown Shown) *Builder {
	b.params = b.params.mark(shown)
	return b
}

// Access declares the resource the command touches and the level it reaches, which a contributed command must carry to be run at all.
func (b *Builder) Access(resource Resource, level Level) *Builder {
	b.c.Access = Access{Resource: resource, Level: level}
	return b
}

// Reads declares the command read only and returns the builder for chaining.
func (b *Builder) Reads() *Builder { b.c.ReadOnly = true; return b }

// Reach declares which plugin interfaces may use the command and returns the builder for chaining.
func (b *Builder) Reach(reach UIReach) *Builder { b.c.UIReach = reach; return b }

// Bound declares the longest time the command may take to answer, zero keeping DefaultBound.
func (b *Builder) Bound(d time.Duration) *Builder { b.c.Bound = d; return b }

// Do sets the handler and returns the finished Cmd, or ErrParam naming the command when a mark named no declared parameter, or ErrBound when its bound is negative.
func (b *Builder) Do(run func(ctx context.Context, in Input) (Result, error)) (Cmd, error) {
	if b.params.markWithoutParam {
		return Cmd{}, commandError(b.c.Path, ErrParam)
	}
	if b.c.Bound < 0 {
		return Cmd{}, commandError(b.c.Path, ErrBound)
	}
	b.c.Params = b.params.list
	b.c.Run = run
	return b.c, nil
}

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
	if len(p.list) == 0 {
		p.markWithoutParam = true
		return p
	}
	marked := slices.Clone(p.list)
	marked[len(marked)-1].Shown = shown
	p.list = marked
	return p
}
