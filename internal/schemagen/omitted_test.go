package schemagen

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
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
	names      map[string]string
	scopes     map[string]importTable
}

type importTable map[string]string

func newSourceTypes() sourceTypes {
	return sourceTypes{
		types:      make(map[string]ast.Expr),
		custom:     make(map[string]bool),
		marshalers: make(map[string]bool),
		names:      make(map[string]string),
		scopes:     make(map[string]importTable),
	}
}

type scannedDir struct {
	dir  string
	path string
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

var (
	errUnresolvedType   = errors.New("type does not resolve to a declaration in the scanned packages")
	errCyclicType       = errors.New("type declarations form a cycle with no type at its end")
	errAliasedImport    = errors.New("an import is renamed to a name no scanned package has: import the package under its own name")
	errUnaliasedImport  = errors.New("a scanned package is imported without alias under a name other than its package clause: import it under its clause name")
	errMissingImport    = errors.New("a qualifier names no import of its file: import the package it names under its clause name")
	errSharedClause     = errors.New("two scanned packages declare the same package clause: a qualifier cannot name one of them")
	errNameConflict     = errors.New("an import names a scanned package under another name or path: import the scanned package under its clause name at its own path")
	errForeignImport    = errors.New("an import is not a scanned package: declare the type in a scanned package")
	errOpaqueType       = errors.New("an opaque wire type has no declaration to read its shape from: a hand-written JSONSchema must sit on a predeclared scalar or on a struct literal declared in wireForms")
	errContainerShape   = errors.New("a hand-written JSONSchema on a slice or a map has no wire struct: write it on a predeclared scalar or on a struct literal declared in wireForms")
	errGenericShape     = errors.New("a hand-written JSONSchema on a generic instance has no wire struct: write it on a predeclared scalar or on a struct literal declared in wireForms")
	errUnsupportedShape = errors.New("a hand-written JSONSchema must sit on a predeclared scalar or on a struct literal declared in wireForms")
)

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
	source := readSourceTypes(t, repoPackages(t, "../..", "../../protocol")...)
	var declarations []string
	for _, msg := range append(messages(), auxiliary()...) {
		declaration := fmt.Sprintf("%T", msg.value)
		if bareName(declaration) != msg.name {
			t.Errorf("%s is described by %s, which has another name", msg.name, declaration)
			continue
		}
		declarations = append(declarations, declaration)
	}
	if err = omissionErrors(schema.Definitions, source, declarations); err != nil {
		t.Error(err)
	}
}

