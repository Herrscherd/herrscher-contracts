package contracts

import (
	"testing"
)

func TestPluginConfigGet(t *testing.T) {
	var zero PluginConfig
	if zero.Get("missing") != "" {
		t.Fatalf("nil-map Get should be empty")
	}
	c := PluginConfig{Settings: map[string]string{"token": "abc"}}
	if c.Get("token") != "abc" {
		t.Fatalf("Get returned wrong value")
	}
}
