package schemagen

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandWrittenSchemasHaveAWireForm(t *testing.T) {
	source := readSourceTypes(t, repoPackages(t, "../..", "../../protocol", "../../ui")...)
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

func TestSharedClauseIsRefused(t *testing.T) {
	source := newSourceTypes()
	if err := source.indexPackage("example.com/one", "item"); err != nil {
		t.Fatalf("index first package: %v", err)
	}
	if err := source.indexPackage("example.com/two", "item"); !errors.Is(err, errSharedClause) {
		t.Errorf("indexPackage of a second package named item = %v, want %v", err, errSharedClause)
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
	return readSourceTypes(
		t,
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
