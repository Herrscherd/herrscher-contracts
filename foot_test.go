package contracts

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFootKeepsTheSpendAndOmitsAnUnlinkedPerson(t *testing.T) {
	raw, err := json.Marshal(Foot{SpendToday: 0})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(raw) != `{"SpendToday":0}` {
		t.Fatalf("wire = %s, want the spend alone", raw)
	}
}

func TestFootCarriesTheLinkedPersonName(t *testing.T) {
	raw, err := json.Marshal(Foot{SpendToday: 1.25, LinkedPerson: "Ada"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(raw), `"LinkedPerson":"Ada"`) {
		t.Fatalf("wire = %s, want the linked person", raw)
	}
	var back Foot
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back != (Foot{SpendToday: 1.25, LinkedPerson: "Ada"}) {
		t.Fatalf("round trip = %+v", back)
	}
}
