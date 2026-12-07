package contracts

import (
	"encoding/json"
	"testing"
)

func TestProjectInfoWireShape(t *testing.T) {
	cases := []struct {
		name string
		info ProjectInfo
		want string
	}{
		{"with repositories", ProjectInfo{Name: "neublox", Repos: []string{"api", "web"}}, `{"name":"neublox","repos":["api","web"]}`},
		{"no repository writes an array", ProjectInfo{Name: "neublox"}, `{"name":"neublox","repos":[]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.info)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("ProjectInfo marshalled to %s, want %s", got, tc.want)
			}
		})
	}
}
