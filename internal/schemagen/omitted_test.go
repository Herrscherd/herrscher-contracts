package schemagen

import (
	"errors"
	"fmt"
	"go/ast"
	"slices"
	"strings"
	"testing"

	"github.com/invopop/jsonschema"
)

func TestOmittableFieldsAreNotRequired(t *testing.T) {
	schema, err := Build()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	source := readSourceTypes(t, repoPackages(t, "../..", "../../protocol", "../../ui")...)
	var declarations []string
	for _, msg := range append(messages(), auxiliary()...) {
		declaration := fmt.Sprintf("%T", msg.value)
		if defName(declaration) != msg.name {
			t.Errorf("%s is described by %s, which has another name", msg.name, declaration)
			continue
		}
		declarations = append(declarations, declaration)
	}
	if err = omissionErrors(schema.Definitions, source, declarations); err != nil {
		t.Error(err)
	}
}

type omissionChecker struct {
	defs   jsonschema.Definitions
	source sourceTypes
	seen   map[string]bool
}

func newOmissionChecker(defs jsonschema.Definitions, source sourceTypes) *omissionChecker {
	return &omissionChecker{defs: defs, source: source, seen: make(map[string]bool)}
}

func omissionErrors(defs jsonschema.Definitions, source sourceTypes, declarations []string) error {
	checker := newOmissionChecker(defs, source)
	var errs []error
	for _, declaration := range declarations {
		expr, declared := source.types[declaration]
		if !declared {
			errs = append(errs, fmt.Errorf("%s is not a type in the scanned packages", declaration))
			continue
		}
		errs = append(errs, checker.checkDeclarationAndType(declaration, expr))
	}
	return errors.Join(errs...)
}

func defName(declaration string) string {
	clause, _, _ := strings.Cut(declaration, ".")
	return schemaName(definitionName(clause, bareName(declaration)))
}

func (checker *omissionChecker) checkDeclarationAndType(declaration string, expr ast.Expr) error {
	declarationErr := checker.checkDeclaration(declaration)
	if checker.isUnresolvedQualifier(declaration, expr) {
		return declarationErr
	}
	return errors.Join(declarationErr, checker.checkFieldType(declaration, expr))
}

func (checker *omissionChecker) isUnresolvedQualifier(declaration string, expr ast.Expr) bool {
	selector, isSelector := expr.(*ast.SelectorExpr)
	if !isSelector {
		return false
	}
	_, err := checker.source.qualifiedDeclaration(declaration, selector)
	return err != nil
}

func (checker *omissionChecker) checkDeclaration(declaration string) error {
	if checker.seen[declaration] {
		return nil
	}
	checker.seen[declaration] = true
	expr, declared := checker.source.types[declaration]
	if !declared {
		return nil
	}
	name := defName(declaration)
	def := checker.defs[name]
	structType, isStruct := expr.(*ast.StructType)
	switch {
	case checker.source.custom[declaration]:
		return checker.checkHandWritten(declaration)
	case !isStruct:
		if err := checker.checkForeignAlias(declaration, expr); err != nil {
			return err
		}
		return notAnObject(name, def)
	case def == nil:
		if checker.source.marshalers[declaration] {
			return nil
		}
		return fmt.Errorf("%s has no definition in the schema", name)
	default:
		return checker.checkFields(schemaScope{owner: declaration, definition: name, def: def}, structType)
	}
}

func (checker *omissionChecker) checkForeignAlias(declaration string, expr ast.Expr) error {
	selector, isSelector := expr.(*ast.SelectorExpr)
	if !isSelector {
		return nil
	}
	_, err := checker.source.qualifiedDeclaration(declaration, selector)
	if errors.Is(err, errOpaqueType) {
		return nil
	}
	return err
}

func (checker *omissionChecker) checkHandWritten(declaration string) error {
	needed, err := needsWireForm(checker.source, declaration)
	if err != nil || !needed {
		return err
	}
	form, declared := wireFormOf(declaration)
	if !declared {
		return nil
	}
	wireStruct, isStruct := checker.source.types[form.wire].(*ast.StructType)
	if !isStruct {
		return fmt.Errorf("%s: its wire form %s is not a struct in the scanned packages", declaration, form.wire)
	}
	return checker.checkFields(schemaScope{owner: form.wire, definition: defName(declaration), def: form.schema()}, wireStruct)
}

