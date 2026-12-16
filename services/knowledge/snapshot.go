package knowledge

import (
	"context"
	"errors"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type RelationResolver func(context.Context, protocol.ResourceRef) (protocol.ResourceRelations, error)

// RefreshRelations reconciles one complete provider-owned outgoing snapshot.
// Trusted callers supply explicit authorization for the seed and each target.
// No plugin/AI bridge calls this method. A denied or unavailable endpoint
// aborts replacement; only authoritative missing endpoints are omitted.
// Cross-provider reads are not a distributed transaction. The index is a
// candidate cache and must be checked live before any later disclosure.
func (s *Service) RefreshRelations(parent context.Context, ref protocol.ResourceRef, authorize func(protocol.ResourceRef) bool) error {
	if !ref.Valid() || authorize == nil {
		return ErrInvalid
	}
	if !authorize(ref) {
		return ErrOwner
	}
	s.mu.Lock()
	owner := s.owners[ref.Owner]
	if owner == nil || !owner.active() || owner.relations == nil {
		s.mu.Unlock()
		return ErrUnavailable
	}
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	stop := context.AfterFunc(owner.ctx, cancel)
	defer stop()
	select {
	case owner.snapshotGate <- struct{}{}:
		defer func() { <-owner.snapshotGate }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := s.Refresh(ctx, ref); err != nil {
		return err
	}
	readCtx, finish := owner.operation(ctx)
	snapshot, err := owner.relations(readCtx, ref)
	readErr := readCtx.Err()
	finish()
	if readErr != nil {
		return readErr
	}
	if err != nil {
		return err
	}
	if snapshot.Source != ref || snapshot.Edges == nil || len(snapshot.Edges) > protocol.MaxResourceEdges {
		return ErrInvalid
	}
	edges := make([]Relation, 0, len(snapshot.Edges))
	seen := make(map[Relation]bool, len(snapshot.Edges))
	for _, edge := range snapshot.Edges {
		r := Relation{Source: ref, Target: edge.Target, Kind: edge.Kind}
		if !r.valid() || seen[r] {
			return ErrInvalid
		}
		seen[r] = true
		if !authorize(r.Target) {
			return ErrOwner
		}
		edges = append(edges, r)
	}
	live := make([]Relation, 0, len(edges))
	for _, edge := range edges {
		if _, err := s.Refresh(ctx, edge.Target); errors.Is(err, ErrNotFound) {
			continue
		} else if err != nil {
			return err
		}
		live = append(live, edge)
	}
	return owner.withStore(ctx, func(ctx context.Context, db *store) error {
		return db.replaceProjected(ctx, ref, live)
	})
}
