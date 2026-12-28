package protocol

import "regexp"

const (
	ResourceRelationsMethod         = "resource.relations"
	ResourceNeighborPageSize        = 8
	MaxResourceRelationCursor int64 = 9007199254740991
)

var snapshotToken = regexp.MustCompile(`^[a-f0-9]{64}$`)

// ResourceNeighborQuery is a trusted consumer request, not a peer capability.
// Outgoing continuations bind to an opaque fingerprint of the complete
// relation snapshot. Incoming cursors refer to the existing index.
type ResourceNeighborQuery struct {
	Ref       ResourceRef `json:"ref"`
	Direction string      `json:"direction"`
	After     int64       `json:"after"`
	Kind      string      `json:"kind,omitempty"`
	Snapshot  string      `json:"snapshot,omitempty"`
}

func (q ResourceNeighborQuery) Valid() bool {
	if (q.Kind != "" && !ValidRelationKind(q.Kind)) || !q.Ref.Valid() || q.After < 0 || q.After > MaxResourceRelationCursor {
		return false
	}
	switch q.Direction {
	case "incoming":
		return q.Snapshot == ""
	case "outgoing":
		return q.After < MaxPagedResourceEdges &&
			((q.After == 0 && q.Snapshot == "") || (q.After > 0 && q.After%ResourceNeighborPageSize == 0 && snapshotToken.MatchString(q.Snapshot)))
	default:
		return false
	}
}

type ResourceNeighbor struct {
	Relation ResourceRelation   `json:"relation"`
	Resource ResourceProjection `json:"resource"`
}

type ResourceNeighborPage struct {
	Ref        ResourceRef        `json:"ref"`
	Direction  string             `json:"direction"`
	Items      []ResourceNeighbor `json:"items"`
	Next       int64              `json:"next"`
	Snapshot   string             `json:"snapshot"`
	Indexed    bool               `json:"indexed"`
	Supported  bool               `json:"supported"`
	Incomplete bool               `json:"incomplete"`
}

func (p ResourceNeighborPage) ValidFor(q ResourceNeighborQuery) bool {
	if !q.Valid() || p.Ref != q.Ref || p.Direction != q.Direction ||
		p.Indexed != (q.Direction == "incoming") || p.Items == nil || len(p.Items) > ResourceNeighborPageSize ||
		p.Next < 0 || p.Next > MaxResourceRelationCursor || (p.Next != 0 && p.Next <= q.After) {
		return false
	}
	if p.Indexed {
		if !p.Supported || p.Snapshot != "" {
			return false
		}
	} else {
		if !snapshotToken.MatchString(p.Snapshot) || (q.After != 0 && p.Snapshot != q.Snapshot) ||
			(p.Next != 0 && (p.Next != q.After+ResourceNeighborPageSize || p.Next >= MaxPagedResourceEdges)) {
			return false
		}
	}
	if !p.Supported && (len(p.Items) != 0 || p.Next != 0 || p.Incomplete) {
		return false
	}
	seen := map[ResourceRelation]bool{}
	for _, item := range p.Items {
		r := item.Relation
		if (q.Kind != "" && r.Kind != q.Kind) || !r.Valid() || !item.Resource.Valid() || seen[r] {
			return false
		}
		if p.Indexed {
			if r.Target != q.Ref || item.Resource.Ref != r.Source {
				return false
			}
		} else if r.Source != q.Ref || item.Resource.Ref != r.Target {
			return false
		}
		seen[r] = true
	}
	return true
}
