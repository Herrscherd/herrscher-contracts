package protocol_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/protocol"
)

const eventsSource = "events.go"

func TestEveryDeclaredEventConstantIsAnEventType(t *testing.T) {
	declared := declaredValues(t, "Event")
	if len(declared) == 0 {
		t.Fatalf("no Event constant found in %s", eventsSource)
	}
	types := append(protocol.EventTypes(), protocol.BridgeEventTypes()...)
	for _, value := range declared {
		if !slices.Contains(types, value) {
			t.Errorf("event constant value %q is missing from EventTypes and BridgeEventTypes", value)
		}
	}
	if len(types) != len(declared) {
		t.Errorf("EventTypes and BridgeEventTypes list %d values, the constants declare %d", len(types), len(declared))
	}
}

func TestSocketEventTypesAndBridgeEventTypesDoNotOverlap(t *testing.T) {
	for _, value := range protocol.BridgeEventTypes() {
		if slices.Contains(protocol.EventTypes(), value) {
			t.Errorf("event type %q is on the events socket and on the bridge alike", value)
		}
	}
}

func TestEveryDeclaredCompactReasonConstantIsAReason(t *testing.T) {
	declared := declaredValues(t, "CompactReason")
	if len(declared) == 0 {
		t.Fatalf("no CompactReason constant found in %s", eventsSource)
	}
	reasons := protocol.CompactReasons()
	for _, value := range declared {
		if !slices.Contains(reasons, value) {
			t.Errorf("compaction reason constant value %q is missing from CompactReasons", value)
		}
	}
	if len(reasons) != len(declared) {
		t.Errorf("CompactReasons lists %d values, the constants declare %d", len(reasons), len(declared))
	}
}

func declaredValues(t *testing.T, prefix string) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), eventsSource, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", eventsSource, err)
	}
	var values []string
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			values = append(values, valuesWithPrefix(t, spec, prefix)...)
		}
	}
	return values
}

func valuesWithPrefix(t *testing.T, spec ast.Spec, prefix string) []string {
	t.Helper()
	value, ok := spec.(*ast.ValueSpec)
	if !ok {
		return nil
	}
	var values []string
	for index, name := range value.Names {
		if !strings.HasPrefix(name.Name, prefix) || index >= len(value.Values) {
			continue
		}
		literal, ok := value.Values[index].(*ast.BasicLit)
		if !ok {
			continue
		}
		text, err := strconv.Unquote(literal.Value)
		if err != nil {
			t.Fatalf("unquote %s: %v", literal.Value, err)
		}
		values = append(values, text)
	}
	return values
}