func notAnObject(name string, def *jsonschema.Schema) error {
	if def != nil && def.Type == "object" {
		return fmt.Errorf("%s is an object in the schema but not a struct in the scanned packages", name)
	}
	return nil
}

func (checker *omissionChecker) checkFields(scope schemaScope, structType *ast.StructType) error {
	var errs []error
	for _, field := range structType.Fields.List {
		errs = append(errs, checker.checkField(scope, field))
	}
	return errors.Join(errs...)
}

func (checker *omissionChecker) checkField(scope schemaScope, field *ast.Field) error {
	jsonName, omittable := jsonTag(field.Tag)
	if jsonName == "-" {
		return nil
	}
	if len(field.Names) == 0 && jsonName == "" {
		return fieldError(field, checker.checkInlined(scope, field.Type))
	}
	if !isSerialized(field) {
		return nil
	}
	properties := checkProperties(scope, field, jsonName, omittable)
	return fieldError(field, errors.Join(properties, checker.checkFieldType(scope.owner, field.Type)))
}

func isSerialized(field *ast.Field) bool {
	return len(field.Names) == 0 || slices.ContainsFunc(field.Names, (*ast.Ident).IsExported)
}

func checkProperties(scope schemaScope, field *ast.Field, jsonName string, omittable bool) error {
	names := field.Names
	if len(names) == 0 {
		names = []*ast.Ident{{Name: typeName(field.Type)}}
	}
	var errs []error
	for _, ident := range names {
		if !ident.IsExported() {
			continue
		}
		property := jsonName
		if property == "" {
			property = ident.Name
		}
		errs = append(errs, omittedButRequired(scope, property, omittable))
	}
	return errors.Join(errs...)
}

func fieldError(field *ast.Field, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("field %s: %w", fieldLabel(field), err)
}

func fieldLabel(field *ast.Field) string {
	if len(field.Names) == 0 {
		return typeName(field.Type)
	}
	labels := make([]string, 0, len(field.Names))
	for _, ident := range field.Names {
		labels = append(labels, ident.Name)
	}
	return strings.Join(labels, ", ")
}

func (checker *omissionChecker) checkInlined(scope schemaScope, expr ast.Expr) error {
	declaration, err := checker.source.declarationOf(scope.owner, expr)
	if err != nil {
		return err
	}
	structType, isStruct := checker.source.types[declaration].(*ast.StructType)
	if !isStruct {
		return nil
	}
	scope.owner = declaration
	return checker.checkFields(scope, structType)
}

func (checker *omissionChecker) checkFieldType(owner string, expr ast.Expr) error {
	declaration, err := checker.source.declarationOf(owner, expr)
	if err != nil {
		return err
	}
	if declaration == "" {
		return nil
	}
	return checker.checkDeclaration(declaration)
}

func omittedButRequired(scope schemaScope, property string, omittable bool) error {
	if !omittable || !slices.Contains(scope.def.Required, property) || isDeliberatelyRequired(scope.definition, property) {
		return nil
	}
	return fmt.Errorf("%s.%s is omitted when empty in Go but required by the schema", scope.definition, property)
}

func isDeliberatelyRequired(definition, property string) bool {
	return property == "protocol" && (definition == approvalRequestDef || definition == approvalAnswerDef)
}

func jsonTag(tag *ast.BasicLit) (string, bool) {
	if tag == nil {
		return "", false
	}
	_, afterKey, found := strings.Cut(strings.Trim(tag.Value, "`"), `json:"`)
	if !found {
		return "", false
	}
	spec, _, _ := strings.Cut(afterKey, `"`)
	name, options, _ := strings.Cut(spec, ",")
	tagOptions := strings.Split(options, ",")
	return name, slices.Contains(tagOptions, "omitempty") || slices.Contains(tagOptions, "omitzero")
}

