package contracts

import "encoding/json"

// ProjectInfo is the wire form of a project: its name, its abbreviation when one is set, and the repositories it holds, in order.
type ProjectInfo struct {
	Name   string   `json:"name"`
	Abbrev string   `json:"abbrev,omitempty"`
	Repos  []string `json:"repos"`
}

// MarshalJSON writes the repositories as an array, empty when nil, so the wire never carries null.
func (p ProjectInfo) MarshalJSON() ([]byte, error) {
	type wire ProjectInfo
	out := wire(p)
	if out.Repos == nil {
		out.Repos = []string{}
	}
	return json.Marshal(out)
}