func TestHandWrittenSchemasHaveAWireForm(t *testing.T) {
	source := readSourceTypes(t, repoPackages(t, "../..", "../../protocol")...)
	for declaration := range source.custom {
		needed, err := needsWireForm(source, declaration)
		if err != nil {
			t.Error(err)
			continue
		}
		if !needed {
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

func opaqueWireTypes() map[string]bool {
	return map[string]bool{
		"time.Time":                true,
		"encoding/json.RawMessage": true,
		"github.com/Herrscherd/herrscher-contracts/i18n.Language": true,
	}
}

func repoPackages(t *testing.T, dirs ...string) []scannedDir {
	t.Helper()
	module := modulePath(t, "../..")
	scanned := make([]scannedDir, 0, len(dirs))
	for _, dir := range dirs {
		rel, err := filepath.Rel("../..", dir)
		if err != nil {
			t.Fatalf("relate %s to the module root: %v", dir, err)
		}
		importPath := module
		if rel != "." {
			importPath = module + "/" + filepath.ToSlash(rel)
		}
		scanned = append(scanned, scannedDir{dir: dir, path: importPath})
	}
	return scanned
}

func modulePath(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if module, found := strings.CutPrefix(line, "module "); found {
			return strings.TrimSpace(module)
		}
	}
	t.Fatalf("%s/go.mod declares no module", root)
	return ""
}

type parsedSource struct {
	path       string
	importPath string
	file       *ast.File
}

func parseScanned(t *testing.T, scanned []scannedDir) []parsedSource {
	t.Helper()
	fileSet := token.NewFileSet()
	var parsed []parsedSource
	for _, pkg := range scanned {
		entries, err := os.ReadDir(pkg.dir)
		if err != nil {
			t.Fatalf("read %s: %v", pkg.dir, err)
		}
		for _, entry := range entries {
			if !isProductionGoFile(entry) {
				continue
			}
			filePath := filepath.Join(pkg.dir, entry.Name())
			file, err := parser.ParseFile(fileSet, filePath, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatalf("parse %s: %v", filePath, err)
			}
			parsed = append(parsed, parsedSource{path: filePath, importPath: pkg.path, file: file})
		}
	}
	return parsed
}

func readSourceTypes(t *testing.T, scanned ...scannedDir) sourceTypes {
	t.Helper()
	parsed := parseScanned(t, scanned)
	source := newSourceTypes()
	for _, item := range parsed {
		if err := source.indexPackage(item.importPath, item.file.Name.Name); err != nil {
			t.Fatalf("%s: %v", item.path, err)
		}
	}
	for _, item := range parsed {
		if err := source.collect(item.file); err != nil {
			t.Fatalf("%s: %v", item.path, err)
		}
	}
	return source
}

func (source sourceTypes) indexPackage(importPath, clause string) error {
	if other, taken := source.pathNamed(clause); taken && other != importPath {
		return fmt.Errorf("%s and %s both declare package %s: %w", other, importPath, clause, errSharedClause)
	}
	source.names[importPath] = clause
	return nil
}

func (source sourceTypes) pathNamed(clause string) (string, bool) {
	for importPath, name := range source.names {
		if name == clause {
			return importPath, true
		}
	}
	return "", false
}

func isProductionGoFile(entry os.DirEntry) bool {
	name := entry.Name()
	return !entry.IsDir() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}

func (source sourceTypes) collect(file *ast.File) error {
	if err := source.refuseAliasedImports(file); err != nil {
		return err
	}
	pkg := file.Name.Name
	imports := importTableOf(file)
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			source.collectTypes(pkg, imports, decl)
		case *ast.FuncDecl:
			source.collectMethod(pkg, decl)
		}
	}
	return nil
}

func importTableOf(file *ast.File) importTable {
	table := make(importTable)
	for _, spec := range file.Imports {
		if name := importName(spec); name != "" {
			table[name] = importPathOf(spec)
		}
	}
	return table
}

func (source sourceTypes) refuseAliasedImports(file *ast.File) error {
	owner := file.Name.Name
	for _, spec := range file.Imports {
		name := importName(spec)
		if name == "" {
			continue
		}
		importedPath := importPathOf(spec)
		if clause, isScanned := source.names[importedPath]; isScanned && spec.Name != nil && clause != name {
			return fmt.Errorf("%s: import %q as %s names a scanned package under another name than its clause, write import %s %q: %w", owner, importedPath, name, clause, importedPath, errNameConflict)
		}
		scannedPath, scanned := source.pathNamed(name)
		switch {
		case scanned && importedPath != scannedPath:
			return fmt.Errorf("%s: import %q takes the name %s of the scanned package at %q, write import %s %q: %w", owner, importedPath, name, scannedPath, name, scannedPath, errNameConflict)
		case !scanned && spec.Name != nil:
			return fmt.Errorf("%s: import %q as %s, write import %q without alias: %w", owner, importedPath, name, importedPath, errAliasedImport)
		}
	}
	return nil
}

func importName(spec *ast.ImportSpec) string {
	if spec.Name == nil {
		return path.Base(importPathOf(spec))
	}
	if spec.Name.Name == "_" {
		return ""
	}
	return spec.Name.Name
}

func importPathOf(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "\"`")
}

func (source sourceTypes) collectTypes(pkg string, imports importTable, decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		key := declarationKey(pkg, typeSpec.Name.Name)
		source.types[key] = unparen(typeSpec.Type)
		source.scopes[key] = imports
	}
}

