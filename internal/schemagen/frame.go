package schemagen

import (
	"errors"
	"fmt"
	"slices"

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

func valueRules() map[contracts.EventType]*jsonschema.Schema {
	approvalID := nonEmptyText()
	return map[contracts.EventType]*jsonschema.Schema{
		contracts.EventChunk:             nil,
		contracts.EventThinking:          nil,
		contracts.EventStatus:            nil,
		contracts.EventToolDone:          nil,
		contracts.EventTodos:             nil,
		contracts.EventSubagent:          nil,
		contracts.EventReset:             nil,
		contracts.EventReply:             nil,
		contracts.EventAbandoned:         nil,
		contracts.EventClosed:            enumSchema([]contracts.ClosedReason{contracts.ClosedRenamed}),
		contracts.EventNotice:            nil,
		contracts.EventProject:           nil,
		contracts.EventBackendNotice:     decimalValue(),
		contracts.EventInput:             nil,
		contracts.EventHuman:             nil,
		contracts.EventPaused:            nil,
		contracts.EventInterrupt:         nil,
		contracts.EventPick:              nil,
		contracts.EventLanguage:          nil,
		contracts.EventMenu:              jsonValue("MenuPayload"),
		contracts.EventApproval:          approvalID,
		contracts.EventApprovalRisk:      approvalID,
		contracts.EventApprovalSubject:   approvalID,
		contracts.EventApprovalAnswered:  approvalID,
		contracts.EventCompactionStarted: enumSchema(triggerNames()),
		contracts.EventCompactionDone:    jsonValue("CompactionDone"),
		contracts.EventCompactionFailed:  jsonValue("CompactionFailure"),
		contracts.EventOutboundFiles:     jsonValue("OutboundFrame"),
		contracts.EventGap:               enumSchema([]contracts.GapReason{contracts.GapExpired, contracts.GapDropped}),
		contracts.EventCaughtUp:          enumSchema([]contracts.CaughtUpState{contracts.CaughtUpIdle, contracts.CaughtUpRunning, contracts.CaughtUpEmpty}),
		contracts.EventError:             enumSchema(contracts.EventErrorCodes()),
		contracts.EventQueue:             nonEmptyText(),
		contracts.EventCompactNow:        nil,
		contracts.EventCompact:           nil,
		contracts.EventCompactProgress:   nil,
		contracts.EventCompactResult:     nil,
		contracts.EventTurnFiles:         nil,
		contracts.EventCompactError:      nil,
		contracts.EventHistoryRead:       nil,
		contracts.EventHistory:           nil,
		contracts.EventHistoryPrune:      nil,
		contracts.EventHistoryPruned:     nil,
		contracts.EventHistoryError:      nil,
		contracts.EventApprovalAsk:       nil,
		contracts.EventApprovalAnswer:    nil,
		contracts.EventContextProbe:      nil,
		contracts.EventContextSizes:      nil,
	}
}

func payloadRule(eventType contracts.EventType) *jsonschema.Schema {
	if eventType != contracts.EventQueue {
		return nil
	}
	props := jsonschema.NewProperties()
	props.Set(opField, enumSchema(contracts.QueueOps()))
	return &jsonschema.Schema{Type: "object", Properties: props}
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

func textRule(eventType contracts.EventType) *jsonschema.Schema {
	if eventType == contracts.EventApprovalAnswered {
		return enumSchema(contracts.ApprovalOutcomes())
	}
	if eventType == contracts.EventApprovalRisk {
		return enumSchema(contracts.ApprovalRisks())
	}
	return nil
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
	frame.Properties.Set(typeField, enumSchema(contracts.EventTypes()))
	frame.Properties.Set(protocolField, &jsonschema.Schema{Type: typeInteger, Const: protocol.Version})
	var branches []*jsonschema.Schema
	for _, eventType := range contracts.EventTypes() {
		props := jsonschema.NewProperties()
		then := &jsonschema.Schema{Properties: props}
		if rule := rules[eventType]; rule != nil {
			props.Set(valueField, rule)
		}
		if rule := textRule(eventType); rule != nil {
			props.Set(textField, rule)
			then.Required = []string{textField}
		}
		if rule := payloadRule(eventType); rule != nil {
			props.Set(payloadField, rule)
			then.Required = append(then.Required, valueField, payloadField)
		}
		if props.Len() == 0 {
			continue
		}
		branches = append(branches, &jsonschema.Schema{
			If:   &jsonschema.Schema{Properties: singleProperty(typeField, enumSchema([]contracts.EventType{eventType})), Required: []string{typeField}},
			Then: then,
		})
	}
	frame.AllOf = branches
	return nil
}

func checkRules(rules map[contracts.EventType]*jsonschema.Schema) error {
	known := slices.Concat(contracts.EventTypes(), contracts.BridgeEventTypes())
	for _, eventType := range known {
		if _, ok := rules[eventType]; !ok {
			return fmt.Errorf("%w: %s", errNoValueRule, eventType)
		}
	}
	for eventType := range rules {
		if !slices.Contains(known, eventType) {
			return fmt.Errorf("%w: %s", errUnknownRuleFor, eventType)
		}
	}
	return nil
}
