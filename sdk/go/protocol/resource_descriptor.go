package protocol

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// ResourceProjection is the one minimal metadata contract shared by live
// Knowledge providers and resource descriptors. Revision is an opaque token;
// an empty revision is valid for providers without a revision mechanism.
type ResourceProjection struct {
	Ref      ResourceRef `json:"ref"`
	Title    string      `json:"title"`
	Revision string      `json:"revision"`
	// IndexExcluded keeps a directly addressable resource out of graph and search discovery.
	IndexExcluded bool `json:"indexExcluded,omitempty"`
}

const (
	MaxResourceTitleBytes    = 512
	MaxResourceRevisionBytes = 128
)

func validProjectionText(value string, limit int) bool {
	return len(value) <= limit && utf8.ValidString(value) && strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\t'
	}) < 0
}

func (p ResourceProjection) Valid() bool {
	return p.Ref.Valid() && strings.TrimSpace(p.Title) != "" &&
		validProjectionText(p.Title, MaxResourceTitleBytes) && validProjectionText(p.Revision, MaxResourceRevisionBytes)
}

type ResourceStatus string

const (
	ResourceAvailable   ResourceStatus = "available"
	ResourceMissing     ResourceStatus = "missing"
	ResourceUnavailable ResourceStatus = "unavailable"
)

// ResourceDescriptor describes the result of a live lookup of one requested
// identity. Only available may carry metadata; missing must be authoritative.
// Unavailable is not evidence of deletion and must never carry cached titles.
// A descriptor neither grants access nor authorizes opening the resource.
type ResourceDescriptor struct {
	Ref      ResourceRef         `json:"ref"`
	Status   ResourceStatus      `json:"status"`
	Resource *ResourceProjection `json:"resource,omitempty"`
}

func (d ResourceDescriptor) Valid() bool {
	if !d.Ref.Valid() {
		return false
	}
	switch d.Status {
	case ResourceAvailable:
		return d.Resource != nil && d.Resource.Ref == d.Ref && d.Resource.Valid()
	case ResourceMissing, ResourceUnavailable:
		return d.Resource == nil
	default:
		return false
	}
}

// ValidFor additionally binds a response to the identity requested by its caller.
func (d ResourceDescriptor) ValidFor(ref ResourceRef) bool {
	return d.Ref == ref && d.Valid()
}
