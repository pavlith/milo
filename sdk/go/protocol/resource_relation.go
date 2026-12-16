package protocol

import "regexp"

const MaxRelationKindLength = 64

var relationKind = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// ResourceRelation is the canonical directed, source-owner-published edge.
// Its identity is (source, target, kind). A kind is scoped to the source
// owner's namespace; identical names from different owners need not have
// identical semantics. A relation never grants access or executes an action.
type ResourceRelation struct {
	Source ResourceRef `json:"source"`
	Target ResourceRef `json:"target"`
	Kind   string      `json:"kind"`
}

func ValidRelationKind(kind string) bool {
	return len(kind) <= MaxRelationKindLength && relationKind.MatchString(kind)
}

// Valid checks syntax and distinct endpoints, not existence or authorization.
func (r ResourceRelation) Valid() bool {
	return r.Source.Valid() && r.Target.Valid() && r.Source != r.Target && ValidRelationKind(r.Kind)
}

// ValidFor binds the edge to its complete expected source identity.
func (r ResourceRelation) ValidFor(source ResourceRef) bool {
	return r.Source == source && r.Valid()
}

// Relation expands the compact provider snapshot edge without changing
// its direction or predicate.
func (e ResourceEdge) Relation(source ResourceRef) ResourceRelation {
	return ResourceRelation{Source: source, Target: e.Target, Kind: e.Kind}
}

func validResourceEdges(source ResourceRef, edges []ResourceEdge, limit int) bool {
	if !source.Valid() || edges == nil || len(edges) > limit {
		return false
	}
	seen := make(map[ResourceEdge]bool, len(edges))
	for _, edge := range edges {
		if !edge.Relation(source).Valid() || seen[edge] {
			return false
		}
		seen[edge] = true
	}
	return true
}

// ValidFor checks a complete one-shot provider reply. Empty non-null edges
// explicitly mean no outgoing relations.
func (r ResourceRelations) ValidFor(source ResourceRef) bool {
	return r.Source == source && validResourceEdges(source, r.Edges, MaxResourceEdges)
}

// ValidFor validates a single revision-bound provider page. The caller must
// additionally reject duplicates across pages and recheck the live revision.
func (p ResourceRelationPage) ValidFor(req ResourceRelationRequest) bool {
	if p.Source != req.Source || p.Revision != req.Revision || req.Revision == "" ||
		!validProjectionText(req.Revision, MaxResourceRevisionBytes) ||
		p.Offset != req.Offset || req.Offset < 0 || req.Offset >= MaxPagedResourceEdges ||
		!validResourceEdges(req.Source, p.Edges, MaxResourceEdges) ||
		req.Offset+len(p.Edges) > MaxPagedResourceEdges {
		return false
	}
	if p.Next == 0 {
		return req.Offset == 0 || len(p.Edges) != 0
	}
	return len(p.Edges) == MaxResourceEdges && p.Next == req.Offset+len(p.Edges) && p.Next < MaxPagedResourceEdges
}
