package schemagen

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/invopop/jsonschema"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

const ID = "https://github.com/Herrscherd/herrscher-contracts/schema/protocol.schema.json"

type message struct {
	Name      string
	Direction string
	typ       reflect.Type
}

var auxiliary = []reflect.Type{
	reflect.TypeFor[protocol.CompactionDone](),
	reflect.TypeFor[protocol.CompactionFailure](),
}

var messages = []message{
	{Name: "CommandRequest", Direction: "client to daemon, command socket, one line", typ: reflect.TypeFor[protocol.CommandRequest]()},
	{Name: "CommandResponse", Direction: "daemon to client, command socket, one line", typ: reflect.TypeFor[protocol.CommandResponse]()},
	{Name: "EventCursor", Direction: "client to daemon, events socket, optional first line", typ: reflect.TypeFor[protocol.EventCursor]()},
	{Name: "EventFrame", Direction: "daemon to client, events socket, one line per event", typ: reflect.TypeFor[protocol.EventFrame]()},
	{Name: "ApprovalRequest", Direction: "client to daemon, approval socket", typ: reflect.TypeFor[contracts.ApprovalRequest]()},
	{Name: "ApprovalAnswer", Direction: "daemon to client, approval socket", typ: reflect.TypeFor[contracts.ApprovalAnswer]()},
}

func Build() (*jsonschema.Schema, error) {
	reflector := &jsonschema.Reflector{Mapper: mapType}
	defs := jsonschema.Definitions{}
	names := make([]string, 0, len(messages))
	for _, msg := range messages {
		reflected := reflector.ReflectFromType(msg.typ)
		for name, def := range reflected.Definitions {
			defs[name] = def
		}
		names = append(names, msg.Name)
	}
	for _, typ := range auxiliary {
		for name, def := range reflector.ReflectFromType(typ).Definitions {
			defs[name] = def
		}
	}
	for name, def := range manualDefinitions() {
		defs[name] = def
	}
	if err := refineFrame(defs); err != nil {
		return nil, err
	}
	refineRequest(defs)
	refineResponse(defs)
	messageList := make([]map[string]string, 0, len(messages))
	for _, msg := range messages {
		messageList = append(messageList, map[string]string{"name": msg.Name, "direction": msg.Direction})
	}
	return &jsonschema.Schema{
		Version:     jsonschema.Version,
		ID:          ID,
		Title:       "herrscher protocol",
		Definitions: defs,
		Extras: map[string]any{
			"x-protocol-version": protocol.Version,
			"x-messages":         messageList,
		},
	}, nil
}

func Marshal() ([]byte, error) {
	schema, err := Build()
	if err != nil {
		return nil, err
	}
	out, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode protocol schema: %w", err)
	}
	return append(out, '\n'), nil
}

func mapType(t reflect.Type) *jsonschema.Schema {
	switch t {
	case reflect.TypeFor[contracts.TurnOutcome]():
		return stringEnum("failed", "interrupted")
	case reflect.TypeFor[contracts.ApprovalDecision]():
		return stringEnum(string(contracts.DecisionAllow), string(contracts.DecisionDeny))
	case reflect.TypeFor[contracts.ApprovalRefusal](), reflect.TypeFor[contracts.CompactOutcome]():
		return nil
	case reflect.TypeFor[contracts.CompactTrigger]():
		return stringEnum(triggerNames()...)
	case reflect.TypeFor[protocol.ErrorCode]():
		return stringEnum(string(protocol.ErrorMalformedRequest), string(protocol.ErrorCommandFailed))
	case reflect.TypeFor[contracts.Notice](), reflect.TypeFor[contracts.ApprovalAnswer]():
		return &jsonschema.Schema{Ref: "#/$defs/" + t.Name()}
	case reflect.TypeFor[contracts.ToolCall]():
		return &jsonschema.Schema{Ref: "#/$defs/ToolCall"}
	}
	return nil
}

func triggerNames() []string {
	triggers := contracts.CompactTriggers()
	names := make([]string, 0, len(triggers))
	for _, trigger := range triggers {
		names = append(names, trigger.String())
	}
	return names
}

func stringEnum(values ...string) *jsonschema.Schema {
	enum := make([]any, 0, len(values))
	for _, value := range values {
		enum = append(enum, value)
	}
	return &jsonschema.Schema{Type: "string", Enum: enum}
}

func manualDefinitions() jsonschema.Definitions {
	return jsonschema.Definitions{
		"Notice": objectSchema([]string{"code"},
			property("code", &jsonschema.Schema{Type: "integer", Minimum: "0", Maximum: "65535"}),
			property("args", &jsonschema.Schema{Type: "array", MaxItems: uint64Ptr(16), Items: &jsonschema.Schema{Ref: "#/$defs/NoticeArg"}}),
		),
		"NoticeArg": objectSchema([]string{"name", "kind", "value"},
			property("name", &jsonschema.Schema{Type: "string"}),
			property("kind", &jsonschema.Schema{Type: "integer", Minimum: "0", Maximum: "255"}),
			property("value", &jsonschema.Schema{}),
		),
		"ToolCall": objectSchema([]string{"id", "tool", "state"},
			property("id", &jsonschema.Schema{Type: "string", MinLength: uint64Ptr(1)}),
			property("tool", &jsonschema.Schema{Type: "string", MinLength: uint64Ptr(1)}),
			property("detail", &jsonschema.Schema{Type: "string"}),
			property("state", stringEnum("started", "succeeded", "failed")),
			property("at", &jsonschema.Schema{Type: "string", Format: "date-time"}),
			property("error", &jsonschema.Schema{Type: "string"}),
			property("output_bytes", &jsonschema.Schema{Type: "integer", Minimum: "0"}),
		),
		"ApprovalAnswer": objectSchema([]string{"ID", "Decision", "Reason"},
			property("ID", &jsonschema.Schema{Type: "string"}),
			property("Decision", &jsonschema.Schema{Ref: "#/$defs/ApprovalDecision"}),
			property("Reason", &jsonschema.Schema{Type: "string"}),
			property("Refusal", &jsonschema.Schema{Type: "string"}),
		),
		"ApprovalDecision": stringEnum(string(contracts.DecisionAllow), string(contracts.DecisionDeny)),
	}
}

func objectSchema(required []string, properties ...propertyEntry) *jsonschema.Schema {
	props := jsonschema.NewProperties()
	for _, entry := range properties {
		props.Set(entry.name, entry.schema)
	}
	return &jsonschema.Schema{Type: "object", Required: required, Properties: props, AdditionalProperties: jsonschema.FalseSchema}
}

type propertyEntry struct {
	name   string
	schema *jsonschema.Schema
}

func property(name string, schema *jsonschema.Schema) propertyEntry {
	return propertyEntry{name: name, schema: schema}
}

func uint64Ptr(v uint64) *uint64 {
	return &v
}
