package forge

import (
	"errors"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/echotest"
)

func TestParseRepoRefRefusalsDoNotEchoTheirInput(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"reservedQuery", "github.com/octo/" + receivedProbe + "?x"},
		{"reservedLength", "github.com/octo/" + receivedProbe + strings.Repeat("a", maxRepoRefBytes)},
		{"hostError", receivedProbe + "/octo/hello"},
		{"path", "github.com/" + receivedProbe},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseRepoRef(tt.text)
			if !errors.Is(err, ErrInvalidRepoRef) {
				t.Fatalf("error = %v, want ErrInvalidRepoRef", err)
			}
			echotest.RequireNoSecretFragment(t, err.Error(), receivedProbe)
		})
	}
}
