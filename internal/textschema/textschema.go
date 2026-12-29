// Package textschema describes a closed set of texts in JSON Schema.
package textschema

import "github.com/invopop/jsonschema"

// Enum describes a string that is one of values.
func Enum(values ...string) *jsonschema.Schema {
	enum := make([]any, 0, len(values))
	for _, value := range values {
		enum = append(enum, value)
	}
	return &jsonschema.Schema{Type: "string", Enum: enum}
}
