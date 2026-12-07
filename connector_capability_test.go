package contracts

import (
	"errors"
	"testing"
)

func TestOnlyADeclaredCapabilityIsReported(t *testing.T) {
	if standardConnector().Declares(CapabilityPropose) || standardConnector().Declares(CapabilityAgenda) {
		t.Fatal("a connector with no declaration reports a capability")
	}
	declared := standardConnector().WithCapabilities(CapabilityPropose)
	if !declared.Declares(CapabilityPropose) || declared.Declares(CapabilityAgenda) {
		t.Fatal("WithCapabilities(propose) reports other capabilities")
	}
}

func TestACapabilityNeedsItsOperationShape(t *testing.T) {
	create := writeSpec()
	create.Name = "create"
	events := readSpec()
	events.Name = AgendaOperation
	cases := []struct {
		name      string
		operation OperationSpec
		declared  Capability
		wantErr   bool
	}{
		{"propose on a write create", create, CapabilityPropose, false},
		{"propose on a write put", writeSpec(), CapabilityPropose, true},
		{"agenda on a read events", events, CapabilityAgenda, false},
		{"agenda on a read get", readSpec(), CapabilityAgenda, true},
		{"propose on a read create", readCreate(), CapabilityPropose, true},
		{"agenda on a write events", writeEvents(), CapabilityAgenda, true},
	}
	for _, tc := range cases {
		connector := NewConnector(testFamily, []ConnectorKind{keysKind()}, newTestBucket, NewOperation(tc.operation, streaming(""))).WithCapabilities(tc.declared)
		err := connector.Validate()
		if tc.wantErr && !errors.Is(err, ErrUnmetCapability) {
			t.Errorf("%s: Validate() = %v, want ErrUnmetCapability", tc.name, err)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("%s: Validate() = %v, want nil", tc.name, err)
		}
	}
}

func TestAFreeOperationDeclaredWithAgendaMustBeARead(t *testing.T) {
	events := readSpec()
	events.Name = AgendaOperation
	free := writeSpec()
	free.Name = FreeOperation
	connector := NewConnector(testFamily, []ConnectorKind{keysKind()}, newTestBucket, NewOperation(events, streaming("")), NewOperation(free, streaming(""))).WithCapabilities(CapabilityAgenda)
	if err := connector.Validate(); !errors.Is(err, ErrUnmetCapability) {
		t.Fatalf("Validate() with a write %q = %v, want ErrUnmetCapability", FreeOperation, err)
	}
	free = readSpec()
	free.Name = FreeOperation
	connector = NewConnector(testFamily, []ConnectorKind{keysKind()}, newTestBucket, NewOperation(events, streaming("")), NewOperation(free, streaming(""))).WithCapabilities(CapabilityAgenda)
	if err := connector.Validate(); err != nil {
		t.Fatalf("Validate() with a read %q = %v, want nil", FreeOperation, err)
	}
}

func readCreate() OperationSpec {
	create := readSpec()
	create.Name = createOperation
	return create
}

func writeEvents() OperationSpec {
	events := writeSpec()
	events.Name = AgendaOperation
	return events
}

func TestAnUnknownCapabilityIsRefusedAsUnknown(t *testing.T) {
	connector := NewConnector(testFamily, []ConnectorKind{keysKind()}, newTestBucket, NewOperation(readSpec(), streaming(""))).WithCapabilities(Capability("fly"))
	err := connector.Validate()
	if !errors.Is(err, ErrUnknownCapability) {
		t.Fatalf("Validate() = %v, want ErrUnknownCapability", err)
	}
	if errors.Is(err, ErrUnmetCapability) {
		t.Fatalf("Validate() = %v, an unknown capability is not an unmet one", err)
	}
	var declErr *ConnectorDeclarationError
	if !errors.As(err, &declErr) {
		t.Fatalf("Validate() = %v, want a *ConnectorDeclarationError", err)
	}
}

func TestWithCapabilitiesAddsToTheDeclared(t *testing.T) {
	connector := standardConnector().WithCapabilities(CapabilityPropose).WithCapabilities(CapabilityAgenda)
	if !connector.Declares(CapabilityPropose) || !connector.Declares(CapabilityAgenda) {
		t.Fatal("chained WithCapabilities dropped a capability declared before")
	}
}
