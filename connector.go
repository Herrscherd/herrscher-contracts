package contracts

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

// Effect is what an operation does to the service behind an instance, and so how the host lets a session run it.
type Effect int

const (
	// EffectRead changes nothing.
	EffectRead Effect = iota + 1
	// EffectWrite changes the service. A failed write counts as having reached it unless its error wraps [ErrConnectorUnsent].
	EffectWrite
	// EffectSend delivers something to someone outside the service, run at once under the send grant. A failed send counts as having reached the service unless its error wraps [ErrConnectorUnsent].
	EffectSend
	// EffectAdmin changes the service beyond its content, such as deleting a whole container.
	EffectAdmin
)

// String renders the effect as its short name.
func (e Effect) String() string {
	switch e {
	case EffectRead:
		return "read"
	case EffectWrite:
		return "write"
	case EffectSend:
		return "send"
	case EffectAdmin:
		return "admin"
	}
	return fmt.Sprintf("Effect(%d)", int(e))
}

// MarshalText writes the short name of the effect, and refuses a value that is none of the four.
func (e Effect) MarshalText() ([]byte, error) {
	if !e.known() {
		return nil, fmt.Errorf("%w: %d", ErrUnknownEffect, int(e))
	}
	return []byte(e.String()), nil
}

// UnmarshalText reads the short name of an effect and refuses any other word.
func (e *Effect) UnmarshalText(text []byte) error {
	for _, candidate := range effects() {
		if candidate.String() == string(text) {
			*e = candidate
			return nil
		}
	}
	return fmt.Errorf("%w: %q", ErrUnknownEffect, text)
}

func effects() []Effect {
	return []Effect{EffectRead, EffectWrite, EffectSend, EffectAdmin}
}

func (e Effect) known() bool {
	return slices.Contains(effects(), e)
}

// ParamRole is what a parameter of an operation names, which tells the host how to check it before the plugin sees it.
type ParamRole int

const (
	// ParamTarget names the instance the operation runs on.
	ParamTarget ParamRole = iota + 1
	// ParamScopedPath is a path inside the instance.
	ParamScopedPath
	// ParamLocalSource is a file of the caller's worktree that the operation sends.
	ParamLocalSource
	// ParamLocalSink is a file of the caller's worktree that receives the stream an operation returns.
	ParamLocalSink
	// ParamValue is any other value, handed over as text.
	ParamValue
)

// String renders the role as its short name.
func (r ParamRole) String() string {
	switch r {
	case ParamTarget:
		return "target"
	case ParamScopedPath:
		return "scoped_path"
	case ParamLocalSource:
		return "local_source"
	case ParamLocalSink:
		return "local_sink"
	case ParamValue:
		return "value"
	}
	return fmt.Sprintf("ParamRole(%d)", int(r))
}

// OperationParam is one declared parameter of an operation.
type OperationParam struct {
	Name     string
	Help     string
	Role     ParamRole
	Required bool
	// OperatorOnly asks the host to refuse the parameter from a session, in a call as in a proposal; a host older than the field ignores it. It is an optional [ParamValue].
	OperatorOnly bool
}

// OperationSpec is the declaration of an operation: everything the host needs to give it a verb, a self tool, an access check, an approval, a journal entry and a size cap, without building an instance.
type OperationSpec struct {
	Name         string
	Help         string
	Resource     Resource
	Effect       Effect
	Params       []OperationParam
	Stream       bool
	MaxBytes     int64
	MaxDataBytes int64
	// Occupations asks the host to give the operation its own occupations over the window named by two of its values.
	Occupations *OccupationWindow
	// Proposable lets an agent propose a call of the operation, which the operator then keeps or ignores. It needs effect [EffectWrite].
	Proposable bool
}

// OccupationWindow names the two values of an operation that bound the window in which the host gives its occupations.
type OccupationWindow struct {
	From string
	To   string
}

// OccupationOriginSchedule is the origin of an occupation the host takes from a scheduled task.
const OccupationOriginSchedule = "schedule"

// Occupation is a moment the host keeps busy for the operator, handed to an operation that declares an [OccupationWindow]: a scheduled run, with its title and its origin.
type Occupation struct {
	Start  time.Time `json:"start"`
	Title  string    `json:"title"`
	Origin string    `json:"origin"`
}

// MaxOperationBytes is the ceiling of an operation's MaxBytes: 1 GiB.
const MaxOperationBytes = 1 << 30