func TestCheckFieldsRefusesUnscannedFields(t *testing.T) {
	const (
		imports     = "import (\n\t\"example.com/foreign/bar\"\n\t\"time\"\n)\n\n"
		foreignPath = `"example.com/foreign/bar"`
		timePath    = `"time"`
	)
	tests := []struct {
		name          string
		fields        string
		wantErr       error
		wantInMessage []string
	}{
		{name: "omitempty field typed by an unscanned package", fields: "Kind bar.Kind `json:\"kind,omitempty\"`", wantErr: errForeignImport, wantInMessage: []string{"Kind", foreignPath}},
		{name: "omitempty field of a standard package outside the opaque list", fields: "Wait time.Duration `json:\"wait,omitempty\"`", wantErr: errForeignImport, wantInMessage: []string{"Wait", timePath}},
		{name: "embedded unscanned package type", fields: "bar.Kind", wantErr: errForeignImport, wantInMessage: []string{"Kind", foreignPath}},
		{name: "two unscanned fields are both reported", fields: "Kind bar.Kind\n\tWait time.Duration", wantErr: errForeignImport, wantInMessage: []string{"Kind", foreignPath, "Wait", timePath}},
		{name: "unexported untagged field is never serialised", fields: "cache bar.Kind"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := qualifiedSource(t, imports+"type Item struct {\n\t"+test.fields+"\n}\n")
			structType, isStruct := source.types["one.Item"].(*ast.StructType)
			if !isStruct {
				t.Fatalf("one.Item is not a struct in the scanned packages")
			}
			scope := schemaScope{owner: "one.Item", definition: "Item", def: &jsonschema.Schema{}}
			err := newOmissionChecker(nil, source).checkFields(scope, structType)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("checkFields of %s = %v, want %v", test.fields, err, test.wantErr)
			}
			for _, want := range test.wantInMessage {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("checkFields of %s = %v, want the message to contain %s", test.fields, err, want)
				}
			}
		})
	}
}

func TestOmissionErrorsCollectEveryDeclaration(t *testing.T) {
	const (
		foreignPath = `"example.com/foreign/bar"`
		timePath    = `"time"`
	)
	source := qualifiedSource(t, "import (\n\t\"example.com/foreign/bar\"\n\t\"time\"\n)\n\ntype First struct {\n\tKind bar.Kind `json:\"kind,omitempty\"`\n}\n\ntype Second struct {\n\tWait time.Duration `json:\"wait,omitempty\"`\n}\n")
	defs := jsonschema.Definitions{"First": &jsonschema.Schema{}, "Second": &jsonschema.Schema{}}
	err := omissionErrors(defs, source, []string{"one.First", "one.Second"})
	if !errors.Is(err, errForeignImport) {
		t.Fatalf("omissionErrors = %v, want %v", err, errForeignImport)
	}
	for _, want := range []string{"Kind", foreignPath, "Wait", timePath} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("omissionErrors = %v, want the message to contain %s", err, want)
		}
	}
}

func TestForeignAliasesAreRefused(t *testing.T) {
	const (
		aliasImports = "import (\n\t\"example.com/foreign/bar\"\n\t\"time\"\n\tprotocol \"example.com/scanned/proto\"\n)\n\n"
		foreignPath  = `"example.com/foreign/bar"`
	)
	tests := []struct {
		name          string
		declaration   string
		wantErr       error
		wantInMessage string
	}{
		{name: "alias of an unscanned package type", declaration: "type Alias bar.Kind\n", wantErr: errForeignImport, wantInMessage: foreignPath},
		{name: "alias of an opaque wire type", declaration: "type Alias time.Time\n"},
		{name: "alias of a scanned package type", declaration: "type Alias protocol.Kind\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := qualifiedSource(t, aliasImports+test.declaration)
			err := newOmissionChecker(nil, source).checkDeclaration("one.Alias")
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("checkDeclaration(one.Alias) = %v, want %v", err, test.wantErr)
			}
			if test.wantInMessage != "" && !strings.Contains(err.Error(), test.wantInMessage) {
				t.Errorf("checkDeclaration(one.Alias) = %v, want the message to contain %s", err, test.wantInMessage)
			}
		})
	}
}

