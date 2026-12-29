// Package memory declares the ports of a memory store and of the orchestrator that recalls from it and records into it.
package memory

import (
	"context"
)

// NodeKind classifies a memory node.
type NodeKind string

// The node kinds, from the structural spine down to the archival tier.
const (
	// KindOrganization is the root of the structural spine: the organization that owns projects.
	KindOrganization NodeKind = "organization"
	KindProject      NodeKind = "project"
	KindRepo         NodeKind = "repo"
	KindServer       NodeKind = "server"
	KindArchitecture NodeKind = "architecture"
	KindProduction   NodeKind = "production"
	KindSession      NodeKind = "session"
	KindDecision     NodeKind = "decision"
	KindUser         NodeKind = "user"
	// KindAgent is a durable companion.
	KindAgent NodeKind = "agent"
	// KindDomain is a transverse area-of-concern root (dev, research, …) grouping projects and facts topically, above the ownership spine.
	KindDomain NodeKind = "domain"
	// KindTranscript is one raw per-turn transcript chunk.
	KindTranscript NodeKind = "transcript"
	// KindSkill is one procedure the agent learned and can be told to follow: the executable half of its memory, as opposed to the facts it recalls.
	KindSkill NodeKind = "skill"
)

// Link is a directed, typed edge to another node, identified by its Key.
type Link struct {
	To  string
	Rel string
}

// Node is one unit of memory: a stable Key, a Kind, human Title/Body (markdown), outbound Links, and flat Meta (dates, status, tags).
type Node struct {
	Key   string
	Kind  NodeKind
	Title string
	Body  string
	Links []Link
	Meta  map[string]string
}

// Query selects nodes without knowing their Key.
type Query struct {
	Text            string
	Kinds           []NodeKind
	Tags            []string
	Limit           int
	Ranked          bool
	IncludeArchived bool
	IncludeRaw      bool
}

// Subgraph is a Recall result: the root node plus every node reachable within the requested depth and the edges connecting them.
type Subgraph struct {
	Root  Node
	Nodes []Node
	Edges []Link
}

// Memory is the persistent-recall port.
type Memory interface {
	Recall(ctx context.Context, key string, depth int) (Subgraph, error)
	Record(ctx context.Context, n Node) error
	Search(ctx context.Context, q Query) ([]Node, error)
	Links(ctx context.Context, from, to, rel string) error
	Unlink(ctx context.Context, from, to string) error
	Close() error
}

// CurationHook is the seam for proactive curation; the Orchestrator implements it and drives Memory.Record.
type CurationHook interface {
	Consolidate(ctx context.Context) error
}

// Provisioner is an optional Memory capability: ensuring the scope-root nodes a Scope points at exist before any Record/Recall runs against them.
type Provisioner interface {
	EnsureProject(ctx context.Context, key, title string) error
	EnsureAgent(ctx context.Context, key, title string) error
}

// Location holds the ways to open the note of a node.
type Location struct {
	Link string `json:"Link"`
	File string `json:"File"`
}

// Locator is an OPTIONAL capability: a file-backed memory can locate the note of a Key and make it openable by a human.
type Locator interface {
	Locate(ctx context.Context, key string) (Location, error)
}

// Deleter is an OPTIONAL capability: removing a node by Key ("forget").
type Deleter interface {
	Delete(ctx context.Context, key string) error
}
