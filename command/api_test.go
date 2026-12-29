package command

import (
	"testing"
)

func TestInputAccessors(t *testing.T) {
	in := Input{Args: map[string]string{"name": "x", "flag": "true"}, Rest: []string{"a"}}
	if v, ok := in.Lookup("name"); !ok || v != "x" {
		t.Fatalf("Lookup name = %q,%v", v, ok)
	}
	if _, ok := in.Lookup("missing"); ok {
		t.Fatal("missing must report ok=false")
	}
	if in.Get("name") != "x" {
		t.Fatal("Get")
	}
	if !in.Bool("flag") || in.Bool("name") {
		t.Fatal("Bool: flag true, name not a bool")
	}
	if len(in.Rest) != 1 || in.Rest[0] != "a" {
		t.Fatal("Rest")
	}
}
