package schemagen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/invopop/jsonschema"
)

type sourceTypes struct {
	types      map[string]ast.Expr
	custom     map[string]bool
	marshalers map[string]bool
}

func TestOmittableFieldsAreNotRequired(t *testing.T) {
	schema, err := Build()
	if err != nil {
		t.Fatalf("build schema: %v", err)
	}
	source := readSourceTypes(t, "../..", "../../protocol")
	checker := &omissionChecker{t: t, defs: schema.Definitions, source: source, seen: make(map[string]bool)}
	for _, msg := range append(messages(), auxiliary()...) {
		expr, ok := source.types[msg.name]
		if !ok {
			t.Errorf("%s is not a type in the scanned packages", msg.name)
			continue
		}
		checker.checkDefinition(msg.name)
		checker.checkFieldType(expr)
	}
}

func readSourceTypes(t *testing.T, dirs ...string) sourceTypes {
	t.Helper()
	source := sourceTypes{types: map[string]ast.Expr{}, custom: map[string]bool{}, marshalers: map[string]bool{}}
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
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			source.collectTypes(decl)
		case *ast.FuncDecl:
			source.collectMethod(decl)
		}
	}
}

func (source sourceTypes) collectTypes(decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		source.types[typeSpec.Name.Name] = typeSpec.Type
	}
}

func (source sourceTypes) collectMethod(decl *ast.FuncDecl) {
	if decl.Recv == nil || len(decl.Recv.List) == 0 {
		return
	}
	receiver := typeName(decl.Recv.List[0].Type)
	switch decl.Name.Name {
	case "JSONSchema":
		source.custom[receiver] = true
	case "MarshalJSON":
		source.marshalers[receiver] = true
	}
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

type omissionChecker struct {
	t      *testing.T
	defs   jsonschema.Definitions
	source sourceTypes
	seen   map[string]bool
}

func (checker *omissionChecker) checkDefinition(name string) {
	if checker.seen[name] {
		return
	}
	checker.seen[name] = true
	structType, ok := checker.source.types[name].(*ast.StructType)
	if !ok || checker.source.custom[name] {
		return
	}
	def := checker.defs[name]
	if def == nil {
		if !checker.source.marshalers[name] {
			checker.t.Errorf("%s has no definition in the schema", name)
		}
		return
	}
	checker.checkFields(name, def, structType)
}

func (checker *omissionChecker) checkFields(definition string, def *jsonschema.Schema, structType *ast.StructType) {
	for _, field := range structType.Fields.List {
		checker.checkField(definition, def, field)
	}
}

func (checker *omissionChecker) checkField(definition string, def *jsonschema.Schema, field *ast.Field) {
	jsonName, omittable := jsonTag(field.Tag)
	if jsonName == "-" {
		return
	}
	if len(field.Names) == 0 && jsonName == "" {
		checker.checkInlined(definition, def, field.Type)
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
		checker.checkProperty(definition, def, property, omittable)
	}
	checker.checkFieldType(field.Type)
}

func (checker *omissionChecker) checkInlined(definition string, def *jsonschema.Schema, expr ast.Expr) {
	structType, ok := checker.source.types[typeName(expr)].(*ast.StructType)
	if !ok {
		return
	}
	checker.checkFields(definition, def, structType)
}

func (checker *omissionChecker) checkFieldType(expr ast.Expr) {
	switch expr := expr.(type) {
	case *ast.StarExpr:
		checker.checkFieldType(expr.X)
	case *ast.ArrayType:
		checker.checkFieldType(expr.Elt)
	case *ast.MapType:
		checker.checkFieldType(expr.Value)
	case *ast.Ident, *ast.SelectorExpr:
		checker.checkDefinition(typeName(expr))
	}
}

func (checker *omissionChecker) checkProperty(definition string, def *jsonschema.Schema, property string, omittable bool) {
	if !omittable || !slices.Contains(def.Required, property) || isDeliberatelyRequired(definition, property) {
		return
	}
	checker.t.Errorf("%s.%s is omitted when empty in Go but required by the schema", definition, property)
}

func isDeliberatelyRequired(definition, property string) bool {
	return property == "protocol" && (definition == approvalRequestDef || definition == approvalAnswerDef)
}

func jsonTag(tag *ast.BasicLit) (name string, omittable bool) {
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