func unparen(expr ast.Expr) ast.Expr {
	for {
		paren, isParen := expr.(*ast.ParenExpr)
		if !isParen {
			return expr
		}
		expr = paren.X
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
	visited := make(map[string]bool)
	named := false
	for {
		if visited[declaration] {
			return scalarType, fmt.Errorf("%s: %w", declaration, errCyclicType)
		}
		visited[declaration] = true
		expr, declared := source.types[declaration]
		if !declared {
			return scalarType, fmt.Errorf("%s: %w", declaration, errUnresolvedType)
		}
		switch expr := expr.(type) {
		case *ast.StructType:
			return structShape(named), nil
		case *ast.Ident:
			if universe, err := source.resolvesInUniverse(declaration, expr); universe {
				return scalarType, err
			}
			declaration = declarationKey(packageOf(declaration), expr.Name)
		case *ast.SelectorExpr:
			next, err := source.qualifiedDeclaration(declaration, expr)
			if err != nil {
				return scalarType, err
			}
			declaration = next
		default:
			return scalarType, unsupportedShape(declaration, expr)
		}
		named = true
	}
}

func structShape(named bool) typeShape {
	if named {
		return namedStruct
	}
	return structLiteral
}

func (source sourceTypes) resolvesInUniverse(owner string, ident *ast.Ident) (bool, error) {
	if _, declaredHere := source.types[declarationKey(packageOf(owner), ident.Name)]; declaredHere {
		return false, nil
	}
	if isPredeclared(ident.Name) {
		return true, nil
	}
	if types.Universe.Lookup(ident.Name) != nil {
		return true, unsupportedShape(owner, ident)
	}
	return false, nil
}

func unsupportedShape(declaration string, expr ast.Expr) error {
	switch expr.(type) {
	case *ast.ArrayType, *ast.MapType:
		return fmt.Errorf("%s: %w", declaration, errContainerShape)
	case *ast.IndexExpr, *ast.IndexListExpr:
		return fmt.Errorf("%s: %w", declaration, errGenericShape)
	}
	return fmt.Errorf("%s: %w", declaration, errUnsupportedShape)
}

func needsWireForm(source sourceTypes, declaration string) (bool, error) {
	shape, err := source.shapeOf(declaration)
	if err != nil {
		return false, err
	}
	if shape == namedStruct {
		return false, fmt.Errorf("%s is a hand-written schema on a named struct: declare its struct type in place so its wire form is checked", declaration)
	}
	return shape == structLiteral, nil
}

func isPredeclared(name string) bool {
	object, isType := types.Universe.Lookup(name).(*types.TypeName)
	if !isType {
		return false
	}
	_, isBasic := object.Type().Underlying().(*types.Basic)
	return isBasic
}

func typeName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.StarExpr:
		return typeName(expr.X)
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	case *ast.ParenExpr:
		return typeName(expr.X)
	case *ast.IndexExpr:
		return typeName(expr.X)
	case *ast.IndexListExpr:
		return typeName(expr.X)
	}
	return ""
}

func (source sourceTypes) declarationOf(owner string, expr ast.Expr) (string, error) {
	switch expr := expr.(type) {
	case *ast.StarExpr:
		return source.declarationOf(owner, expr.X)
	case *ast.ArrayType:
		return source.declarationOf(owner, expr.Elt)
	case *ast.MapType:
		return source.declarationOf(owner, expr.Value)
	case *ast.Ident:
		return declarationKey(packageOf(owner), expr.Name), nil
	case *ast.SelectorExpr:
		declaration, err := source.qualifiedDeclaration(owner, expr)
		if errors.Is(err, errOpaqueType) {
			return "", nil
		}
		return declaration, err
	}
	return "", nil
}

func (source sourceTypes) qualifiedDeclaration(owner string, selector *ast.SelectorExpr) (string, error) {
	qualifier, isIdent := selector.X.(*ast.Ident)
	if !isIdent {
		return "", fmt.Errorf("%s: %w", owner, errUnresolvedType)
	}
	imports := source.scopes[owner]
	importPath, imported := imports[qualifier.Name]
	if !imported {
		return "", source.missingImport(owner, qualifier.Name, imports)
	}
	name, scanned := source.names[importPath]
	if !scanned {
		if opaqueWireTypes()[importPath+"."+selector.Sel.Name] {
			return "", fmt.Errorf("%s: qualifier %s imports %q for the opaque type %s.%s: %w", owner, qualifier.Name, importPath, qualifier.Name, selector.Sel.Name, errOpaqueType)
		}
		return "", fmt.Errorf("%s: qualifier %s imports %q: %w", owner, qualifier.Name, importPath, errForeignImport)
	}
	if name != qualifier.Name {
		return "", unaliasedImport(owner, importPath, name)
	}
	return declarationKey(name, selector.Sel.Name), nil
}

