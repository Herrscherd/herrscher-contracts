package contracts

import (
	"encoding/json"
	"testing"
)

func TestAccountProjectsOmitsAZeroCount(t *testing.T) {
	raw, err := json.Marshal(AccountProjects{Vendor: "claude"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(raw) != `{"Vendor":"claude"}` {
		t.Fatalf("wire = %s, want the vendor alone", raw)
	}
}

func TestAccountProjectsCarriesTheCountOfTheAccount(t *testing.T) {
	want := AccountProjects{Vendor: "claude", Account: "work", ProjectCount: 2}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(raw) != `{"Vendor":"claude","Account":"work","ProjectCount":2}` {
		t.Fatalf("wire = %s", raw)
	}
	var back AccountProjects
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back != want {
		t.Fatalf("round trip = %+v, want %+v", back, want)
	}
}
