package knowledge

import (
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// AIContextVersion identifies a host-internal metadata-only contract.
// Neither a valid request nor a resource reference grants access.
const (
	AIContextVersion = 1
	MaxAIContextDepth = 2
	MaxAIContextNodes = 32
	MaxAIContextEdges = 64
	MinAIContextBytes = 1024
	MaxAIContextBytes = 12000
)

// AIContextRequest is an explicit bounded neighborhood request. Approval and
// authorization are deliberately not model-supplied fields.
type AIContextRequest struct {
	Version int                  `json:"version"`
	Seed protocol.ResourceRef    `json:"seed"`
	Depth int                    `json:"depth"`
	Direction Direction          `json:"direction"`
	MaxNodes int                 `json:"maxNodes"`
	MaxEdges int                 `json:"maxEdges"`
	MaxBytes int                 `json:"maxBytes"`
}

func (r AIContextRequest) Valid() bool {
	return r.Version == AIContextVersion && r.Seed.Valid() &&
		r.Depth >= 0 && r.Depth <= MaxAIContextDepth &&
		(r.Direction == Incoming || r.Direction == Outgoing || r.Direction == Both) &&
		r.MaxNodes >= 1 && r.MaxNodes <= MaxAIContextNodes &&
		r.MaxEdges >= 1 && r.MaxEdges <= MaxAIContextEdges &&
		r.MaxBytes >= MinAIContextBytes && r.MaxBytes <= MaxAIContextBytes
}

// AIContextResult contains only minimal live projections and directed edges.
// Ref and revision identify the source of each projection; titles are untrusted
// data, not instructions. No bodies, snippets, actions or provider credentials.
// This is not an atomic snapshot, and incoming discovery is index-limited.
type AIContextResult struct {
	Version int                   `json:"version"`
	Seed protocol.ResourceRef     `json:"seed"`
	Nodes []GraphNode             `json:"nodes"`
	Edges []Relation              `json:"edges"`
	Truncated bool                `json:"truncated"`
	Incomplete bool               `json:"incomplete"`
	IncomingIndexed bool          `json:"incomingIndexed"`
}

// ValidFor checks shape, identity and traversal provenance, not permission.
// Every non-root node must have a direction-compatible predecessor one hop
// closer to the seed. Edges may retain additional predicates and cycles.
func (r AIContextResult) ValidFor(q AIContextRequest) bool {
	if !q.Valid() || r.Version != q.Version || r.Seed != q.Seed ||
		r.IncomingIndexed != (q.Direction != Outgoing) ||
		len(r.Nodes) == 0 || len(r.Nodes) > q.MaxNodes ||
		r.Edges == nil || len(r.Edges) > q.MaxEdges ||
		r.Nodes[0].Resource.Ref != q.Seed || (q.Depth == 0 && len(r.Edges) != 0) {
		return false
	}
	depths := make(map[protocol.ResourceRef]int, len(r.Nodes))
	for _, n := range r.Nodes {
		ref := n.Resource.Ref
		if _, exists := depths[ref]; exists || !n.Resource.valid() ||
			n.Depth < 0 || n.Depth > q.Depth || (n.Depth == 0) != (ref == q.Seed) {
			return false
		}
		depths[ref] = n.Depth
	}
	seen := make(map[Relation]bool, len(r.Edges))
	reached := map[protocol.ResourceRef]bool{q.Seed: true}
	for _, e := range r.Edges {
		source, sourceOK := depths[e.Source]
		target, targetOK := depths[e.Target]
		if !e.Valid() || seen[e] || !sourceOK || !targetOK {
			return false
		}
		// At least one endpoint must have been eligible for expansion.
		if !((q.Direction != Incoming && source < q.Depth) ||
			(q.Direction != Outgoing && target < q.Depth)) {
			return false
		}
		seen[e] = true
		if q.Direction != Incoming && target == source+1 {
			reached[e.Target] = true
		}
		if q.Direction != Outgoing && source == target+1 {
			reached[e.Source] = true
		}
	}
	return len(reached) == len(depths)
}

// EncodeAIContext is the final wire-size guard, not a context assembler.
// The byte budget applies to the actual UTF-8 JSON, including escaping.
// Callers must separately authorize and assemble a bounded result.
func EncodeAIContext(q AIContextRequest, result AIContextResult) ([]byte, error) {
	if !result.ValidFor(q) {
		return nil, ErrInvalid
	}
	data, err := json.Marshal(result)
	if err != nil || len(data) > q.MaxBytes {
		return nil, ErrInvalid
	}
	return data, nil
}
