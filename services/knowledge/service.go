// Package knowledge owns local, explicitly published resource projections.
// Domain records and authorization remain with their providers.
package knowledge

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"time"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const ID = "knowledge"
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
	dir    string
	mu     sync.Mutex
	ctx    context.Context
	store  *store
	owners map[string]*Owner
	indexSlots chan struct{}
}

// New receives an absolute host-owned data directory, not a plugin path.
func New(dir string) *Service {
	return &Service{dir: dir, owners: make(map[string]*Owner), indexSlots: make(chan struct{}, 2)}
}

func (s *Service) Definition() lifecycle.Definition {
	return lifecycle.Definition{ID: ID, Start: s.start, Stop: s.stop}
}

func (s *Service) start(ctx context.Context, _ *lifecycle.Scope) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !filepath.IsAbs(s.dir) || s.store != nil {
		return ErrInvalid
	}
	db, err := openStore(ctx, s.dir)
	if err != nil {
		return err
	}
	s.store, s.ctx = db, ctx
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
	db := s.store.db
	s.store = nil
	return db.Close()
}

func (s *Service) running() bool {
	return s.store != nil && s.ctx != nil && s.ctx.Err() == nil
}
