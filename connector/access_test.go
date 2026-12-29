package connector

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestAnOperationAccessIsItsResourceAtItsEffectLevel(t *testing.T) {
	spec := OperationSpec{Name: "put", Help: "h", Resource: contracts.Resource("boîte"), Effect: contracts.EffectSend}
	want := contracts.Access{Resource: contracts.Resource("boîte"), Level: contracts.LevelSend}
	if got := spec.Access(); got != want {
		t.Errorf("Access() = %+v, want %+v", got, want)
	}
}
