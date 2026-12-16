package protocol

// KnowledgeCapabilityID names a host-only integration, not a peer-plugin
// capability. Providers opt in through their manifest, version 1, resolve.
const KnowledgeCapabilityID = "milo.knowledge.resource"

type ResourceProjection struct {
	Ref      ResourceRef `json:"ref"`
	Title    string      `json:"title"`
	Revision string      `json:"revision"`
}

// ResourceLookup explicitly distinguishes a deleted/nonexistent resource
// from a failed, denied or cancelled lookup. Missing must be authoritative.
type ResourceLookup struct {
	Status   string              `json:"status"`
	Resource *ResourceProjection `json:"resource,omitempty"`
}

// ResourceEdge is a domain-owned outgoing edge from a snapshot's source.
type ResourceEdge struct {
	Target ResourceRef `json:"target"`
	Kind   string      `json:"kind"`
}

const MaxResourceEdges = 64

// ResourceRelations is a complete outgoing snapshot, not a partial page.
// Edges must be a non-null array; an empty array explicitly removes old edges.
type ResourceRelations struct {
	Source ResourceRef    `json:"source"`
	Edges  []ResourceEdge `json:"edges"`
}

// Paged relations are optional and host-only. A request is pinned to the
// revision obtained from resolve. Offset is a count of distinct edges.
const MaxPagedResourceEdges = 1024

type ResourceRelationRequest struct {
	Source   ResourceRef `json:"source"`
	Revision string      `json:"revision"`
	Offset   int         `json:"offset"`
}

type ResourceRelationPage struct {
	Source   ResourceRef    `json:"source"`
	Revision string         `json:"revision"`
	Offset   int            `json:"offset"`
	Edges    []ResourceEdge `json:"edges"`
	Next     int            `json:"next"`
}
