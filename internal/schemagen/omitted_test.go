package schemagen

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/invopop/jsonschema"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type sourceTypes struct {
	types      map[string]ast.Expr
	custom     map[string]bool
	marshalers map[string]bool
}

type wireForm struct {
	declaration string
	wire        string
	schema      func() *jsonschema.Schema
}

type schemaScope struct {
	owner      string
	definition string
	def        *jsonschema.Schema
}

var errUnresolvedType = errors.New("type does not resolve to a declaration in the scanned packages")

func wireForms() []wireForm {
	return []wireForm{
		{
			declaration: "contracts.Notice",
			wire:        "contracts.noticeWire",
			schema:      func() *jsonschema.Schema { return contracts.Notice{}.JSONSchema() },
		},
		{
			declaration: "contracts.Arg",
			wire:        "contracts.argWire",
			schema:      func() *jsonschema.Schema { return contracts.Arg{}.JSONSchema() },
		},
	}
}

func wireFormOf(declaration string) (wireForm, bool) {
	for _, form := range wireForms() {
		if form.declaration == declaration {
			return form, true
		}
	}
	return wireForm{}, false
}

func TestOmittableFieldsAreNotRequired(t *testing.T) {
	schema, err := Build()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	source := readSourceTypes(t, "../..", "../../protocol")
	checker := &omissionChecker{t: t, defs: schema.Definitions, source: source, seen: make(map[string]bool)}
	for _, msg := range append(messages(), auxiliary()...) {
		declaration := fmt.Sprintf("%T", msg.value)
		if bareName(declaration) != msg.name {
			t.Errorf("%s is described by %s, which has another name", msg.name, declaration)
			continue
		}
		expr, ok := source.types[declaration]
		if !ok {
			t.Errorf("%s is not a type in the scanned packages", declaration)
			continue
		}
		checker.checkDeclaration(declaration)
		checker.checkFieldType(declaration, expr)
	}
}

func TestHandWrittenSchemasHaveAWireForm(t *testing.T) {
	source := readSourceTypes(t, "../..", "../../protocol")
	for declaration := range source.custom {
		if !needsWireForm(t, source, declaration) {
			continue
		}
		if _, declared := wireFormOf(declaration); !declared {
			t.Errorf("%s has a hand-written JSONSchema and fields: declare its wire struct in wireForms", declaration)
		}
	}
	for _, form := range wireForms() {
		if !source.custom[form.declaration] {
			t.Errorf("%s is in wireForms but has no hand-written JSONSchema", form.declaration)
		}
		if _, isStruct := source.types[form.wire].(*ast.StructType); !isStruct {
			t.Errorf("wire form %s of %s is not a struct in the scanned packages", form.wire, form.declaration)
		}
	}
}

func readSourceTypes(t *testing.T, dirs ...string) sourceTypes {
	t.Helper()
	source := sourceTypes{types: make(map[string]ast.Expr), custom: make(map[string]bool), marshalers: make(map[string]bool)}
	fileSet := token.NewFileSet()
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		for _, entry := range entries {
			if !isProductionGoFile(entry) {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			file, err := parser.ParseFile(fileSet, path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			source.collect(file)
		}
	}
	return source
}

func isProductionGoFile(entry os.DirEntry) bool {
	name := entry.Name()
	return !entry.IsDir() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}

func (source sourceTypes) collect(file *ast.File) {
	pkg := file.Name.Name
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			source.collectTypes(pkg, decl)
		case *ast.FuncDecl:
			source.collectMethod(pkg, decl)
		}
	}
}

func (source sourceTypes) collectTypes(pkg string, decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		source.types[declarationKey(pkg, typeSpec.Name.Name)] = typeSpec.Type
	}
}

func (source sourceTypes) collectMethod(pkg string, decl *ast.FuncDecl) {
	if decl.Recv == nil || len(decl.Recv.List) == 0 {
		return
	}
	receiver := declarationKey(pkg, typeName(decl.Recv.List[0].Type))
	switch decl.Name.Name {
	case "JSONSchema":
		source.custom[receiver] = true
	case "MarshalJSON":
		source.marshalers[receiver] = true
	}
}

func declarationKey(pkg, name string) string {
	return pkg + "." + name
}

func bareName(declaration string) string {
	_, name, _ := strings.Cut(declaration, ".")
	return name
}

func packageOf(declaration string) string {
	pkg, _, _ := strings.Cut(declaration, ".")
	return pkg
}

type typeShape int

const (
	scalarType typeShape = iota
	structLiteral
	namedStruct
)

func (source sourceTypes) shapeOf(declaration string) (typeShape, error) {
	named := false
	for {
		expr, declared := source.types[declaration]
		if !declared {
			return scalarType, fmt.Errorf("%s: %w", declaration, errUnresolvedType)
		}
		switch expr := expr.(type) {
		case *ast.StructType:
			if named {
				return namedStruct, nil
			}
			return structLiteral, nil
		case *ast.Ident:
			next := declarationKey(packageOf(declaration), expr.Name)
			if _, declaredHere := source.types[next]; !declaredHere && isPredeclared(expr.Name) {
				return scalarType, nil
			}
			declaration = next
		case *ast.SelectorExpr:
			pkg, isIdent := expr.X.(*ast.Ident)
			if !isIdent {
				return scalarType, fmt.Errorf("%s: %w", declaration, errUnresolvedType)
			}
			declaration = declarationKey(pkg.Name, expr.Sel.Name)
		default:
			return scalarType, nil
		}
		named = true
	}
}

