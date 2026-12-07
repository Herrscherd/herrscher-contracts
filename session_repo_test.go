package contracts

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSessionInfoRepoWireShape(t *testing.T) {
	cases := []struct {
		name string
		info SessionInfo
		want string
	}{
		{"without a repository", SessionInfo{Name: "lead", Project: "neublox"}, ""},
		{"with a repository", SessionInfo{Name: "lead", Project: "neublox", Repo: "api"}, `"Repo":"api"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, err := json.Marshal(tc.info)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == "" {
				if strings.Contains(string(b), `"Repo"`) {
					t.Fatalf("an unset repository was marshalled: %s", b)
				}
				return
			}
			if !strings.Contains(string(b), tc.want) {
				t.Fatalf("SessionInfo marshalled to %s, want it to carry %s", b, tc.want)
			}
		})
	}
}
