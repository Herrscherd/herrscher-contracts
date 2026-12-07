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
)

// Effect is what an operation does to the service behind an instance, and so
// how the host lets a session run it. It is a closed set whose zero value is
// not an effect.
type Effect int

const (
	// EffectRead changes nothing. A session runs it at once under read access
	// to the instance, and the host gives it a self tool.
	EffectRead Effect = iota + 1
	// EffectWrite changes the service. A session needs write access to the
	// instance and the host puts every call to the operator, a steward's and a
	// bypass session's included. A failed write counts as having reached the
	// service unless its error wraps [ErrConnectorUnsent].
	EffectWrite
	// EffectSend delivers something from the service to someone outside it, such
	// as a message. A session runs it at once under send access to the instance,
	// with no approval put to the operator per call: the grant is the approval.
	// A failed send counts as having reached the service unless its error wraps
	// [ErrConnectorUnsent].
	EffectSend
	// EffectAdmin changes the service beyond its content, such as deleting a
	// bucket. Only the operator runs it: it is never put to the operator on a
	// session's behalf, whatever the session's role.
	EffectAdmin
)

// String renders the effect as its short name. A value that names no effect
// prints its raw number.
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

// ParamRole is what a parameter of an operation names, which tells the host
// how to check it before the plugin sees it. It is a closed set whose zero
// value is not a role. A secret is never a parameter: it reaches the plugin
// through [ConnectorSecrets] alone.
type ParamRole int

const (
	// ParamTarget names the instance the operation runs on. The host parses it
	// with [ParseConnectorName], checks the caller's access to it, and hands it
	// over as [OperationCall.Target].
	ParamTarget ParamRole = iota + 1
	// ParamScopedPath is a path inside the instance. The host parses it with
	// [ParseScopedPath] and refuses it outside the scopes the instance exposes.
	// A required one may not be the root.
	ParamScopedPath
	// ParamLocalSource is a file of the caller's worktree that the operation
	// sends. The host opens it safely, as a regular file and within the
	// call's MaxBytes, and hands the plugin an [io.Reader], never a path. A
	// read never declares one: sending a file is a write.
	ParamLocalSource
	// ParamLocalSink is a file of the caller's worktree that receives the
	// stream an operation returns. The host writes it; the plugin never sees
	// it. Without it, the host returns the stream inline.
	ParamLocalSink
	// ParamValue is any other value, handed over as text.
	ParamValue
)

// String renders the role as its short name. A value that names no role prints
// its raw number.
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
	// Name is the parameter's name, as a connector word.
	Name string
	// Help is the catalog key of its help text.
	Help string
	// Role is what it names.
	Role ParamRole
	// Required makes a call without it a refusal. A target is always required.
	Required bool
}

// OperationSpec is the declaration of an operation: everything the host needs
// to give it a verb, a self tool, an access check, an approval, a journal entry
// and a size cap, without building an instance.
type OperationSpec struct {
	// Name is the second word of the verb, after the family, as a connector
	// word.
	Name string
	// Help is the catalog key of its help text.
	Help string
	// Effect is what it does to the service.
	Effect Effect
	// Params are its parameters, in the order the approval subject lists them
	// within each role.
	Params []OperationParam
	// Stream declares that the operation returns [OperationOutput.Stream].
	Stream bool
	// MaxBytes caps the stream it returns and every local source it reads,
	// at most [MaxOperationBytes]. It is required when Stream is set or a
	// [ParamLocalSource] is declared.
	MaxBytes int64
	// MaxDataBytes caps the JSON encoding of the data it returns, at most
	// [MaxOperationDataBytes]. Zero means [DefaultMaxDataBytes].
	MaxDataBytes int64
}

// MaxOperationBytes is the ceiling of an operation's MaxBytes: 1 GiB.
const MaxOperationBytes = 1 << 30

// MaxOperationDataBytes is the ceiling of an operation's MaxDataBytes: 16 MiB.
const MaxOperationDataBytes = 16 << 20

// DefaultMaxDataBytes is the cap of the JSON encoding of an operation's data
// when its MaxDataBytes is zero: 1 MiB.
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

// Operation is an [OperationSpec] bound to the one function that runs it on an
// instance of type C. Build one with [NewOperation].
type Operation[C any] struct {
	spec OperationSpec
	run  func(ctx context.Context, instance C, call OperationCall) (OperationOutput, error)
	text TextRenderer
}

// NewOperation binds a declaration to the function that runs it.
func NewOperation[C any](spec OperationSpec, run func(ctx context.Context, instance C, call OperationCall) (OperationOutput, error)) Operation[C] {
	return Operation[C]{spec: spec, run: run}
}