// MaxOperationDataBytes is the ceiling of an operation's MaxDataBytes: 16 MiB.
const MaxOperationDataBytes = 16 << 20

// DefaultMaxDataBytes is the cap of the JSON encoding of an operation's data when its MaxDataBytes is zero: 1 MiB.
const DefaultMaxDataBytes = 1 << 20

const (
	subjectValueKept    = 120
	subjectDigestMark   = "…sha256:"
	subjectDigestDigits = 16
)

func (s *OperationSpec) dataCap() int64 {
	if s.MaxDataBytes > 0 {
		return s.MaxDataBytes
	}
	return DefaultMaxDataBytes
}

// Operation is an [OperationSpec] bound to the one function that runs it on an instance of type C.
type Operation[C any] struct {
	spec OperationSpec
	run  func(ctx context.Context, instance C, call OperationCall) (OperationOutput, error)
	text TextRenderer
}

// NewOperation binds a declaration to the function that runs it.
func NewOperation[C any](spec OperationSpec, run func(ctx context.Context, instance C, call OperationCall) (OperationOutput, error)) Operation[C] {
	return Operation[C]{spec: spec, run: run}
}

// ConnectorConfig is what a connector receives to build an instance: its name, its kind, its non-secret settings and Dir, the directory the host keeps for the connector's own files, the same for every instance of the family and readable by the operator alone, empty when the host gives none, and Peers, the [PeerResolver] that hands the connector the instances its own settings declare, nil when the host gives none.
type ConnectorConfig struct {
	Instance ConnectorName
	Kind     string
	Settings PluginConfig
	Dir      string
	Peers    PeerResolver
}

// ConnectorFactory builds the instance of type C that the operations of a connector run on.
type ConnectorFactory[C any] func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) (C, error)

// OperationCall is one call of an operation as the host hands it to the plugin, every parameter already checked: the target the caller may reach, paths inside the instance's scopes, and local sources opened and capped.
type OperationCall struct {
	Target      ConnectorName
	Paths       map[string]ScopedPath
	Values      map[string]string
	Sources     map[string]io.Reader
	SourceSizes map[string]int64
	MaxBytes    int64
	// Occupations are the host's occupations in the window of the operation, set when the operation declares one.
	Occupations []Occupation
	// OccupationsCapped reports that the host stopped listing its occupations before the end of the window.
	OccupationsCapped bool
}

// Path returns the scoped path named name, the root when it is absent.
func (c OperationCall) Path(name string) ScopedPath { return c.Paths[name] }

// Value returns the value named name and whether it was given.
func (c OperationCall) Value(name string) (string, bool) {
	value, ok := c.Values[name]
	return value, ok
}

// SourceSize returns the size of the local source named name, and false when the host gave none.
func (c OperationCall) SourceSize(name string) (int64, bool) {
	size, ok := c.SourceSizes[name]
	return size, ok
}

// Source returns the local source named name and whether it was given.
func (c OperationCall) Source(name string) (io.Reader, bool) {
	source, ok := c.Sources[name]
	return source, ok
}

// OperationOutput is what an operation returns.
type OperationOutput struct {
	Data   any
	Meta   any
	Stream io.ReadCloser
}

type boundOperation func(ctx context.Context, call OperationCall) (OperationOutput, error)

// Connector is the port of [CategoryConnector]: an external capability an agent reads from or acts on.
type Connector struct {
	family     string
	kinds      []ConnectorKind
	operations []OperationSpec
	texts      map[string]TextRenderer
	unbound    []string
	hooks      ConnectorHooks
	build      func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) (map[string]boundOperation, io.Closer, error)
}

// NewConnector declares a connector of the given family.
func NewConnector[C any](family string, kinds []ConnectorKind, build ConnectorFactory[C], operations ...Operation[C]) *Connector {
	specs := make([]OperationSpec, 0, len(operations))
	texts := make(map[string]TextRenderer)
	var unbound []string
	for index := range operations {
		specs = append(specs, operations[index].spec)
		if operations[index].run == nil {
			unbound = append(unbound, operations[index].spec.Name)
		}
		if operations[index].text != nil {
			texts[operations[index].spec.Name] = operations[index].text
		}
	}
	connector := &Connector{family: family, kinds: slices.Clone(kinds), operations: specs, texts: texts, unbound: unbound}
	if build == nil {
		return connector
	}
	connector.build = func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) (map[string]boundOperation, io.Closer, error) {
		instance, err := build(ctx, config, secrets)
		if err != nil {
			return nil, nil, err
		}
		bound := make(map[string]boundOperation, len(operations))
		for index := range operations {
			run := operations[index].run
			bound[operations[index].spec.Name] = func(ctx context.Context, call OperationCall) (OperationOutput, error) {
				return run(ctx, instance, call)
			}
		}
		var closer io.Closer
		if closing, closes := any(instance).(io.Closer); closes {
			closer = closing
		}
		return bound, closer, nil
	}
	return connector
}

