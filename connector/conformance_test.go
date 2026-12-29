package connector_test

import (
	"context"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	connectorport "github.com/Herrscherd/herrscher-contracts/connector"
	"github.com/Herrscherd/herrscher-contracts/connectortest"
)

func TestNotesConnectorPassesTheConformanceChecks(t *testing.T) {
	connector := notesConnector()
	connectortest.CheckConnectorDeclarations(t, connector)
	name, err := contracts.ParseConnectorName("mine")
	if err != nil {
		t.Fatal(err)
	}
	config := connectorport.Config{Instance: name, Kind: "memory"}
	paths := map[string]connectorport.ScopedPath{"key": scopedPath(t, "long")}
	put := connectortest.Invocation{Operation: "put", Call: connectorport.OperationCall{
		Target: name, Paths: paths, Values: map[string]string{"text": "write the port"},
	}}
	get := connectortest.Invocation{Operation: "get", Call: connectorport.OperationCall{Target: name, Paths: paths, MaxBytes: 1 << 10}}
	instance, err := connector.Build(context.Background(), config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := instance.Run(context.Background(), put.Operation, put.Call); err != nil {
		t.Fatal(err)
	}
	connectortest.CheckConnectorHonoursCancel(t, instance, get)
	connectortest.CheckConnectorStreamUnblocks(t, getNote, &notes{texts: map[string]string{"long": "text"}}, get.Call)
	missing := get
	missing.Call.Paths = map[string]connectorport.ScopedPath{"key": scopedPath(t, "absent")}
	connectortest.CheckConnectorError(t, instance, missing, connectorport.ErrNotFound)
}

func scopedPath(t *testing.T, raw string) connectorport.ScopedPath {
	t.Helper()
	path, err := connectorport.ParseScopedPath(raw)
	if err != nil {
		t.Fatal(err)
	}
	return path
}