func (source sourceTypes) missingImport(owner, qualifier string, imports importTable) error {
	for _, importPath := range imports {
		if source.names[importPath] == qualifier {
			return unaliasedImport(owner, importPath, qualifier)
		}
	}
	if importPath, scanned := source.pathNamed(qualifier); scanned {
		return fmt.Errorf("%s: qualifier %s, write import %s %q: %w", owner, qualifier, qualifier, importPath, errMissingImport)
	}
	return fmt.Errorf("%s: qualifier %s: %w", owner, qualifier, errMissingImport)
}

func unaliasedImport(owner, importPath, clause string) error {
	return fmt.Errorf("%s: import %q without alias, write import %s %q: %w", owner, importPath, clause, importPath, errUnaliasedImport)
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
	name := bareName(declaration)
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
	return checker.checkFields(schemaScope{owner: form.wire, definition: bareName(declaration), def: form.schema()}, wireStruct)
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

func TestSourceIndexKeepsSameNameTypesApart(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	writeSourceFile(t, first, "package one\n\ntype Item struct {\n\tName string\n}\n")
	writeSourceFile(t, second, "package two\n\ntype Item struct {\n\tCount int\n}\n")
	source := readSourceTypes(t, scannedDir{dir: first, path: "example.com/one"}, scannedDir{dir: second, path: "example.com/two"})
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

func TestHandWrittenSchemaShapes(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		declaration string
		wantShape   typeShape
		wantErr     error
	}{
		{name: "parenthesised struct is a named struct", body: "type argFields struct{ Name string }\ntype Arg (argFields)\n", declaration: "one.Arg", wantShape: namedStruct},
		{name: "parenthesised scalar is a scalar", body: "type Arg (string)\n", declaration: "one.Arg", wantShape: scalarType},
		{name: "slice is refused", body: "type argFields struct{ Name string }\ntype Arg []argFields\n", declaration: "one.Arg", wantErr: errContainerShape},
		{name: "map is refused", body: "type argFields struct{ Name string }\ntype Arg map[string]argFields\n", declaration: "one.Arg", wantErr: errContainerShape},
		{name: "generic instance is refused", body: "type Box[T any] struct{ Value T }\ntype Arg Box[int]\n", declaration: "one.Arg", wantErr: errGenericShape},
		{name: "generic instance with two parameters is refused", body: "type Pair[K, V any] struct{ Key K; Value V }\ntype Arg Pair[string, int]\n", declaration: "one.Arg", wantErr: errGenericShape},
		{name: "pointer is refused", body: "type Arg *int\n", declaration: "one.Arg", wantErr: errUnsupportedShape},
		{name: "cycle is refused", body: "type A B\ntype B A\n", declaration: "one.A", wantErr: errCyclicType},
		{name: "predeclared scalar is a scalar", body: "type Arg string\n", declaration: "one.Arg", wantShape: scalarType},
		{name: "byte is a scalar", body: "type Arg byte\n", declaration: "one.Arg", wantShape: scalarType},
		{name: "any is refused", body: "type Arg any\n", declaration: "one.Arg", wantErr: errUnsupportedShape},
		{name: "error is refused", body: "type Arg error\n", declaration: "one.Arg", wantErr: errUnsupportedShape},
		{name: "comparable is refused", body: "type Arg comparable\n", declaration: "one.Arg", wantErr: errUnsupportedShape},
		{name: "struct literal is a struct literal", body: "type Arg struct{ Name string }\n", declaration: "one.Arg", wantShape: structLiteral},
		{name: "named struct is a named struct", body: "type argFields struct{ Name string }\ntype Arg argFields\n", declaration: "one.Arg", wantShape: namedStruct},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := sourceOf(t, "package one\n\n"+test.body)
			shape, err := source.shapeOf(test.declaration)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("shapeOf(%s) error = %v, want %v", test.declaration, err, test.wantErr)
			}
			if err == nil && shape != test.wantShape {
				t.Errorf("shapeOf(%s) = %v, want %v", test.declaration, shape, test.wantShape)
			}
		})
	}
}

func TestGenericReceiverIsHandWritten(t *testing.T) {
	source := sourceOf(t, "package one\n\ntype Box[T any] struct{ Name T }\n\nfunc (Box[T]) JSONSchema() {}\n")
	if !source.custom["one.Box"] {
		t.Errorf("func (Box[T]) JSONSchema() is not recognised as the hand-written schema of one.Box")
	}
}