// ConnectorConfig is what a connector receives to build an instance: its name,
// its kind, its non-secret settings and Dir, the directory the host keeps for
// the connector's own files, the same for every instance of the family and
// readable by the operator alone, empty when the host gives none. Secrets come
// through [ConnectorSecrets] alone.
type ConnectorConfig struct {
	Instance ConnectorName
	Kind     string
	Settings PluginConfig
	Dir      string
}

// ConnectorFactory builds the instance of type C that the operations of a
// connector run on.
type ConnectorFactory[C any] func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) (C, error)

// OperationCall is one call of an operation as the host hands it to the
// plugin, every parameter already checked: the target the caller may reach,
// paths inside the instance's scopes, and local sources opened and capped.
// Paths and Values are keyed by parameter name; an absent path is the root.
// SourceSizes holds the size of each local source the host opened, by
// parameter name, so a plugin can announce it to the service. MaxBytes is the
// cap of this call's stream and of each of its local sources, at most the
// operation's own: the host lowers it for a stream it returns inline.
// [ConnectorInstance.Run] keeps only the paths, values and sources the
// operation declares.
type OperationCall struct {
	Target      ConnectorName
	Paths       map[string]ScopedPath
	Values      map[string]string
	Sources     map[string]io.Reader
	SourceSizes map[string]int64
	MaxBytes    int64
}

// Path returns the scoped path named name, the root when it is absent.
func (c OperationCall) Path(name string) ScopedPath { return c.Paths[name] }

// Value returns the value named name and whether it was given.
func (c OperationCall) Value(name string) (string, bool) {
	value, ok := c.Values[name]
	return value, ok
}

// SourceSize returns the size of the local source named name, and false when
// the host gave none.
func (c OperationCall) SourceSize(name string) (int64, bool) {
	size, ok := c.SourceSizes[name]
	return size, ok
}

// Source returns the local source named name and whether it was given.
func (c OperationCall) Source(name string) (io.Reader, bool) {
	source, ok := c.Sources[name]
	return source, ok
}

// OperationOutput is what an operation returns. Data is structured and holds
// no secret; [ConnectorInstance.Run] encodes it to JSON once and hands the
// host a [json.RawMessage], refused past the operation's MaxDataBytes. Meta is
// encoded the same way, within the same cap, and reaches the operation's
// [TextRenderer] alone, never the JSON the host prints, such as a listing cut
// short. Stream
// is set only by an operation that declares Stream; the host closes it.
type OperationOutput struct {
	Data   any
	Meta   any
	Stream io.ReadCloser
}

type boundOperation func(ctx context.Context, call OperationCall) (OperationOutput, error)

// Connector is the port of [CategoryConnector]: an external capability an
// agent reads from or acts on, such as a drive, a bucket, a calendar, a
// mailbox or a database. Build one with [NewConnector] and set it as
// [Plugin.Connector].
//
// # The port
//
// A plugin declares a family, the kinds it reaches with their sign in, a
// [ConnectorFactory] that builds an instance from its [ConnectorConfig] and the
// [ConnectorSecrets] the host lends it, and its operations. An operation is an
// [OperationSpec] (a name, a help key, typed parameters, an [Effect], a size
// cap) bound to one function by [NewOperation]. Nothing else: the plugin has no
// verb, no tool, no access, no approval, no journal and no file handling of its
// own.
//
// # What the host does with each declaration
//
//   - Family and operation: the verb "<family> <operation>" on the command line
//     and the daemon, and the self tool "<family>_<operation>" for an
//     [EffectRead] operation.
//   - Kind: the operator adds an instance with "<family> add <name> --kind k",
//     runs its [SignIn] in the terminal, stores the secrets, and lists the
//     instance without its secret settings.
//   - [ParamTarget]: the instance, and the access the caller's agent holds on it
//     (none, read or write), granted by the operator alone and never by a
//     session.
//   - [Effect]: read runs under read access; write needs write access and asks
//     the operator every time; admin is the operator's alone and never asked on
//     a session's behalf.
//   - [ParamScopedPath]: parsed by [ParseScopedPath], refused outside the scopes
//     the instance exposes, before any question is asked. When a read that
//     declares a scoped path is called with every one absent or at the root,
//     on an instance that exposes scopes, the host answers the list of those
//     scopes itself and the plugin is never called. A read that declares no
//     scoped path always runs.
//   - [ParamLocalSource] and [ParamLocalSink]: opened by the host inside the
//     session's worktree through an os.Root, with no link, no FIFO, no control
//     path and no .git, within MaxBytes, staged and renamed for a sink.
//   - The approval subject: [Connector.Subject], the same whatever form the
//     caller typed.
//   - The journal: every call, with the session's incarnation, the target, the
//     paths, the bytes and the outcome, written before the result is returned,
//     within the quota of the session's delegation tree. A failed write counts
//     as having reached the service unless its error wraps
//     [ErrConnectorUnsent].
//   - The family: [ValidateFamily] at registration, so a connector never
//     shadows another nor a verb family of the host.
//   - [ConnectorHooks]: Holds before an add, Forget on a removal, Tool for
//     the health of the host, each on [ConnectorConfig.Dir], the directory
//     the host keeps for the connector's own files.
//   - [Operation.WithText]: the text a human reads in place of the JSON data.
//
// # Drives
//
// The drive family maps onto it one verb at a time. drive ls is a read with a
// target and an optional scoped path, returning entries as Data; at the root of
// an instance that exposes folders, the host answers the list of folders
// itself and never calls the plugin. drive read is
// a read with a target, a required scoped path and a sink, declaring Stream and
// a 64 MiB cap; the host returns 1 MiB of text inline when no sink is named.
// drive write is a write with a target, a required scoped path and a source,
// capped at 64 MiB. The kinds gdrive, dropbox and onedrive sign in
// interactively and are [ConnectorKind.Linked], so a session may ask for one;
// proton signs in interactively with [ConnectorSetting.SignInOnly] secrets;
// s3 and r2 with keys. drive list, grant, remove, log, usage and
// prune stay in the host, since they act on the catalogue and the journal, not
// on the service.
//
// # Another connector
//
// A calendar is a family "calendar" with a kind "google" signed in with OAuth,
// a read "events" taking a target and a value "from", and a write "invite"
// taking a target, a scoped path naming the calendar and values for the time
// and the guest. An s3 connector is a family "bucket" with a kind "s3" signed
// in with keys, a read "get" that streams, a write "put" from a local source,
// and an admin "purge".
type Connector struct {
	family       string
	kinds        []ConnectorKind
	operations   []OperationSpec
	texts        map[string]TextRenderer
	unbound      []string
	hooks        ConnectorHooks
	capabilities []Capability
	build        func(ctx context.Context, config ConnectorConfig, secrets ConnectorSecrets) (map[string]boundOperation, io.Closer, error)
}

