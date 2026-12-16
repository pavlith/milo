package knowledge

import (
	"context"
	"errors"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type RelationResolver func(context.Context, protocol.ResourceRef) (protocol.ResourceRelations, error)

type Neighbor struct {
	Kind     string   `json:"kind"`
	Resource Resource `json:"resource"`
}

// Inspection contains only live, authorized reads from this operation.
// It is not a globally consistent snapshot or a complete backlink list.
type Inspection struct {
	Resource           Resource   `json:"resource"`
	RelationsSupported bool       `json:"relationsSupported"`
	RelationsLoaded    bool       `json:"relationsLoaded"`
	Outgoing           []Neighbor `json:"outgoing"`
}

// Inspect refreshes a selected resource and optionally its live outgoing
// relations. A trusted local caller must authorize the seed and each target.
// Nothing is returned from stale projections when a provider fails.
func (s *Service) Inspect(parent context.Context, ref protocol.ResourceRef, includeRelations bool, authorize func(protocol.ResourceRef) bool) (Inspection, error) {
	return s.inspect(parent, ref, includeRelations, false, authorize)
}

// RefreshRelations reconciles one complete provider-owned outgoing snapshot.
// Cross-provider reads are not a distributed transaction. The index is a
// candidate cache and must be checked live before any later disclosure.
func (s *Service) RefreshRelations(parent context.Context, ref protocol.ResourceRef, authorize func(protocol.ResourceRef) bool) error {
	_, err := s.inspect(parent, ref, true, true, authorize)
	return err
}

func (s *Service) inspect(parent context.Context, ref protocol.ResourceRef, includeRelations, requireRelations bool, authorize func(protocol.ResourceRef) bool) (Inspection, error) {
	if !ref.Valid() || authorize == nil {
		return Inspection{}, ErrInvalid
	}
	if !authorize(ref) {
		return Inspection{}, ErrOwner
	}
	s.mu.Lock()
	owner := s.owners[ref.Owner]
	if owner == nil || !owner.active() {
		s.mu.Unlock()
		return Inspection{}, ErrUnavailable
	}
	supported := owner.relations != nil || owner.pages != nil
	s.mu.Unlock()
	if requireRelations && !supported {
		return Inspection{}, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	stop := context.AfterFunc(owner.ctx, cancel)
	defer stop()
	select {
	case owner.snapshotGate <- struct{}{}:
		defer func() { <-owner.snapshotGate }()
	case <-ctx.Done():
		return Inspection{}, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return Inspection{}, err
	}
	resource, err := s.Refresh(ctx, ref)
	if err != nil {
		return Inspection{}, err
	}
	result := Inspection{Resource: resource, RelationsSupported: supported, Outgoing: []Neighbor{}}
	if !includeRelations || !supported {
		return result, nil
	}
	snapshot, err := owner.readRelations(ctx, resource)
	if err != nil {
		return Inspection{}, err
	}
	edges := make([]Relation, 0, len(snapshot.Edges))
	seen := make(map[Relation]bool, len(snapshot.Edges))
	for _, edge := range snapshot.Edges {
		r := Relation{Source: ref, Target: edge.Target, Kind: edge.Kind}
		if !r.valid() || seen[r] {
			return Inspection{}, ErrInvalid
		}
		seen[r] = true
		if !authorize(r.Target) {
			return Inspection{}, ErrOwner
		}
		edges = append(edges, r)
	}
	live := make([]Relation, 0, len(edges))
	for _, edge := range edges {
		target, err := s.Refresh(ctx, edge.Target)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return Inspection{}, err
		}
		live = append(live, edge)
		result.Outgoing = append(result.Outgoing, Neighbor{Kind: edge.Kind, Resource: target})
	}
	if owner.pages != nil {
		// Target resolution may take time. Recheck the source revision
		// before publishing; the cache is still not a distributed transaction.
		current, err := s.Resolve(ctx, ref)
		if err != nil {
			return Inspection{}, err
		}
		if current.Revision != resource.Revision {
			return Inspection{}, ErrUnavailable
		}
	}
	if err := owner.withStore(ctx, func(ctx context.Context, db *store) error {
		return db.replaceProjected(ctx, ref, live)
	}); err != nil {
		return Inspection{}, err
	}
	result.RelationsLoaded = true
	return result, nil
}
