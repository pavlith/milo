package knowledge

import (
	"context"
	"regexp"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const MaxRelationPage = 100

// Relation describes a directed, source-owner-published edge. Kind is a
// provider-defined predicate, not a permission or an executable action.
type Relation struct {
	Source protocol.ResourceRef `json:"source"`
	Target protocol.ResourceRef `json:"target"`
	Kind   string               `json:"kind"`
}

var relationKind = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

func (r Relation) valid() bool {
	return r.Source.Valid() && r.Target.Valid() && r.Source != r.Target && relationKind.MatchString(r.Kind)
}

// Link publishes an edge between two existing resource projections.
// Only the source owner may publish its outgoing edges. It must have
// separately authorized use of the target and verified its domain link.
func (o *Owner) Link(ctx context.Context, relation Relation) error {
	if err := o.check(relation.Source); err != nil {
		return err
	}
	if !relation.valid() {
		return ErrInvalid
	}
	return o.withStore(ctx, func(ctx context.Context, db *store) error {
		return db.link(ctx, relation)
	})
}

// Unlink is idempotent and can only remove an edge owned by the caller.
func (o *Owner) Unlink(ctx context.Context, relation Relation) error {
	if err := o.check(relation.Source); err != nil {
		return err
	}
	if !relation.valid() {
		return ErrInvalid
	}
	return o.withStore(ctx, func(ctx context.Context, db *store) error {
		return db.unlink(ctx, relation)
	})
}

type Direction string

const (
	Outgoing Direction = "outgoing"
	Incoming Direction = "incoming"
)

// RelationPage contains index candidates only, not authorized live data.
// Next is an opaque local row cursor; zero indicates the end of the page.
type RelationPage struct {
	Items []Relation `json:"items"`
	Next  int64      `json:"next"`
}

// Relations is a trusted-native index operation, not a plugin or AI API.
// Callers must authorize the seed and separately resolve and authorize
// every endpoint before exposing any candidate, including its existence.
// Inactive providers and stale projections may remain in this index.
func (s *Service) Relations(parent context.Context, ref protocol.ResourceRef, direction Direction, after int64, limit int) (RelationPage, error) {
	if !ref.Valid() || (direction != Outgoing && direction != Incoming) ||
		after < 0 || limit < 1 || limit > MaxRelationPage {
		return RelationPage{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(parent, operationTimeout)
	defer cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running() {
		return RelationPage{}, ErrUnavailable
	}
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	if err := s.ctx.Err(); err != nil {
		return RelationPage{}, ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return RelationPage{}, err
	}
	return s.store.relations(ctx, ref, direction, after, limit)
}