func TestAliasedImportsAreRefused(t *testing.T) {
	const (
		scannedRoot     = "github.com/Herrscherd/herrscher-contracts"
		scannedProtocol = "github.com/Herrscherd/herrscher-contracts/protocol"
	)
	tests := []struct {
		name          string
		imports       string
		wantErr       error
		wantInMessage string
	}{
		{name: "plain import of a scanned package by its path", imports: `import "github.com/Herrscherd/herrscher-contracts/protocol"`},
		{name: "plain import of a foreign package named like a scanned one", imports: `import "example.com/foreign/protocol"`, wantErr: errNameConflict, wantInMessage: `import protocol "github.com/Herrscherd/herrscher-contracts/protocol"`},
		{name: "blank import of a foreign package named like a scanned one", imports: `import _ "example.com/foreign/protocol"`},
		{name: "alias naming a scanned package at its path", imports: `import protocol "github.com/Herrscherd/herrscher-contracts/protocol"`},
		{name: "alias naming a scanned package at a foreign path", imports: `import protocol "example.com/foreign/protocol"`, wantErr: errNameConflict, wantInMessage: `import protocol "github.com/Herrscherd/herrscher-contracts/protocol"`},
		{name: "scanned package under an alias other than its clause", imports: `import contracts "github.com/Herrscherd/herrscher-contracts/protocol"`, wantErr: errNameConflict, wantInMessage: `import protocol "github.com/Herrscherd/herrscher-contracts/protocol"`},
		{name: "root imported under its scanned name", imports: `import contracts "github.com/Herrscherd/herrscher-contracts"`},
		{name: "alias naming no scanned package", imports: `import c "example.com/two/protocol"`, wantErr: errAliasedImport, wantInMessage: `import "example.com/two/protocol"`},
		{name: "dot import", imports: `import . "example.com/two/protocol"`, wantErr: errAliasedImport, wantInMessage: `import "example.com/two/protocol"`},
		{name: "plain import of a package with no scanned name", imports: `import "example.com/two/other"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), "item.go", "package one\n\n"+test.imports+"\n", parser.ImportsOnly)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			source := newSourceTypes()
			source.names[scannedProtocol] = "protocol"
			source.names[scannedRoot] = "contracts"
			refusal := source.refuseAliasedImports(file)
			if !errors.Is(refusal, test.wantErr) {
				t.Fatalf("refuseAliasedImports = %v, want %v", refusal, test.wantErr)
			}
			if test.wantInMessage != "" && !strings.Contains(refusal.Error(), test.wantInMessage) {
				t.Errorf("refuseAliasedImports = %v, want the message to contain %s", refusal, test.wantInMessage)
			}
		})
	}
}

func TestQualifiersResolveThroughTheirFileImports(t *testing.T) {
	const scannedProtocolImport = `import protocol "example.com/scanned/proto"`
	tests := []struct {
		name          string
		body          string
		wantShape     typeShape
		wantErr       error
		wantInMessage string
	}{
		{name: "scanned package aliased under its clause name", body: "import protocol \"example.com/scanned/proto\"\n\ntype Arg protocol.Kind\n", wantShape: scalarType},
		{name: "root imported under its scanned name", body: "import contracts \"example.com/root\"\n\ntype Arg contracts.Level\n", wantShape: scalarType},
		{name: "scanned package imported without alias, used under its clause name", body: "import \"example.com/scanned/proto\"\n\ntype Arg protocol.Kind\n", wantErr: errUnaliasedImport, wantInMessage: scannedProtocolImport},
		{name: "scanned package imported without alias, used under its last segment", body: "import \"example.com/scanned/proto\"\n\ntype Arg proto.Kind\n", wantErr: errUnaliasedImport, wantInMessage: scannedProtocolImport},
		{name: "foreign package named like a scanned package by its clause, the collision", body: "import \"example.com/foreign/proto\"\n\ntype Arg protocol.Kind\n", wantErr: errMissingImport, wantInMessage: scannedProtocolImport},
		{name: "qualifier naming no import", body: "type Arg protocol.Kind\n", wantErr: errMissingImport, wantInMessage: scannedProtocolImport},
		{name: "foreign package named by its last segment", body: "import \"example.com/foreign/other\"\n\ntype Arg other.Kind\n", wantErr: errForeignImport, wantInMessage: `imports "example.com/foreign/other"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := qualifiedSource(t, test.body)
			shape, err := source.shapeOf("one.Arg")
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("shapeOf(one.Arg) error = %v, want %v", err, test.wantErr)
			}
			if test.wantInMessage != "" && !strings.Contains(err.Error(), test.wantInMessage) {
				t.Errorf("shapeOf(one.Arg) error = %v, want the message to contain %s", err, test.wantInMessage)
			}
			if err == nil && shape != test.wantShape {
				t.Errorf("shapeOf(one.Arg) = %v, want %v", shape, test.wantShape)
			}
		})
	}
}

