package plugin

import (
	"errors"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestPrepareDiscoveredKeepsWhatTheVendorSays(t *testing.T) {
	discovered := []contracts.ModelSpec{
		{ID: "a", Label: "Model A", Arg: "a", Efforts: []string{"low"}, Route: contracts.RouteNative, ContextWindow: 200000, Default: true},
		{ID: "b", Arg: "b", Route: contracts.RouteNative, Hidden: true},
	}

	prepared, err := PrepareDiscovered("v", discovered)
	if err != nil {
		t.Fatal(err)
	}
	if len(prepared) != 2 {
		t.Fatalf("PrepareDiscovered = %+v, want both models", prepared)
	}
	first, second := prepared[0], prepared[1]
	if first.Label != "Model A" || first.ContextWindow != 200000 || !first.Default || len(first.Efforts) != 1 {
		t.Fatalf("vendor facts lost: %+v", first)
	}
	if second.Label != "b" || !second.Hidden {
		t.Fatalf("second model = %+v, want the ID as label and still hidden", second)
	}
	if discovered[1].Label != "" {
		t.Fatal("PrepareDiscovered changed the list it was given")
	}
}

func TestPrepareDiscoveredDropsARepeatedArgumentOnTheSameRoute(t *testing.T) {
	prepared, err := PrepareDiscovered("v", []contracts.ModelSpec{
		{ID: "a", Arg: "same", Route: contracts.RouteNative},
		{ID: "b", Arg: "same", Route: contracts.RouteNative},
		{ID: "gw-a", Arg: "same", Route: contracts.RouteGateway},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(prepared) != 2 || prepared[0].ID != "a" || prepared[1].ID != "gw-a" {
		t.Fatalf("PrepareDiscovered = %+v, want one model per route and argument", prepared)
	}
}

func TestPrepareDiscoveredTakesANegativeWindowAsUnknown(t *testing.T) {
	prepared, err := PrepareDiscovered("v", []contracts.ModelSpec{
		{ID: "bad", Arg: "bad", Route: contracts.RouteNative, ContextWindow: -1},
		{ID: "good", Arg: "good", Route: contracts.RouteNative, ContextWindow: 8000},
	})
	if err != nil {
		t.Fatalf("PrepareDiscovered refused the list over a negative window: %v", err)
	}
	if len(prepared) != 2 || prepared[0].ContextWindow != 0 || prepared[1].ContextWindow != 8000 {
		t.Fatalf("PrepareDiscovered = %+v, want the bad window as unknown", prepared)
	}
}

func TestPrepareDiscoveredRefusesAnInvalidListAsAWhole(t *testing.T) {
	prepared, err := PrepareDiscovered("v", []contracts.ModelSpec{
		{ID: "ok", Arg: "ok", Route: contracts.RouteNative},
		{ID: "bad", Arg: "bad", Route: "tunnel"},
	})
	if !errors.Is(err, contracts.ErrModelUnknownRoute) {
		t.Fatalf("err = %v, want ErrModelUnknownRoute", err)
	}
	if prepared != nil {
		t.Fatalf("partial list returned: %+v", prepared)
	}
}
