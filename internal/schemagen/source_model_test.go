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
