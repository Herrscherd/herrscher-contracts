package contracts

// AgentInfo is the delegation-relevant projection of a roster agent: what the model needs to name a delegate and reason about what it is good for.
type AgentInfo struct {
	Name    string   `json:"Name"`
	Backend string   `json:"Backend"`
	Summary string   `json:"Summary"`
	Tags    []string `json:"Tags"`
	Role    string   `json:"Role,omitempty"`
	Model   string   `json:"Model,omitempty"`
}

// RosterProvider lists the agents a session may delegate to.
type RosterProvider interface {
	Agents() []AgentInfo
}
