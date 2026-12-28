package graph

import (
	"context"
	"errors"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const backlinkPageSize = 8

// BacklinkPage is a verified subset of indexed incoming candidates, not a
// complete reverse search of all domain stores. Unavailable candidates are
// omitted and flagged as incomplete. Next continues the index scan.
type BacklinkPage struct {
	Items      []Neighbor `json:"items"`
	Next       int64      `json:"next"`
	Incomplete bool       `json:"incomplete"`
}

// Backlinks checks the seed and each candidate's source authorization and
// live domain snapshot. It never uses a cached title or assumes that an
// existing endpoint proves that an edge still exists. It is read-only.
func (s *Service) Backlinks(parent context.Context, ref protocol.ResourceRef, after int64, authorize func(protocol.ResourceRef) bool) (BacklinkPage, error) {
	return s.backlinks(parent, ref, after, "", authorize)
}
func (s *Service) backlinks(parent context.Context, ref protocol.ResourceRef, after int64, kind string, authorize func(protocol.ResourceRef) bool) (BacklinkPage, error) {
	if !ref.Valid() || after < 0 || authorize == nil {
		return BacklinkPage{}, ErrInvalid
	}
	if !authorize(ref) {
		return BacklinkPage{}, ErrOwner
	}
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	if _, err := s.resolveIndexed(ctx, ref); err != nil {
		return BacklinkPage{}, err
	}
	candidates, err := s.Relations(ctx, ref, Incoming, after, backlinkPageSize)
	if err != nil {
		return BacklinkPage{}, err
	}
	page := BacklinkPage{Items: []Neighbor{}, Next: candidates.Next}
	for _, edge := range candidates.Items {
		if err := ctx.Err(); err != nil {
			return BacklinkPage{}, err
		}
		if kind != "" && edge.Kind != kind {
			continue
		}
		if !authorize(edge.Source) {
			page.Incomplete = true
			continue
		}
		resource, found, err := s.verifyBacklink(ctx, edge)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			page.Incomplete = true
			continue
		}
		if found {
			page.Items = append(page.Items, Neighbor{Kind: edge.Kind, Resource: resource})
		}
	}
	// The selected target must still be live when the operation completes.
	if _, err := s.resolveIndexed(ctx, ref); err != nil {
		return BacklinkPage{}, err
	}
	return page, nil
}

func (s *Service) verifyBacklink(parent context.Context, edge Relation) (Resource, bool, error) {
	s.mu.Lock()
	owner := s.owners[edge.Source.Owner]
	if owner == nil || !owner.active() || (owner.relations == nil && owner.pages == nil) {
		s.mu.Unlock()
		return Resource{}, false, ErrUnavailable
	}
	s.mu.Unlock()
	ctx, cancel := owner.operation(parent)
	defer cancel()
	resource, err := owner.resolve(ctx, edge.Source)
	if err != nil {
		return Resource{}, false, err
	}
	if resource.Ref != edge.Source || !resource.valid() {
		return Resource{}, false, ErrInvalid
	}
	if resource.IndexExcluded {
		return Resource{}, false, ErrNotFound
	}
	snapshot, err := owner.readRelations(ctx, resource)
	if err != nil {
		return Resource{}, false, err
	}
	if owner.pages != nil {
		current, err := owner.resolve(ctx, edge.Source)
		if err != nil {
			return Resource{}, false, err
		}
		if current.Ref != resource.Ref || !current.valid() || current.Revision != resource.Revision {
			return Resource{}, false, ErrUnavailable
		}
	}
	found := false
	seen := make(map[Relation]bool, len(snapshot.Edges))
	for _, item := range snapshot.Edges {
		r := item.Relation(snapshot.Source)
		if !r.Valid() || seen[r] {
			return Resource{}, false, ErrInvalid
		}
		seen[r] = true
		if r == edge {
			found = true
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !owner.active() {
		return Resource{}, false, ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return Resource{}, false, err
	}
	return resource, found, nil
}
