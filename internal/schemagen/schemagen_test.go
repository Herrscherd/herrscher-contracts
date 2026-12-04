package schemagen

import (
	"bytes"
	"os"
	"testing"
)

const committed = "../../schema/protocol.schema.json"

func TestCommittedSchemaMatchesTypes(t *testing.T) {
	want, err := Marshal()
	if err != nil {
		t.Fatalf("generate schema: %v", err)
	}
	got, err := os.ReadFile(committed)
	if err != nil {
		t.Fatalf("read %s: %v", committed, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s differs from the protocol types: regenerate it with `go generate ./protocol/` (or `go run ./cmd/schemagen`) and commit the result", committed)
	}
}
