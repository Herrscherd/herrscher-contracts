package contracts_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestEveryDeclaredEventTypeConstantIsListed(t *testing.T) {
	declared := declaredConstants(t, "event_type.go", "Event")
	if len(declared) == 0 {
		t.Fatal("no event type constant declared in event_type.go")
	}
	listed := append(contracts.EventTypes(), contracts.BridgeEventTypes()...)
	for _, value := range declared {
		if !slices.Contains(listed, contracts.EventType(value)) {
			t.Errorf("event type constant %q is missing from EventTypes and BridgeEventTypes", value)
		}
	}
	if len(listed) != len(declared) {
		t.Errorf("EventTypes and BridgeEventTypes list %d values, the constants declare %d", len(listed), len(declared))
	}
}

func TestPublicAndBridgeEventTypesDoNotOverlap(t *testing.T) {
	listed := append(contracts.EventTypes(), contracts.BridgeEventTypes()...)
	if unique := slices.Compact(slices.Sorted(slices.Values(listed))); len(unique) != len(listed) {
		t.Errorf("%d event types are listed, %d of them distinct: a type is on the events socket and on the bridge alike", len(listed), len(unique))
	}
}

func TestEveryEventTypeHasAGoldenEventThatDecodesToIt(t *testing.T) {
	decoded := make(map[contracts.EventType]bool)
	for _, file := range goldenEventFiles(t) {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		event, err := contracts.DecodeEvent(bytes.TrimSuffix(data, []byte("\n")))
		if err != nil {
			t.Fatalf("DecodeEvent(%s) error = %v", file, err)
		}
		decoded[event.Body.Type()] = true
	}
	for _, eventType := range append(contracts.EventTypes(), contracts.BridgeEventTypes()...) {
		if !decoded[eventType] {
			t.Errorf("event type %q has no golden event that decodes to it", eventType)
		}
	}
}

func TestEveryDeclaredCompactReasonConstantIsAReason(t *testing.T) {
	declared := declaredConstants(t, "event_vocab.go", "CompactReason")
	reasons := contracts.CompactReasons()
	if len(declared) == 0 {
		t.Fatal("no compaction reason constant declared in event_vocab.go")
	}
	for _, value := range declared {
		if !slices.Contains(reasons, contracts.CompactReason(value)) {
			t.Errorf("compaction reason constant %q is missing from CompactReasons", value)
		}
	}
	if len(reasons) != len(declared) {
		t.Errorf("CompactReasons lists %d values, the constants declare %d", len(reasons), len(declared))
	}
}

func declaredConstants(t *testing.T, file, prefix string) []string {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	var values []string
	for _, decl := range parsed.Decls {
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
