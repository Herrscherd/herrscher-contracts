package contracts

import (
	"context"
	"slices"
)

// Cmd is the one neutral command concept the platform exposes.
type Cmd struct {
	Path     []string
	Params   []Param
	Help     string
	Run      func(ctx context.Context, in Input) (Result, error)
	ReadOnly bool
	Access   Access
	UIReach  UIReach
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
	c        Cmd
	unmarked bool
}

// New starts a command declaration under the given namespace path.
func New(path ...string) *Builder { return &Builder{c: Cmd{Path: path}} }

// Help sets the catalog key of the command's help text and returns the builder for chaining.
func (b *Builder) Help(key string) *Builder { b.c.Help = key; return b }

// Param declares a parameter the command accepts, with the catalog key of its help text and whether the caller must supply it.
func (b *Builder) Param(name, helpKey string, required bool) *Builder {
	b.c.Params = withParam(b.c.Params, newParam(name, helpKey, required, required))
	return b
}

// ValueParam declares a parameter that requires a value whenever it is supplied.
func (b *Builder) ValueParam(name, helpKey string, required bool) *Builder {
	b.c.Params = withParam(b.c.Params, newParam(name, helpKey, required, true))
	return b
}

// Secret hides the value of the last declared parameter from every output.
func (b *Builder) Secret() *Builder { return b.mark(ShownSecret) }

// CredentialURL shows the last declared parameter without the user and password of its URL.
func (b *Builder) CredentialURL() *Builder { return b.mark(ShownCredentialURL) }

// CommandLine shows the last declared parameter as a command line, with its secret forms masked.
func (b *Builder) CommandLine() *Builder { return b.mark(ShownCommand) }

func (b *Builder) mark(shown Shown) *Builder {
	params, marked := markLast(b.c.Params, shown)
	if !marked {
		b.unmarked = true
		return b
	}
	b.c.Params = params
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

// Do sets the handler and returns the finished Cmd, or ErrParam when a mark named no declared parameter.
func (b *Builder) Do(run func(ctx context.Context, in Input) (Result, error)) (Cmd, error) {
	if b.unmarked {
		return Cmd{}, ErrParam
	}
	b.c.Run = run
	return b.c, nil
}

func newParam(name, helpKey string, required, valueRequired bool) Param {
	return Param{Name: name, Help: helpKey, Required: required, ValueRequired: valueRequired, Shown: ShownPlain}
}

func withParam(params []Param, param Param) []Param {
	return append(slices.Clone(params), param)
}

func markLast(params []Param, shown Shown) ([]Param, bool) {
	if len(params) == 0 {
		return params, false
	}
	marked := slices.Clone(params)
	marked[len(marked)-1].Shown = shown
	return marked, true
}
