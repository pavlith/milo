// Package graph owns local, explicitly published resource projections.
// Domain records and authorization remain with their providers.
package graph

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
	"github.com/pavlith/milo/services/data/native"
)

const ID = "graph"
const operationTimeout = 2 * time.Second

var (
	ErrUnavailable = errors.New("knowledge service or provider unavailable")
	ErrInvalid     = errors.New("invalid knowledge resource")
	ErrNotFound    = errors.New("knowledge resource not found")
	ErrOwner       = errors.New("knowledge resource owner mismatch")
)

// Resource is a minimal, rebuildable projection, not a domain record.
// Revision is an opaque provider token, not a globally ordered counter.
type Resource protocol.ResourceProjection

func (r Resource) valid() bool {
	return protocol.ResourceProjection(r).Valid()
}

// Resolver must check live existence and authorization in the owning domain.
// It must respect cancellation. No cached projection is returned on failure.
type Resolver func(context.Context, protocol.ResourceRef) (Resource, error)

type Service struct {
	repo       *native.Repository
	catalog    *data.Service
	mu         sync.Mutex
	ctx        context.Context
	store      *store
	owners     map[string]*Owner
	indexSlots chan struct{}
}

func New(catalog *data.Service) (*Service, error) {
	repo, err := catalog.Register(native.Schema{Owner: ID, Namespace: "knowledge", Tables: []string{"resources", "relations", "search_documents", "search_fts", "index_checkpoints"}, Baseline: schema + relationSchema + searchSchema + indexingSchema, Migrations: []string{dataReferenceKindMigration}})
	if err != nil {
		return nil, err
	}
	return &Service{catalog: catalog, repo: repo, owners: make(map[string]*Owner), indexSlots: make(chan struct{}, 2)}, nil
}

func (s *Service) Definition() lifecycle.Definition {
	return lifecycle.Definition{ID: ID, Dependencies: []string{data.ID}, Start: s.start, Stop: s.stop}
}

func (s *Service) start(ctx context.Context, scope *lifecycle.Scope) error {
	s.mu.Lock()
	if !s.repo.Ready() || s.store != nil {
		s.mu.Unlock()
		return ErrInvalid
	}
	s.store, s.ctx = &store{db: s.repo}, ctx
	s.mu.Unlock()
	if err := s.registerData(scope, s.catalog); err != nil {
		return errors.Join(err, s.stop(ctx))
	}
	return nil
}

func (s *Service) stop(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, owner := range s.owners {
		owner.cancel()
		delete(s.owners, id)
	}
	s.ctx = nil
	if s.store == nil {
		return nil
	}
	s.store = nil
	return nil
}

func (s *Service) running() bool {
	return s.store != nil && s.ctx != nil && s.ctx.Err() == nil
}