func needsWireForm(t *testing.T, source sourceTypes, declaration string) bool {
	t.Helper()
	shape, err := source.shapeOf(declaration)
	if err != nil {
		t.Error(err)
		return false
	}
	if shape == namedStruct {
		t.Errorf("%s is a hand-written schema on a named struct: declare its struct type in place so its wire form is checked", declaration)
		return false
	}
	return shape == structLiteral
}

func isPredeclared(name string) bool {
	_, isType := types.Universe.Lookup(name).(*types.TypeName)
	return isType
}

func typeName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.StarExpr:
		return typeName(expr.X)
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	}
	return ""
}

func declarationOf(owner string, expr ast.Expr) (string, bool) {
	switch expr := expr.(type) {
	case *ast.StarExpr:
		return declarationOf(owner, expr.X)
	case *ast.Ident:
		return declarationKey(packageOf(owner), expr.Name), true
	case *ast.SelectorExpr:
		if pkg, isIdent := expr.X.(*ast.Ident); isIdent {
			return declarationKey(pkg.Name, expr.Sel.Name), true
		}
	}
	return "", false
}

type omissionChecker struct {
	t      *testing.T
	defs   jsonschema.Definitions
	source sourceTypes
	seen   map[string]bool
}

func (checker *omissionChecker) checkDeclaration(declaration string) {
	if checker.seen[declaration] {
		return
	}
	checker.seen[declaration] = true
	expr, declared := checker.source.types[declaration]
	if !declared {
		return
	}
	name := bareName(declaration)
	def := checker.defs[name]
	structType, isStruct := expr.(*ast.StructType)
	switch {
	case checker.source.custom[declaration]:
		checker.checkHandWritten(declaration)
	case !isStruct:
		checker.checkNotAnObject(name, def)
	case def == nil:
		if !checker.source.marshalers[declaration] {
			checker.t.Errorf("%s has no definition in the schema", name)
		}
	default:
		checker.checkFields(schemaScope{owner: declaration, definition: name, def: def}, structType)
	}
}

func (checker *omissionChecker) checkHandWritten(declaration string) {
	if !needsWireForm(checker.t, checker.source, declaration) {
		return
	}
	form, declared := wireFormOf(declaration)
	if !declared {
		return
	}
	wireStruct, isStruct := checker.source.types[form.wire].(*ast.StructType)
	if !isStruct {
		checker.t.Errorf("%s: its wire form %s is not a struct in the scanned packages", declaration, form.wire)
		return
	}
	checker.checkFields(schemaScope{owner: form.wire, definition: bareName(declaration), def: form.schema()}, wireStruct)
}

func (checker *omissionChecker) checkNotAnObject(name string, def *jsonschema.Schema) {
	if def != nil && def.Type == "object" {
		checker.t.Errorf("%s is an object in the schema but not a struct in the scanned packages", name)
	}
}

func (checker *omissionChecker) checkFields(scope schemaScope, structType *ast.StructType) {
	for _, field := range structType.Fields.List {
		checker.checkField(scope, field)
	}
}

func (checker *omissionChecker) checkField(scope schemaScope, field *ast.Field) {
	jsonName, omittable := jsonTag(field.Tag)
	if jsonName == "-" {
		return
	}
	if len(field.Names) == 0 && jsonName == "" {
		checker.checkInlined(scope, field.Type)
		return
	}
	names := field.Names
	if len(names) == 0 {
		names = []*ast.Ident{{Name: typeName(field.Type)}}
	}
	for _, ident := range names {
		if !ident.IsExported() {
			continue
		}
		property := jsonName
		if property == "" {
			property = ident.Name
		}
		checker.checkProperty(scope, property, omittable)
	}
	checker.checkFieldType(scope.owner, field.Type)
}

func (checker *omissionChecker) checkInlined(scope schemaScope, expr ast.Expr) {
	declaration, ok := declarationOf(scope.owner, expr)
	if !ok {
		return
	}
	structType, isStruct := checker.source.types[declaration].(*ast.StructType)
	if !isStruct {
		return
	}
	scope.owner = declaration
	checker.checkFields(scope, structType)
}

func (checker *omissionChecker) checkFieldType(owner string, expr ast.Expr) {
	switch expr := expr.(type) {
	case *ast.StarExpr:
		checker.checkFieldType(owner, expr.X)
	case *ast.ArrayType:
		checker.checkFieldType(owner, expr.Elt)
	case *ast.MapType:
		checker.checkFieldType(owner, expr.Value)
	case *ast.Ident, *ast.SelectorExpr:
		if declaration, ok := declarationOf(owner, expr); ok {
			checker.checkDeclaration(declaration)
		}
	}
}

func (checker *omissionChecker) checkProperty(scope schemaScope, property string, omittable bool) {
	if !omittable || !slices.Contains(scope.def.Required, property) || isDeliberatelyRequired(scope.definition, property) {
		return
	}
	checker.t.Errorf("%s.%s is omitted when empty in Go but required by the schema", scope.definition, property)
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

func TestSourceIndexKeepsSameNameTypesApart(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	writeSourceFile(t, first, "package one\n\ntype Item struct {\n\tName string\n}\n")
	writeSourceFile(t, second, "package two\n\ntype Item struct {\n\tCount int\n}\n")
	source := readSourceTypes(t, first, second)
	for _, declaration := range []string{"one.Item", "two.Item"} {
		if _, declared := source.types[declaration]; !declared {
			t.Fatalf("%s is not indexed: types of one name in two packages collapse into one entry", declaration)
		}
	}
	if source.types["one.Item"] == source.types["two.Item"] {
		t.Errorf("one.Item and two.Item share one declaration")
	}
}

func writeSourceFile(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "item.go"), []byte(body), 0o600); err != nil {
		t.Fatalf("write source: %v", err)
	}
}
