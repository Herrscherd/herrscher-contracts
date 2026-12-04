// Package schemagen builds the JSON Schema of the herrscher protocol from the Go types of package protocol and of contracts.
package schemagen

import (
	"encoding/json"
	"fmt"

	"github.com/invopop/jsonschema"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

// SchemaID is the identifier of the protocol schema.
const SchemaID = "https://github.com/Herrscherd/herrscher-contracts/schema/protocol.schema.json"

const (
	schemaTitle   = "herrscher protocol"
	versionExtra  = "x-protocol-version"
	messagesExtra = "x-messages"
)

type message struct {
	name      string
	direction string
	value     any
}

func messages() []message {
	return []message{
		{name: "CommandRequest", direction: "client to daemon, command socket, one line", value: protocol.CommandRequest{}},
		{name: "CommandResponse", direction: "daemon to client, command socket, one line", value: protocol.CommandResponse{}},
		{name: "SessionList", direction: "daemon to client, the ok field of a command given session list --json", value: protocol.SessionList{}},
		{name: "EventCursor", direction: "client to daemon, events socket, optional first line", value: protocol.EventCursor{}},
		{name: "EventFrame", direction: "daemon to client, events socket, one line per event", value: protocol.EventFrame{}},
		{name: "ApprovalRequest", direction: "client to daemon, approval socket", value: contracts.ApprovalRequest{}},
		{name: "ApprovalAnswer", direction: "daemon to client, approval socket", value: contracts.ApprovalAnswer{}},
	}
}

func auxiliary() []message {
	return []message{
		{name: "CompactionDone", value: protocol.CompactionDone{}},
		{name: "CompactionFailure", value: protocol.CompactionFailure{}},
		{name: "OutboundFrame", value: protocol.OutboundFrame{}},
		{name: "MenuPayload", value: protocol.MenuPayload{}},
	}
}

// Build returns the protocol schema, generated from the types of package protocol and of contracts.
func Build() (*jsonschema.Schema, error) {
	reflector := &jsonschema.Reflector{}
	defs := jsonschema.Definitions{}
	for _, msg := range append(messages(), auxiliary()...) {
		addDefinition(defs, reflector, msg)
	}
	if err := refineFrame(defs); err != nil {
		return nil, err
	}
	refineRequest(defs)
	refineResponse(defs)
	refineCompactionFailure(defs)
	refineCursor(defs)
	refineApproval(defs)
	return &jsonschema.Schema{
		Version:     jsonschema.Version,
		ID:          SchemaID,
		Title:       schemaTitle,
		Definitions: defs,
		Extras: map[string]any{
			versionExtra:  protocol.Version,
			messagesExtra: messageList(),
		},
	}, nil
}

func addDefinition(defs jsonschema.Definitions, reflector *jsonschema.Reflector, msg message) {
	root := reflector.Reflect(msg.value)
	for name, def := range root.Definitions {
		defs[name] = def
	}
	if root.Ref == "" {
		root.Definitions = nil
		defs[msg.name] = root
	}
}

func messageList() []map[string]string {
	list := make([]map[string]string, 0, len(messages()))
	for _, msg := range messages() {
		list = append(list, map[string]string{"name": msg.name, "direction": msg.direction})
	}
	return list
}

// Marshal returns the protocol schema as the indented JSON file that is committed.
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

func refineRequest(defs jsonschema.Definitions) {
	request := defs["CommandRequest"]
	request.Properties.Set("argv", &jsonschema.Schema{Type: typeArray, MinItems: uint64Pointer(1), Items: &jsonschema.Schema{Type: typeString}})
}

func refineResponse(defs jsonschema.Definitions) {
	response := defs["CommandResponse"]
	response.Properties.Set("protocol", &jsonschema.Schema{Type: typeInteger, Const: protocol.Version})
	response.Properties.Set("code", enumSchema(protocol.CommandErrorCodes()))
}

func refineCursor(defs jsonschema.Definitions) {
	cursor := defs["EventCursor"]
	cursor.Properties.Set("session", nonEmptyText())
}

func refineCompactionFailure(defs jsonschema.Definitions) {
	failure := defs["CompactionFailure"]
	failure.Properties.Set("reason", stringsSchema(protocol.CompactReasons()))
}

func refineApproval(defs jsonschema.Definitions) {
	for _, name := range []string{"ApprovalRequest", "ApprovalAnswer"} {
		defs[name].Properties.Set(protocolField, &jsonschema.Schema{Type: typeInteger, Const: protocol.Version})
	}
}

func uint64Pointer(value uint64) *uint64 {
	return &value
}
