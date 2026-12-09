package contracts_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type notes struct {
	mu    sync.Mutex
	texts map[string]string
}

func notesConnector() *contracts.Connector {
	target := contracts.OperationParam{Name: "notes", Help: "notes.param.notes", Role: contracts.ParamTarget, Required: true}
	key := contracts.OperationParam{Name: "key", Help: "notes.param.key", Role: contracts.ParamScopedPath, Required: true}
	text := contracts.OperationParam{Name: "text", Help: "notes.param.text", Role: contracts.ParamValue, Required: true}
	return contracts.NewConnector("notes",
		[]contracts.ConnectorKind{{Name: "memory", Help: "notes.kind.memory"}},
		func(context.Context, contracts.ConnectorConfig, contracts.ConnectorSecrets) (*notes, error) {
			return &notes{texts: make(map[string]string)}, nil
		},
		contracts.NewOperation(contracts.OperationSpec{
			Name: "get", Help: "notes.get", Resource: contracts.ResourceConnection, Effect: contracts.EffectRead,
			Params: []contracts.OperationParam{target, key}, Stream: true, MaxBytes: 1 << 10,
		}, getNote),
		contracts.NewOperation(contracts.OperationSpec{
			Name: "put", Help: "notes.put", Resource: contracts.ResourceConnection, Effect: contracts.EffectWrite,
			Params: []contracts.OperationParam{target, key, text},
		}, func(_ context.Context, store *notes, call contracts.OperationCall) (contracts.OperationOutput, error) {
			saved, _ := call.Value("text")
			store.mu.Lock()
			defer store.mu.Unlock()
			store.texts[call.Path("key").String()] = saved
			return contracts.OperationOutput{}, nil
		}),
	)
}

func getNote(_ context.Context, store *notes, call contracts.OperationCall) (contracts.OperationOutput, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	saved, found := store.texts[call.Path("key").String()]
	if !found {
		return contracts.OperationOutput{}, contracts.ErrConnectorNotFound
	}
	return contracts.OperationOutput{Stream: io.NopCloser(strings.NewReader(saved))}, nil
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

func putThenGet(ctx context.Context, connector *contracts.Connector) (notesRun, error) {
	name, err := contracts.ParseConnectorName("mine")
	if err != nil {
		return notesRun{}, err
	}
	key, err := contracts.ParseScopedPath("ideas/today")
	if err != nil {
		return notesRun{}, err
	}
	instance, err := connector.Build(ctx, contracts.ConnectorConfig{Instance: name, Kind: "memory"}, nil)
	if err != nil {
		return notesRun{}, err
	}
	paths := map[string]contracts.ScopedPath{"key": key}
	put := contracts.OperationCall{Target: name, Paths: paths, Values: map[string]string{"text": "write the port"}}
	if _, putErr := instance.Run(ctx, "put", put); putErr != nil {
		return notesRun{}, putErr
	}
	output, err := instance.Run(ctx, "get", contracts.OperationCall{Target: name, Paths: paths, MaxBytes: 1 << 10})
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
