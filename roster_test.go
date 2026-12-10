package contracts

import "testing"

type fakeRoster struct{ agents []AgentInfo }

func (f fakeRoster) Agents() []AgentInfo { return f.agents }

func TestRosterProviderSatisfied(t *testing.T) {
	var _ RosterProvider = fakeRoster{}
	r := fakeRoster{agents: []AgentInfo{{Name: "beta", Backend: "beta", Tags: []string{"refactor"}}}}
	got := r.Agents()
	if len(got) != 1 || got[0].Name != "beta" || got[0].Backend != "beta" {
		t.Fatalf("unexpected roster projection: %+v", got)
	}
}
