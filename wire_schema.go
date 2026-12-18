package contracts

import (
	"encoding/json"
	"slices"

	"github.com/invopop/jsonschema"
)

const (
	maxNoticeSchemaArgs      = 16
	maxNoticeSchemaNameChars = 256
	maxNoticeSchemaCode      = "65535"
	maxNoticeSchemaKind      = "255"
)

func stringEnumSchema(values ...string) *jsonschema.Schema {
	enum := make([]any, 0, len(values))
	for _, value := range values {
		enum = append(enum, value)
	}
	return &jsonschema.Schema{Type: "string", Enum: enum}
}

func namedProperties(entries ...namedSchema) *jsonschema.Schema {
	props := jsonschema.NewProperties()
	required := make([]string, 0, len(entries))
	for _, entry := range entries {
		props.Set(entry.name, entry.schema)
		if !entry.optional {
			required = append(required, entry.name)
		}
	}
	return &jsonschema.Schema{Type: "object", Required: required, Properties: props, AdditionalProperties: jsonschema.FalseSchema}
}

type namedSchema struct {
	name     string
	schema   *jsonschema.Schema
	optional bool
}

func field(name string, schema *jsonschema.Schema) namedSchema {
	return namedSchema{name: name, schema: schema}
}

func optionalField(name string, schema *jsonschema.Schema) namedSchema {
	return namedSchema{name: name, schema: schema, optional: true}
}

func integerRange(minimum, maximum string) *jsonschema.Schema {
	return &jsonschema.Schema{Type: "integer", Minimum: json.Number(minimum), Maximum: json.Number(maximum)}
}

// JSONSchema describes the text form of a decision: allow or deny.
func (d ApprovalDecision) JSONSchema() *jsonschema.Schema {
	return stringEnumSchema(string(DecisionAllow), string(DecisionDeny))
}

// JSONSchema describes the text form of a refusal: each code this version defines.
func (r ApprovalRefusal) JSONSchema() *jsonschema.Schema {
	codes := ApprovalRefusals()
	values := make([]string, 0, len(codes))
	for _, code := range codes {
		values = append(values, string(code))
	}
	return stringEnumSchema(values...)
}

// JSONSchema describes the text form of a compaction trigger: each trigger this version defines.
func (t CompactTrigger) JSONSchema() *jsonschema.Schema {
	triggers := CompactTriggers()
	values := make([]string, 0, len(triggers))
	for _, trigger := range triggers {
		values = append(values, trigger.String())
	}
	return stringEnumSchema(values...)
}

// JSONSchema describes the text form of a turn outcome that is not a completed turn.
func (o TurnOutcome) JSONSchema() *jsonschema.Schema {
	return stringEnumSchema(string(TurnFailed), string(TurnInterrupted))
}

// JSONSchema describes the text form of a tool call state.
func (s ToolCallState) JSONSchema() *jsonschema.Schema {
	return stringEnumSchema(ToolCallStarted.String(), ToolCallSucceeded.String(), ToolCallFailed.String())
}

// JSONSchema describes the text form of a pull request state.
func (s PullRequestState) JSONSchema() *jsonschema.Schema {
	states := PullRequestStates()
	values := make([]string, 0, len(states))
	for _, state := range states {
		values = append(values, state.String())
	}
	return stringEnumSchema(values...)
}

// JSONSchema describes the text form of a tool access level.
func (a ToolAccess) JSONSchema() *jsonschema.Schema {
	levels := ToolAccesses()
	values := make([]string, 0, len(levels))
	for _, level := range levels {
		values = append(values, level.String())
	}
	return stringEnumSchema(values...)
}

// JSONSchema describes the editor names a plugin may declare.
func (e UIEditorName) JSONSchema() *jsonschema.Schema {
	names := UIEditorNames()
	values := make([]string, 0, len(names))
	for _, name := range names {
		values = append(values, string(name))
	}
	return stringEnumSchema(values...)
}

// JSONSchema describes the text form of a compaction outcome.
func (o CompactOutcome) JSONSchema() *jsonschema.Schema {
	return stringEnumSchema(CompactDone.String(), CompactShort.String(), CompactFailed.String())
}

// JSONSchemaExtend leaves at out of the required fields: a tool call writes it only when it is set, as its omitzero tag says.
func (ToolCall) JSONSchemaExtend(schema *jsonschema.Schema) {
	schema.Required = slices.DeleteFunc(schema.Required, func(name string) bool { return name == "at" })
}

// JSONSchemaExtend leaves Refresh out of the required fields: a binding writes it only when it is set, as its omitzero tag says.
func (UIBinding) JSONSchemaExtend(schema *jsonschema.Schema) {
	schema.Required = slices.DeleteFunc(schema.Required, func(name string) bool { return name == "refresh" })
}

// JSONSchemaExtend leaves PullRequest and Issue out of the required fields: a session writes them only when it has them, as their omitzero tags say.
func (SessionInfo) JSONSchemaExtend(schema *jsonschema.Schema) {
	schema.Required = slices.DeleteFunc(schema.Required, func(name string) bool { return name == "PullRequest" || name == "Issue" })
}

// JSONSchemaExtend adds the checks of a pull request, which the wire carries in text form and omits while unknown.
func (SessionPullRequest) JSONSchemaExtend(schema *jsonschema.Schema) {
	names := make([]string, 0, len(checksStates()))
	for _, state := range checksStates() {
		if state != ChecksUnknown {
			names = append(names, state.String())
		}
	}
	schema.Properties.Set("Checks", stringEnumSchema(names...))
}

// JSONSchemaExtend requires the protocol version of an approval request: the Go encoder omits it only when unset, and the approval socket always sets it.
func (ApprovalRequest) JSONSchemaExtend(schema *jsonschema.Schema) {
	schema.Required = append(schema.Required, "protocol")
}

// JSONSchemaExtend requires the protocol version of an approval answer: the Go encoder omits it only when unset, and the approval socket always sets it.
func (ApprovalAnswer) JSONSchemaExtend(schema *jsonschema.Schema) {
	schema.Required = append(schema.Required, "protocol")
}

// JSONSchema describes one notice argument, as Arg.MarshalJSON writes it.
func (a Arg) JSONSchema() *jsonschema.Schema {
	return namedProperties(
		field("name", &jsonschema.Schema{Type: "string", MaxLength: uint64Pointer(maxNoticeSchemaNameChars), Description: "At most 256 bytes of UTF-8. A JSON Schema validator counts characters, so only the Go code enforces the byte limit."}),
		field("kind", integerRange("1", maxNoticeSchemaKind)),
		field("value", &jsonschema.Schema{}),
	)
}

// JSONSchema describes a notice, as Notice.MarshalJSON writes it.
func (n Notice) JSONSchema() *jsonschema.Schema {
	args := &jsonschema.Schema{Type: "array", MaxItems: uint64Pointer(maxNoticeSchemaArgs), Items: Arg{}.JSONSchema()}
	return namedProperties(
		field("code", integerRange("0", maxNoticeSchemaCode)),
		optionalField("args", args),
	)
}

func uint64Pointer(value uint64) *uint64 {
	return &value
}
