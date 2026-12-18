package schemagen

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/invopop/jsonschema"
)

type customSchema interface {
	JSONSchema() *jsonschema.Schema
}

var deliberatelyRequired = map[string][]string{
	approvalRequestDef: {"protocol"},
	approvalAnswerDef:  {"protocol"},
}

func TestOmittableFieldsAreNotRequired(t *testing.T) {
	schema, err := Build()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	seen := make(map[reflect.Type]bool)
	for _, msg := range append(messages(), auxiliary()...) {
		checkOmittableFields(t, schema.Definitions, reflect.TypeOf(msg.value), seen)
	}
}

func checkOmittableFields(t *testing.T, defs jsonschema.Definitions, typ reflect.Type, seen map[reflect.Type]bool) {
	t.Helper()
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Map {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct || seen[typ] || reflect.PointerTo(typ).Implements(reflect.TypeFor[customSchema]()) {
		return
	}
	seen[typ] = true
	def := defs[typ.Name()]
	if def == nil {
		if !reflect.PointerTo(typ).Implements(reflect.TypeFor[json.Marshaler]()) {
			t.Errorf("%s has no definition in the schema", typ.Name())
		}
		return
	}
	checkFields(t, defs, def, typ, seen)
}

func checkFields(t *testing.T, defs jsonschema.Definitions, def *jsonschema.Schema, typ reflect.Type, seen map[reflect.Type]bool) {
	t.Helper()
	for i := range typ.NumField() {
		field := typ.Field(i)
		name, omittable, inlined := wireName(field)
		if !field.IsExported() && !inlined {
			continue
		}
		if inlined {
			embedded := field.Type
			if embedded.Kind() == reflect.Pointer {
				embedded = embedded.Elem()
			}
			if embedded.Kind() == reflect.Struct {
				checkFields(t, defs, def, embedded, seen)
			}
			continue
		}
		if omittable && slices.Contains(def.Required, name) && !slices.Contains(deliberatelyRequired[typ.Name()], name) {
			t.Errorf("%s.%s is omitted when empty in Go but required by the schema", typ.Name(), name)
		}
		checkOmittableFields(t, defs, field.Type, seen)
	}
}

func wireName(field reflect.StructField) (name string, omittable bool, inlined bool) {
	tag := field.Tag.Get("json")
	if tag == "-" {
		return "", false, false
	}
	name, options, _ := strings.Cut(tag, ",")
	if name == "" && field.Anonymous {
		return "", false, true
	}
	if name == "" {
		name = field.Name
	}
	tagOptions := strings.Split(options, ",")
	omittable = slices.Contains(tagOptions, "omitempty") || slices.Contains(tagOptions, "omitzero")
	return name, omittable, false
}