// NewConnector declares a connector of the given family. It does not check the
// declaration: the host calls [Connector.Validate] when it registers the
// plugin, and the plugin's tests run the connectortest checks. When C
// implements [io.Closer], the host closes an instance it no longer uses.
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

// Operation returns the declaration of the operation named name, and false
// when the connector declares none.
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

// Build builds an instance from config, lending it secrets. A declaration
// that [Connector.Validate] refuses is never built and returns its error. The
// instance sees only the secrets its kind declares: any other key returns an
// error matching [ErrUndeclaredSecret] without reaching secrets. A config with
// a zero Instance returns [ErrInvalidConnectorWord], and one whose Kind the
// connector does not declare returns [ErrUnknownConnectorKind].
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

// Subject is the canonical approval subject of a call, as words: the family,
// the operation, the target, every scoped path in declared order (empty when
// absent), then every other parameter given, in declared order, as "--name"
// and its value. A [ParamValue] of 120 runes or more, or one that holds
// "…sha256:", reads as its first 120 runes, then "…sha256:" and the first 16
// hex digits of the SHA-256 of the whole value. A value shown whole holds no
// "…sha256:", so no literal reads as the digest form of another value. args
// holds the values by parameter name, whatever form the caller typed them in;
// the target and the paths are parsed, so two spellings of one call give one
// subject. An operation the connector does not declare returns
// [ErrUnknownOperation], and a target or a path that does not parse returns
// its parse error.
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

// ConnectorInstance is a built instance of a connector, which the host runs
// operations on. It is safe for concurrent calls when the plugin's instance is.
type ConnectorInstance struct {
	name       ConnectorName
	specs      []OperationSpec
	operations map[string]boundOperation
	closer     io.Closer
}

// Name is the instance's name.
func (i *ConnectorInstance) Name() ConnectorName { return i.name }

// Run runs the operation named operation on a call checked against its
// declaration. It refuses an operation the connector does not declare with
// [ErrUnknownOperation], a call whose target is not this instance with
// [ErrWrongInstance], a call without a required parameter, or with a required
// scoped path at the root, with [ErrMissingParam] (the host checks a required
// sink, which Run never sees), and a MaxBytes outside 1 to the operation's
// cap, on an operation that has one, with [ErrConnectorTooLarge]. It hands
// the plugin only the values, paths and sources the operation declares, each
// source capped at the call's MaxBytes.
//
// It returns the data encoded once as a [json.RawMessage], refused with
// [ErrConnectorTooLarge] past MaxDataBytes. A stream the operation returns
// without declaring Stream is closed and refused with [ErrUndeclaredStream]; a
// declared one is bounded to the call's MaxBytes and ends with
// [ErrConnectorTooLarge] past it, and with the context's error once ctx is
// done. Whenever it returns an error, the output is empty and any stream the
// plugin returned is closed.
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
