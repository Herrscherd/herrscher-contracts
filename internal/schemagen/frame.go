package schemagen

import (
	"errors"
	"fmt"

	"github.com/invopop/jsonschema"
	orderedmap "github.com/wk8/go-ordered-map/v2"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

const (
	typeString    = "string"
	typeInteger   = "integer"
	typeArray     = "array"
	jsonMedia     = "application/json"
	jsonStart     = "^\\s*\\{"
	valueField    = "value"
	typeField     = "t"
	textField     = "text"
	protocolField = "protocol"
	decimalExpr   = "^[0-9]+$"
	payloadField  = "queue"
	opField       = "op"
)

var (
	errNoEventFrame   = errors.New("protocol schema has no EventFrame definition")
	errNoValueRule    = errors.New("event type has no value rule")
	errUnknownRuleFor = errors.New("value rule names no event type")
)

func jsonValue(definition string) *jsonschema.Schema {
	return &jsonschema.Schema{
		Type:             typeString,
		Pattern:          jsonStart,
		ContentMediaType: jsonMedia,
		ContentSchema:    &jsonschema.Schema{Ref: "#/$defs/" + definition},
	}
}

func decimalValue() *jsonschema.Schema {
	return &jsonschema.Schema{Type: typeString, Pattern: decimalExpr}
}

func nonEmptyText() *jsonschema.Schema {
	return &jsonschema.Schema{Type: typeString, MinLength: uint64Pointer(1)}
}

func enumSchema[T ~string](values []T) *jsonschema.Schema {
	enum := make([]any, 0, len(values))
	for _, value := range values {
		enum = append(enum, string(value))
	}
	return &jsonschema.Schema{Type: typeString, Enum: enum}
}

func stringsSchema(values []string) *jsonschema.Schema {
	enum := make([]any, 0, len(values))
	for _, value := range values {
		enum = append(enum, value)
	}
	return &jsonschema.Schema{Type: typeString, Enum: enum}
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
		protocol.EventClosed:            stringsSchema([]string{protocol.ClosedRenamed}),
		protocol.EventNotice:            nil,
		protocol.EventProject:           nil,
		protocol.EventBackendNotice:     decimalValue(),
		protocol.EventInput:             nil,
		protocol.EventHuman:             nil,
		protocol.EventPaused:            nil,
		protocol.EventInterrupt:         nil,
		protocol.EventPick:              nil,
		protocol.EventLanguage:          nil,
		protocol.EventMenu:              jsonValue("MenuPayload"),
		protocol.EventApproval:          approvalID,
		protocol.EventApprovalRisk:      approvalID,
		protocol.EventApprovalSubject:   approvalID,
		protocol.EventApprovalAnswered:  approvalID,
		protocol.EventCompactionStarted: enumSchema(triggerNames()),
		protocol.EventCompactionDone:    jsonValue("CompactionDone"),
		protocol.EventCompactionFailed:  jsonValue("CompactionFailure"),
		protocol.EventOutboundFiles:     jsonValue("OutboundFrame"),
		protocol.EventGap:               stringsSchema([]string{protocol.GapExpired, protocol.GapDropped}),
		protocol.EventCaughtUp:          stringsSchema([]string{protocol.CaughtUpIdle, protocol.CaughtUpRunning, protocol.CaughtUpEmpty}),
		protocol.EventError:             enumSchema(protocol.EventErrorCodes()),
		protocol.EventQueue:             nonEmptyText(),
	}
}

func payloadRules() map[string]*jsonschema.Schema {
	props := jsonschema.NewProperties()
	props.Set(opField, enumSchema(contracts.QueueOps()))
	return map[string]*jsonschema.Schema{
		protocol.EventQueue: {Type: "object", Properties: props},
	}
}

func triggerNames() []string {
	triggers := contracts.CompactTriggers()
	names := make([]string, 0, len(triggers))
	for _, trigger := range triggers {
		names = append(names, trigger.String())
	}
	return names
}

func singleProperty(name string, schema *jsonschema.Schema) *orderedmap.OrderedMap[string, *jsonschema.Schema] {
	props := jsonschema.NewProperties()
	props.Set(name, schema)
	return props
}

func textRules() map[string]*jsonschema.Schema {
	return map[string]*jsonschema.Schema{
		protocol.EventApprovalAnswered: stringsSchema(protocol.ApprovalOutcomes()),
		protocol.EventApprovalRisk:     stringsSchema(protocol.ApprovalRisks()),
	}
}

func refineFrame(defs jsonschema.Definitions) error {
	frame, ok := defs["EventFrame"]
	if !ok {
		return errNoEventFrame
	}
	rules := valueRules()
	if err := checkRules(rules); err != nil {
		return err
	}
	payloads := payloadRules()
	frame.Properties.Set(typeField, stringsSchema(protocol.EventTypes()))
	frame.Properties.Set(protocolField, &jsonschema.Schema{Type: typeInteger, Const: protocol.Version})
	texts := textRules()
	var branches []*jsonschema.Schema
	for _, eventType := range protocol.EventTypes() {
		props := jsonschema.NewProperties()
		then := &jsonschema.Schema{Properties: props}
		if rule := rules[eventType]; rule != nil {
			props.Set(valueField, rule)
		}
		if rule := texts[eventType]; rule != nil {
			props.Set(textField, rule)
			then.Required = []string{textField}
		}
		if rule := payloads[eventType]; rule != nil {
			props.Set(payloadField, rule)
			then.Required = append(then.Required, valueField, payloadField)
		}
		if props.Len() == 0 {
			continue
		}
		branches = append(branches, &jsonschema.Schema{
			If:   &jsonschema.Schema{Properties: singleProperty(typeField, stringsSchema([]string{eventType})), Required: []string{typeField}},
			Then: then,
		})
	}
	frame.AllOf = branches
	return nil
}

func checkRules(rules map[string]*jsonschema.Schema) error {
	known := protocol.EventTypes()
	for _, eventType := range known {
		if _, ok := rules[eventType]; !ok {
			return fmt.Errorf("%w: %s", errNoValueRule, eventType)
		}
	}
	for eventType := range rules {
		if !containsString(known, eventType) {
			return fmt.Errorf("%w: %s", errUnknownRuleFor, eventType)
		}
	}
	return nil
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
