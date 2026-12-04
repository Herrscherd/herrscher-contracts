package schemagen

import (
	"fmt"

	"github.com/invopop/jsonschema"
	orderedmap "github.com/wk8/go-ordered-map/v2"

	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func jsonValue(definition string) *jsonschema.Schema {
	return &jsonschema.Schema{
		Type:             "string",
		Pattern:          "^\\s*\\{",
		ContentMediaType: "application/json",
		ContentSchema:    &jsonschema.Schema{Ref: "#/$defs/" + definition},
	}
}

func decimalValue() *jsonschema.Schema {
	return &jsonschema.Schema{Type: "string", Pattern: "^[0-9]+$"}
}

func nonEmptyText() *jsonschema.Schema {
	return &jsonschema.Schema{Type: "string", MinLength: uint64Ptr(1)}
}

func valueRules() map[string]*jsonschema.Schema {
	approvalID := nonEmptyText()
	return map[string]*jsonschema.Schema{
		protocol.EventChunk:             nil,
		protocol.EventThinking:          nil,
		protocol.EventStatus:            nil,
		protocol.EventToolDone:          nil,
		protocol.EventTodos:             nil,
		protocol.EventSubagent:          nil,
		protocol.EventReset:             nil,
		protocol.EventReply:             nil,
		protocol.EventAbandoned:         nil,
		protocol.EventClosed:            stringEnum(protocol.ClosedRenamed),
		protocol.EventNotice:            nil,
		protocol.EventBackendNotice:     decimalValue(),
		protocol.EventInput:             nil,
		protocol.EventHuman:             nil,
		protocol.EventPaused:            nil,
		protocol.EventInterrupt:         nil,
		protocol.EventPick:              nil,
		protocol.EventLanguage:          nil,
		protocol.EventMenu:              nil,
		protocol.EventApproval:          approvalID,
		protocol.EventApprovalRisk:      approvalID,
		protocol.EventApprovalSubject:   approvalID,
		protocol.EventApprovalAsk:       jsonValue("ApprovalRequest"),
		protocol.EventApprovalAnswer:    approvalID,
		protocol.EventCompactNow:        nil,
		protocol.EventCompactionStarted: stringEnum(triggerNames()...),
		protocol.EventCompactionDone:    jsonValue("CompactionDone"),
		protocol.EventCompactionFailed:  jsonValue("CompactionFailure"),
		protocol.EventOutboundFiles:     nil,
		protocol.EventGap:               stringEnum(protocol.GapExpired, protocol.GapDropped),
		protocol.EventCaughtUp:          stringEnum(protocol.CaughtUpIdle, protocol.CaughtUpRunning, protocol.CaughtUpEmpty),
	}
}

func refineFrame(defs jsonschema.Definitions) error {
	frame, ok := defs["EventFrame"]
	if !ok {
		return fmt.Errorf("protocol schema has no EventFrame definition")
	}
	rules := valueRules()
	if err := checkRules(rules); err != nil {
		return err
	}
	frame.Properties.Set("t", stringEnum(protocol.EventTypes...))
	var branches []*jsonschema.Schema
	for _, eventType := range protocol.EventTypes {
		rule := rules[eventType]
		if rule == nil {
			continue
		}
		branches = append(branches, &jsonschema.Schema{
			If:   &jsonschema.Schema{Properties: singleProperty("t", stringEnum(eventType)), Required: []string{"t"}},
			Then: &jsonschema.Schema{Properties: singleProperty("value", rule)},
		})
	}
	frame.AllOf = branches
	return nil
}

func checkRules(rules map[string]*jsonschema.Schema) error {
	for _, eventType := range protocol.EventTypes {
		if _, ok := rules[eventType]; !ok {
			return fmt.Errorf("event type %q has no value rule", eventType)
		}
	}
	if len(rules) != len(protocol.EventTypes) {
		return fmt.Errorf("value rules name %d event types, protocol lists %d", len(rules), len(protocol.EventTypes))
	}
	return nil
}

func singleProperty(name string, schema *jsonschema.Schema) *orderedmap.OrderedMap[string, *jsonschema.Schema] {
	props := jsonschema.NewProperties()
	props.Set(name, schema)
	return props
}

func refineRequest(defs jsonschema.Definitions) {
	request := defs["CommandRequest"]
	request.Properties.Set("argv", &jsonschema.Schema{Type: "array", MinItems: uint64Ptr(1), Items: &jsonschema.Schema{Type: "string"}})
}

func refineResponse(defs jsonschema.Definitions) {
	response := defs["CommandResponse"]
	response.Properties.Set("protocol", &jsonschema.Schema{Type: "integer", Const: protocol.Version})
}
