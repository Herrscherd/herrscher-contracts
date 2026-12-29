package ui

import (
	"slices"

	"github.com/invopop/jsonschema"

	"github.com/Herrscherd/herrscher-contracts/internal/textschema"
)

// JSONSchema describes the editor names a plugin may declare.
func (e EditorName) JSONSchema() *jsonschema.Schema {
	names := EditorNames()
	values := make([]string, 0, len(names))
	for _, name := range names {
		values = append(values, string(name))
	}
	return textschema.Enum(values...)
}

// JSONSchemaExtend leaves Refresh out of the required fields: a binding writes it only when it is set, as its omitzero tag says.
func (Binding) JSONSchemaExtend(schema *jsonschema.Schema) {
	schema.Required = slices.DeleteFunc(schema.Required, func(name string) bool { return name == "refresh" })
}
