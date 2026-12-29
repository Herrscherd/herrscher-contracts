package connector_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	contracts "github.com/Herrscherd/herrscher-contracts"
	connectorport "github.com/Herrscherd/herrscher-contracts/connector"
)

type notes struct {
	mu    sync.Mutex
	texts map[string]string
}

func notesConnector() *connectorport.Connector {
	target := connectorport.OperationParam{Name: "notes", Help: "notes.param.notes", Role: connectorport.ParamTarget, Required: true}
	key := connectorport.OperationParam{Name: "key", Help: "notes.param.key", Role: connectorport.ParamScopedPath, Required: true}
	text := connectorport.OperationParam{Name: "text", Help: "notes.param.text", Role: connectorport.ParamValue, Required: true}
	return connectorport.New(
		"notes",
		[]connectorport.Kind{{Name: "memory", Help: "notes.kind.memory"}},
		func(context.Context, connectorport.Config, connectorport.Secrets) (*notes, error) {
			return &notes{texts: make(map[string]string)}, nil
		},
		connectorport.NewOperation(connectorport.OperationSpec{
			Name: "get", Help: "notes.get", Resource: contracts.ResourceConnection, Effect: contracts.EffectRead,
			Params: []connectorport.OperationParam{target, key}, Stream: true, MaxBytes: 1 << 10,
		}, getNote),
		connectorport.NewOperation(connectorport.OperationSpec{
			Name: "put", Help: "notes.put", Resource: contracts.ResourceConnection, Effect: contracts.EffectWrite,
			Params: []connectorport.OperationParam{target, key, text},
		}, func(_ context.Context, store *notes, call connectorport.OperationCall) (connectorport.OperationOutput, error) {
			saved, _ := call.Value("text")
			store.mu.Lock()
			defer store.mu.Unlock()
			store.texts[call.Path("key").String()] = saved
			return connectorport.OperationOutput{}, nil
		}),
	)
}

func getNote(_ context.Context, store *notes, call connectorport.OperationCall) (connectorport.OperationOutput, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	saved, found := store.texts[call.Path("key").String()]
	if !found {
		return connectorport.OperationOutput{}, connectorport.ErrNotFound
	}
	return connectorport.OperationOutput{Stream: io.NopCloser(strings.NewReader(saved))}, nil
}

func ExampleNewConnector() {
	run, err := putThenGet(context.Background(), notesConnector())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(run.text)
	fmt.Println(run.subject)
	// Output:
	// write the port
	// notes put mine ideas/today --text write the port
}

type notesRun struct {
	text    string
	subject string
}

func putThenGet(ctx context.Context, connector *connectorport.Connector) (notesRun, error) {
	name, err := contracts.ParseConnectorName("mine")
	if err != nil {
		return notesRun{}, err
	}
	key, err := connectorport.ParseScopedPath("ideas/today")
	if err != nil {
		return notesRun{}, err
	}
	instance, err := connector.Build(ctx, connectorport.Config{Instance: name, Kind: "memory"}, nil)
	if err != nil {
		return notesRun{}, err
	}
	paths := map[string]connectorport.ScopedPath{"key": key}
	put := connectorport.OperationCall{Target: name, Paths: paths, Values: map[string]string{"text": "write the port"}}
	if _, putErr := instance.Run(ctx, "put", put); putErr != nil {
		return notesRun{}, putErr
	}
	output, err := instance.Run(ctx, "get", connectorport.OperationCall{Target: name, Paths: paths, MaxBytes: 1 << 10})
	if err != nil {
		return notesRun{}, err
	}
	text, readErr := io.ReadAll(output.Stream)
	if streamErr := errors.Join(readErr, output.Stream.Close()); streamErr != nil {
		return notesRun{}, streamErr
	}
	subject, err := connector.Subject("put", map[string]string{"notes": "mine", "key": "ideas/today/", "text": "write the port"})
	return notesRun{text: string(text), subject: strings.Join(subject, " ")}, err
}