// Family is the first word of the connector's verbs.
func (c *Connector) Family() string { return c.family }

// Kinds returns a copy of the kinds the connector reaches.
func (c *Connector) Kinds() []ConnectorKind { return slices.Clone(c.kinds) }

// Operations returns a copy of the declarations of its operations.
func (c *Connector) Operations() []OperationSpec { return slices.Clone(c.operations) }

// Operation returns the declaration of the operation named name, and false when the connector declares none.
func (c *Connector) Operation(name string) (OperationSpec, bool) {
	index := slices.IndexFunc(c.operations, func(spec OperationSpec) bool { return spec.Name == name })
	if index < 0 {
		return OperationSpec{}, false
	}
	return c.operations[index], true
}

func (c *Connector) kind(name string) (ConnectorKind, bool) {
	index := slices.IndexFunc(c.kinds, func(kind ConnectorKind) bool { return kind.Name == name })
	if index < 0 {
		return ConnectorKind{}, false
	}
	return c.kinds[index], true
}

// Build builds an instance from config, lending it secrets.
func (c *Connector) Build(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) (*ConnectorInstance, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if config.Instance.IsZero() {
		return nil, ErrInvalidConnectorWord
	}
	kind, known := c.kind(config.Kind)
	if !known {
		return nil, ErrUnknownConnectorKind
	}
	bound, closer, err := c.build(ctx, config, kind.lentSecrets(secrets))
	if err != nil {
		return nil, fmt.Errorf("build %s %s: %w", c.family, config.Instance, err)
	}
	return &ConnectorInstance{name: config.Instance, specs: c.operations, operations: bound, closer: closer}, nil
}

// Subject is the canonical approval subject of a call, as words: the family, the operation, the target, every scoped path in declared order (empty when absent), then every other parameter given, in declared order, as "--name" and its value.
func (c *Connector) Subject(operation string, args map[string]string) ([]string, error) {
	spec, declared := c.Operation(operation)
	if !declared {
		return nil, ErrUnknownOperation
	}
	words := []string{c.family, spec.Name}
	for _, role := range []ParamRole{ParamTarget, ParamScopedPath} {
		for index := range spec.Params {
			if spec.Params[index].Role != role {
				continue
			}
			word, err := canonicalWord(role, args[spec.Params[index].Name])
			if err != nil {
				return nil, err
			}
			words = append(words, word)
		}
	}
	return append(words, flaggedWords(spec.Params, args)...), nil
}

func flaggedWords(params []OperationParam, args map[string]string) []string {
	var words []string
	for index := range params {
		param := &params[index]
		if param.Role == ParamTarget || param.Role == ParamScopedPath {
			continue
		}
		if value, given := args[param.Name]; given {
			if param.Role == ParamValue {
				value = subjectValue(value)
			}
			words = append(words, "--"+param.Name, value)
		}
	}
	return words
}

func subjectValue(value string) string {
	runes := []rune(value)
	if len(runes) < subjectValueKept && !strings.Contains(value, subjectDigestMark) {
		return value
	}
	digest := sha256.Sum256([]byte(value))
	return string(runes[:min(len(runes), subjectValueKept)]) + subjectDigestMark + hex.EncodeToString(digest[:])[:subjectDigestDigits]
}

func canonicalWord(role ParamRole, raw string) (string, error) {
	if role == ParamTarget {
		name, err := ParseConnectorName(raw)
		return name.String(), err
	}
	path, err := ParseScopedPath(raw)
	return path.String(), err
}

// ConnectorInstance is a built instance of a connector, which the host runs operations on.
type ConnectorInstance struct {
	name       ConnectorName
	specs      []OperationSpec
	operations map[string]boundOperation
	closer     io.Closer
}