func TestOpaqueAliasUnderHandWrittenSchemaNamesTheType(t *testing.T) {
	source := sourceOf(t, "package one\n\nimport \"time\"\n\ntype Stamp time.Time\n\nfunc (Stamp) JSONSchema() {}\n")
	err := newOmissionChecker(nil, source).checkDeclaration("one.Stamp")
	if !errors.Is(err, errOpaqueType) {
		t.Fatalf("checkDeclaration(one.Stamp) = %v, want %v", err, errOpaqueType)
	}
	for _, want := range []string{"one.Stamp", "qualifier time", `imports "time"`, "opaque type time.Time"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("checkDeclaration(one.Stamp) = %v, want the message to contain %s", err, want)
		}
	}
}

func TestAliasOfUnscannedTypeReportsOnce(t *testing.T) {
	source := qualifiedSource(t, "import \"example.com/foreign/bar\"\n\ntype Alias bar.Kind\n")
	err := omissionErrors(jsonschema.Definitions{}, source, []string{"one.Alias"})
	if !errors.Is(err, errForeignImport) {
		t.Fatalf("omissionErrors = %v, want %v", err, errForeignImport)
	}
	if count := strings.Count(err.Error(), errForeignImport.Error()); count != 1 {
		t.Errorf("omissionErrors of type Alias bar.Kind reports errForeignImport %d times, want once: %v", count, err)
	}
}

func TestAliasErrorDoesNotHideItsTargetError(t *testing.T) {
	source := sourceOf(t, "package one\n\ntype Other struct {\n\tName string `json:\"name,omitempty\"`\n}\n\ntype Alias Other\n")
	defs := jsonschema.Definitions{
		"Alias": &jsonschema.Schema{Type: "object"},
		"Other": &jsonschema.Schema{Type: "object", Required: []string{"name"}},
	}
	err := omissionErrors(defs, source, []string{"one.Alias"})
	if err == nil {
		t.Fatalf("omissionErrors = nil, want the alias and its target both refused")
	}
	for _, want := range []string{"Alias is an object in the schema", "Other.name is omitted when empty"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("omissionErrors = %v, want the message to contain %s", err, want)
		}
	}
}

type omissionCase struct {
	name          string
	definition    string
	fields        string
	required      []string
	wantInMessage string
}

func TestOmittedButRequiredIsRefused(t *testing.T) {
	tests := []omissionCase{
		{name: "omitempty field the schema requires", definition: "Item", fields: "Name string `json:\"name,omitempty\"`", required: []string{"name"}, wantInMessage: "Item.name is omitted when empty"},
		{name: "same field without omitempty", definition: "Item", fields: "Name string `json:\"name\"`", required: []string{"name"}},
		{name: "omitempty field the schema does not require", definition: "Item", fields: "Name string `json:\"name,omitempty\"`"},
		{name: "unexported omitempty field the schema requires", definition: "Item", fields: "name string `json:\"name,omitempty\"`", required: []string{"name"}},
		{name: "protocol of an approval request is deliberately required", definition: approvalRequestDef, fields: "Protocol string `json:\"protocol,omitempty\"`", required: []string{"protocol"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertOmission(t, test)
		})
	}
}

func assertOmission(t *testing.T, test omissionCase) {
	t.Helper()
	source := sourceOf(t, "package one\n\ntype Item struct {\n\t"+test.fields+"\n}\n")
	structType, isStruct := source.types["one.Item"].(*ast.StructType)
	if !isStruct {
		t.Fatalf("one.Item is not a struct in the scanned packages")
	}
	scope := schemaScope{owner: "one.Item", definition: test.definition, def: &jsonschema.Schema{Type: "object", Required: test.required}}
	err := newOmissionChecker(nil, source).checkFields(scope, structType)
	if test.wantInMessage == "" {
		if err != nil {
			t.Fatalf("checkFields of %s = %v, want nil", test.fields, err)
		}
		return
	}
	if err == nil {
		t.Fatalf("checkFields of %s = nil, want a refusal", test.fields)
	}
	if !strings.Contains(err.Error(), test.wantInMessage) {
		t.Errorf("checkFields of %s = %v, want the message to contain %s", test.fields, err, test.wantInMessage)
	}
}
