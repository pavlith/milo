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
