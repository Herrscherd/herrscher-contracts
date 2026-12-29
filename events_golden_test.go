package contracts_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const goldenEventDir = "testdata/events"

func goldenEventFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(goldenEventDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no golden event in " + goldenEventDir)
	}
	return files
}

func TestGoldenEventsReadAndWriteTheSameText(t *testing.T) {
	for _, file := range goldenEventFiles(t) {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			want = bytes.TrimSuffix(want, []byte("\n"))
			event, err := contracts.DecodeEvent(want)
			if err != nil {
				t.Fatalf("DecodeEvent(%s) error = %v", want, err)
			}
			got, err := json.Marshal(event)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("golden event changed:\n got %s\nwant %s", got, want)
			}
		})
	}
}
