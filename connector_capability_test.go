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
		{"unknown capability", events, Capability("fly"), true},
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
