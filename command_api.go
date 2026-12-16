package contracts

import "context"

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
type Builder struct{ c Cmd }

// New starts a command declaration under the given namespace path.
func New(path ...string) *Builder { return &Builder{c: Cmd{Path: path}} }

// Help sets the catalog key of the command's help text and returns the builder for chaining.
func (b *Builder) Help(key string) *Builder { b.c.Help = key; return b }

// Param declares a parameter the command accepts, with the catalog key of its help text and whether the caller must supply it.
func (b *Builder) Param(name, helpKey string, required bool) *Builder {
	b.c.Params = append(b.c.Params, Param{
		Name: name, Help: helpKey, Required: required, ValueRequired: required, Shown: ShownPlain,
	})
	return b
}

// ValueParam declares a parameter that requires a value whenever it is supplied.
func (b *Builder) ValueParam(name, helpKey string, required bool) *Builder {
	b.c.Params = append(b.c.Params, Param{
		Name: name, Help: helpKey, Required: required, ValueRequired: true, Shown: ShownPlain,
	})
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

// Do sets the handler and returns the finished Cmd.
func (b *Builder) Do(fn func(ctx context.Context, in Input) (Result, error)) Cmd {
	b.c.Run = fn
	return b.c
}
