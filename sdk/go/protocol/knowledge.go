package protocol

// KnowledgeCapabilityID names a host-only integration, not a peer-plugin
// capability. Providers opt in through their manifest, version 1, resolve.
const KnowledgeCapabilityID = "milo.knowledge.resource"

// ResourceLookup explicitly distinguishes a deleted/nonexistent resource
// from a failed, denied or cancelled lookup. Missing must be authoritative.
type ResourceLookup struct {
	Status   string              `json:"status"`
	Resource *ResourceProjection `json:"resource,omitempty"`
}

// ValidFor validates a provider reply against the requested identity.
func (r ResourceLookup) ValidFor(ref ResourceRef) bool {
	if !ref.Valid() {
		return false
	}
	switch r.Status {
	case "found":
		return r.Resource != nil && r.Resource.Ref == ref && r.Resource.Valid()
	case "missing":
		return r.Resource == nil
	default:
		return false
	}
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


// Search content is optional, host-only and pinned to the live revision.
// Providers explicitly select plain text; attributes, attachments and secrets
// must not be implicitly serialized as search content.
const MaxSearchContentBytes = 32768

type ResourceSearchContentRequest struct {
	Ref ResourceRef `json:"ref"`
	Revision string `json:"revision"`
}

type ResourceSearchContent struct {
	Ref ResourceRef `json:"ref"`
	Revision string `json:"revision"`
	Supported bool `json:"supported"`
	Text string `json:"text"`
	Partial bool `json:"partial"`
}


// Index changes are a provider-owned, durable, coalescing change feed.
// Epoch identifies a journal generation. After is the last acknowledged
// sequence, not a resource revision. A different epoch restarts at zero.
const MaxIndexChanges = 4

type IndexChangesRequest struct {
	Epoch string `json:"epoch"`
	After int64 `json:"after"`
}

type IndexChange struct {
	Sequence int64 `json:"sequence"`
	Ref ResourceRef `json:"ref"`
}

type IndexChangesPage struct {
	Epoch string `json:"epoch"`
	Items []IndexChange `json:"items"`
}