// Name is the instance's name.
func (i *ConnectorInstance) Name() ConnectorName { return i.name }

// Run runs the operation named operation on a call checked against its declaration.
func (i *ConnectorInstance) Run(ctx context.Context, operation string, call OperationCall) (OperationOutput, error) {
	index := slices.IndexFunc(i.specs, func(spec OperationSpec) bool { return spec.Name == operation })
	run, bound := i.operations[operation]
	if index < 0 || !bound {
		return OperationOutput{}, ErrUnknownOperation
	}
	spec := &i.specs[index]
	checked, err := i.checkedCall(spec, call)
	if err != nil {
		return OperationOutput{}, err
	}
	output, err := run(ctx, checked)
	if err == nil {
		output, err = encodedOutput(output, spec.dataCap())
	}
	if err == nil && output.Stream != nil && !spec.Stream {
		err = ErrUndeclaredStream
	}
	if err != nil {
		return OperationOutput{}, errors.Join(err, closeStream(output.Stream))
	}
	if output.Stream != nil {
		output.Stream = BoundStream(ctx, output.Stream, checked.MaxBytes)
	}
	return output, nil
}

func (i *ConnectorInstance) checkedCall(spec *OperationSpec, call OperationCall) (OperationCall, error) {
	if call.Target != i.name {
		return OperationCall{}, ErrWrongInstance
	}
	if spec.MaxBytes > 0 && (call.MaxBytes < 1 || call.MaxBytes > spec.MaxBytes) {
		return OperationCall{}, ErrConnectorTooLarge
	}
	checked := OperationCall{Target: call.Target, MaxBytes: call.MaxBytes}
	for index := range spec.Params {
		param := &spec.Params[index]
		given, err := takeParam(&checked, param, call)
		if err != nil {
			return OperationCall{}, err
		}
		if param.Required && !given {
			return OperationCall{}, fmt.Errorf("%s: %w", param.Name, ErrMissingParam)
		}
	}
	if spec.Occupations != nil {
		checked.Occupations = call.Occupations
		checked.OccupationsCapped = call.OccupationsCapped
	}
	return checked, nil
}

func takeParam(checked *OperationCall, param *OperationParam, from OperationCall) (bool, error) {
	switch param.Role {
	case ParamScopedPath:
		path, given := from.Paths[param.Name]
		if given {
			checked.Paths = withEntry(checked.Paths, param.Name, path)
		}
		return given && !path.IsRoot(), nil
	case ParamValue:
		value, given := from.Values[param.Name]
		if given {
			checked.Values = withEntry(checked.Values, param.Name, value)
		}
		return given, nil
	case ParamLocalSource:
		source, given := from.Sources[param.Name]
		if given {
			checked.Sources = withEntry[io.Reader](checked.Sources, param.Name, &cappedReader{reader: source, left: from.MaxBytes})
			if size, sized := from.SourceSizes[param.Name]; sized {
				checked.SourceSizes = withEntry(checked.SourceSizes, param.Name, size)
			}
		}
		return given, nil
	case ParamTarget, ParamLocalSink:
		return true, nil
	}
	return false, ErrUnknownParamRole
}

func withEntry[Value any](entries map[string]Value, name string, value Value) map[string]Value {
	if entries == nil {
		entries = make(map[string]Value)
	}
	entries[name] = value
	return entries
}

func closeStream(stream io.ReadCloser) error {
	if stream == nil {
		return nil
	}
	return stream.Close()
}

func encodedOutput(output OperationOutput, maxBytes int64) (OperationOutput, error) {
	if output.Data != nil {
		data, err := encodedValue(output.Data, maxBytes)
		if err != nil {
			return output, err
		}
		output.Data = data
	}
	if output.Meta != nil {
		meta, err := encodedValue(output.Meta, maxBytes)
		if err != nil {
			return output, err
		}
		output.Meta = meta
	}
	return output, nil
}

func encodedValue(value any, maxBytes int64) (json.RawMessage, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode connector data: %w", err)
	}
	if int64(len(encoded)) > maxBytes {
		return nil, ErrConnectorTooLarge
	}
	return json.RawMessage(encoded), nil
}

// Close closes the plugin's instance when it implements [io.Closer].
func (i *ConnectorInstance) Close() error {
	if i.closer == nil {
		return nil
	}
	return i.closer.Close()
}