func TestDeclarationOfRefusesUnscannedPackageTypes(t *testing.T) {
	const foreignImport = "import \"example.com/foreign/bar\"\n\n"
	const foreignPath = `"example.com/foreign/bar"`
	tests := []struct {
		name          string
		imports       string
		field         string
		wantErr       error
		wantInMessage string
	}{
		{name: "omitempty field typed by an unscanned package", imports: foreignImport, field: "Kind bar.Kind `json:\"kind,omitempty\"`", wantErr: errForeignImport, wantInMessage: foreignPath},
		{name: "pointer to an unscanned package type", imports: foreignImport, field: "Kind *bar.Kind", wantErr: errForeignImport, wantInMessage: foreignPath},
		{name: "slice of an unscanned package type", imports: foreignImport, field: "Kinds []bar.Kind", wantErr: errForeignImport, wantInMessage: foreignPath},
		{name: "map value of an unscanned package type", imports: foreignImport, field: "Kinds map[string]bar.Kind", wantErr: errForeignImport, wantInMessage: foreignPath},
		{name: "embedded unscanned package type", imports: foreignImport, field: "bar.Kind", wantErr: errForeignImport, wantInMessage: foreignPath},
		{name: "time.Time is an opaque wire type", imports: "import \"time\"\n\n", field: "At time.Time `json:\"at,omitempty\"`"},
		{name: "json.RawMessage is an opaque wire type", imports: "import \"encoding/json\"\n\n", field: "Value json.RawMessage `json:\"value,omitempty\"`"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := qualifiedSource(t, test.imports+"type Item struct {\n\t"+test.field+"\n}\n")
			structType, isStruct := source.types["one.Item"].(*ast.StructType)
			if !isStruct {
				t.Fatalf("one.Item is not a struct in the scanned packages")
			}
			_, err := source.declarationOf("one.Item", structType.Fields.List[0].Type)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("declarationOf of %s = %v, want %v", test.field, err, test.wantErr)
			}
			if test.wantInMessage != "" && !strings.Contains(err.Error(), test.wantInMessage) {
				t.Errorf("declarationOf of %s = %v, want the message to contain %s", test.field, err, test.wantInMessage)
			}
		})
	}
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

func TestSharedClauseIsRefused(t *testing.T) {
	source := newSourceTypes()
	if err := source.indexPackage("example.com/one", "item"); err != nil {
		t.Fatalf("index first package: %v", err)
	}
	if err := source.indexPackage("example.com/two", "item"); !errors.Is(err, errSharedClause) {
		t.Errorf("indexPackage of a second package named item = %v, want %v", err, errSharedClause)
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

func qualifiedSource(t *testing.T, body string) sourceTypes {
	t.Helper()
	root := t.TempDir()
	proto := t.TempDir()
	one := t.TempDir()
	writeSourceFile(t, root, "package contracts\n\ntype Level string\n")
	writeSourceFile(t, proto, "package protocol\n\ntype Kind string\n")
	writeSourceFile(t, one, "package one\n\n"+body)
	return readSourceTypes(t,
		scannedDir{dir: root, path: "example.com/root"},
		scannedDir{dir: proto, path: "example.com/scanned/proto"},
		scannedDir{dir: one, path: "example.com/one"},
	)
}

func sourceOf(t *testing.T, body string) sourceTypes {
	t.Helper()
	dir := t.TempDir()
	writeSourceFile(t, dir, body)
	return readSourceTypes(t, scannedDir{dir: dir, path: "example.com/one"})
}
