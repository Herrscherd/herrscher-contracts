package protocol_test

import (
	"testing"

	"github.com/Herrscherd/herrscher-contracts/protocol"
)

func TestSessionListRefusesAWireWithoutContextWindow(t *testing.T) {
	compiler := compiledSchema(t)
	list, ok := wireValue(t, protocol.SessionList{sessionInfoExample()}).([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("session list wire = %v, want one session", list)
	}
	session, ok := list[0].(map[string]any)
	if !ok {
		t.Fatalf("session wire = %T, want an object", list[0])
	}
	delete(session, "ContextWindow")
	if err := validatorFor(t, compiler, "SessionList").Validate(list); err == nil {
		t.Fatal("a session without ContextWindow validates, want it refused by the schema")
	}
}

func TestSessionListAcceptsAZeroContextWindow(t *testing.T) {
	compiler := compiledSchema(t)
	info := sessionInfoExample()
	info.ContextWindow = 0
	if err := validatorFor(t, compiler, "SessionList").Validate(wireValue(t, protocol.SessionList{info})); err != nil {
		t.Fatalf("a session with ContextWindow 0 refused: %v", err)
	}
}

func TestSessionListAcceptsABase(t *testing.T) {
	compiler := compiledSchema(t)
	info := sessionInfoExample()
	info.Base = "origin/master"
	if err := validatorFor(t, compiler, "SessionList").Validate(wireValue(t, protocol.SessionList{info})); err != nil {
		t.Fatalf("a session with Base refused: %v", err)
	}
}
