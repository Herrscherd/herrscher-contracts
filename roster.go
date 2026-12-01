package contracts

// AgentInfo is the delegation-relevant projection of a roster agent: what the
// model needs to name a delegate and reason about what it is good for.
type AgentInfo struct {
	Name    string   `json:"Name"`
	Backend string   `json:"Backend"`
	Summary string   `json:"Summary"`
	Tags    []string `json:"Tags"`
	// Role is the worker role a delegation to this agent runs under, empty when the agent has none.
	Role string `json:"Role,omitempty"`
	// Model is the model mapped to Role for the worker, empty when the role has no model.
	Model string `json:"Model,omitempty"`
}

// RosterProvider lists the agents a session may delegate to. An agent appears once,
// then once more per readable worker role, with Role and Model set. It is an OPTIONAL
// capability the host supplies to the bridge: a nil provider (or an empty roster)
// yields no delegation affordance, so a deployment with no agents is unchanged.
type RosterProvider interface {
	Agents() []AgentInfo
}
