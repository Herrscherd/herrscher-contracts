package protocol_test

import (
	"fmt"
	"strings"
	"testing"

	invopop "github.com/invopop/jsonschema"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/internal/schemagen"
	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func TestZeroValuesOfEveryOutputMessageHaveTheFieldsTheSchemaRequires(t *testing.T) {
	schema, err := schemagen.Build()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	samples := []struct {
		name       string
		definition string
		value      any
	}{
		{"SessionList (nil)", "SessionList", protocol.SessionList(nil)},
		{"SessionList (one zero session)", "SessionList", protocol.SessionList{protocol.SessionRow{}}},
		{"CommandResponse", "CommandResponse", protocol.CommandResponse{}},
		{"MenuPayload", "MenuPayload", contracts.MenuPayload{}},
		{"Notice (no argument)", "Notice", contracts.Notice{Code: contracts.CodeTurnInterrupted}},
		{"CompactionDone (no notice)", "CompactionDone", contracts.CompactionDone{Trigger: contracts.TriggerManual}},
		{"CompactionFailure (no notice, no reason)", "CompactionFailure", contracts.CompactionFailure{Trigger: contracts.TriggerManual}},
		{"OutboundFrame", "OutboundFrame", contracts.OutboundFrame{}},
		{"ApprovalAnswer (denied, versioned)", "ApprovalAnswer", contracts.ApprovalAnswer{Decision: contracts.DecisionDeny, Protocol: protocol.Version}},
	}
	for _, sample := range samples {
		var problems []string
		checkZeroInstance(schema.Definitions, schema.Definitions[sample.definition], wireValue(t, sample.value), sample.name, &problems)
		if len(problems) != 0 {
			t.Errorf("%s does not match its schema:\n  %s", sample.name, strings.Join(problems, "\n  "))
		}
	}
}

func checkZeroInstance(defs invopop.Definitions, schema *invopop.Schema, instance any, path string, problems *[]string) {
	if schema == nil {
		return
	}
	if schema.Ref != "" {
		checkZeroInstance(defs, defs[strings.TrimPrefix(schema.Ref, "#/$defs/")], instance, path, problems)
		return
	}
	if schema.Type == "array" {
		items, isArray := instance.([]any)
		if !isArray {
			*problems = append(*problems, fmt.Sprintf("%s: the schema wants an array, the wire carries %v", path, instance))
			return
		}
		for index, item := range items {
			checkZeroInstance(defs, schema.Items, item, fmt.Sprintf("%s/%d", path, index), problems)
		}
		return
	}
	object, isObject := instance.(map[string]any)
	if !isObject {
		return
	}
	for _, name := range schema.Required {
		if _, present := object[name]; !present {
			*problems = append(*problems, fmt.Sprintf("%s: required property %s is not encoded", path, name))
		}
	}
	for name, value := range object {
		if property, found := schema.Properties.Get(name); found {
			checkZeroInstance(defs, property, value, path+"/"+name, problems)
		}
	}
}
