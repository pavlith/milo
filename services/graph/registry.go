package graph

import (
	"context"
	"errors"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Owner is an activation-bound capability for trusted native callers.
// It cannot be constructed or obtained through the plugin wire protocol.
type Owner struct {
	service *Service
	id      string
	ctx     context.Context
	cancel  context.CancelFunc
	resolve Resolver
	refresh chan struct{}
	relations RelationResolver
	pages RelationPageResolver
	snapshotGate chan struct{}
	searchContent SearchContentResolver
	content ContentResolver
	indexChanges IndexChangesResolver
}

// AttachOwner is for trusted composition code only. The caller must bind the
// owner to an authenticated module or plugin activation, never request JSON.
func (s *Service) AttachOwner(scope *lifecycle.Scope, id string, resolve Resolver) (*Owner, error) {
	return s.AttachProvider(scope, id, resolve, nil)
}

// AttachProvider adds an optional complete outgoing relation reader.
func (s *Service) AttachProvider(scope *lifecycle.Scope, id string, resolve Resolver, relations RelationResolver) (*Owner, error) {
	return s.attachProvider(scope, id, resolve, relations, nil)
}

// AttachPagedProvider opts into bounded, revision-pinned pages.
func (s *Service) AttachPagedProvider(scope *lifecycle.Scope, id string, resolve Resolver, pages RelationPageResolver) (*Owner, error) {
	if pages == nil {
		return nil, ErrInvalid
	}
	return s.attachProvider(scope, id, resolve, nil, pages)
}

func (s *Service) attachProvider(scope *lifecycle.Scope, id string, resolve Resolver, relations RelationResolver, pages RelationPageResolver) (*Owner, error) {
	if scope == nil || resolve == nil || !(protocol.ResourceRef{Owner: id, Type: "resource", ID: "1"}).Valid() {
		return nil, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running() || s.owners[id] != nil {
		return nil, ErrUnavailable
	}
	ctx, cancel := context.WithCancel(s.ctx)
	owner := &Owner{service: s, id: id, ctx: ctx, cancel: cancel, resolve: resolve, refresh: make(chan struct{}, 1), relations: relations, pages: pages, snapshotGate: make(chan struct{}, 1)}
	if err := scope.Add(func(context.Context) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		cancel()
		if s.owners[id] == owner {
			delete(s.owners, id)
		}
		return nil
	}); err != nil {
		cancel()
		return nil, err
	}
	s.owners[id] = owner
	return owner, nil
}

func (o *Owner) active() bool {
	return o.service.running() && o.ctx.Err() == nil && o.service.owners[o.id] == o
}

func (o *Owner) check(ref protocol.ResourceRef) error {
	if !ref.Valid() {
		return ErrInvalid
	}
	if ref.Owner != o.id {
		return ErrOwner
	}
	return nil
}

func (o *Owner) operation(parent context.Context) (context.Context, func()) {
	ctx, cancel := context.WithTimeout(parent, operationTimeout)
	stop := context.AfterFunc(o.ctx, cancel)
	if o.ctx.Err() != nil {
		cancel()
	}
	return ctx, func() { stop(); cancel() }
}

// Publish updates an explicitly selected minimal projection. No source body
// or credentials are accepted. Callers must publish in domain commit order.
func (o *Owner) Publish(ctx context.Context, resource Resource) error {
	if err := o.check(resource.Ref); err != nil {
		return err
	}
	if !resource.valid() {
		return ErrInvalid
	}
	return o.withStore(ctx, func(ctx context.Context, db *store) error {
		if resource.IndexExcluded {
			return db.remove(ctx, resource.Ref)
		}
		return db.put(ctx, resource)
	})
}

// Projection returns cached metadata to its owner only. It is not proof of
// live existence or authorization and must not be used as AI context.
func (o *Owner) Projection(ctx context.Context, ref protocol.ResourceRef) (Resource, error) {
	if err := o.check(ref); err != nil {
		return Resource{}, err
	}
	var result Resource
	err := o.withStore(ctx, func(ctx context.Context, db *store) error {
		var err error
		result, err = db.get(ctx, ref)
		return err
	})
	return result, err
}

// Remove is idempotent and removes the owner's cached projection.
func (o *Owner) Remove(ctx context.Context, ref protocol.ResourceRef) error {
	if err := o.check(ref); err != nil {
		return err
	}
	return o.withStore(ctx, func(ctx context.Context, db *store) error {
		return db.remove(ctx, ref)
	})
}

func (o *Owner) withStore(parent context.Context, run func(context.Context, *store) error) error {
	ctx, cancel := o.operation(parent)
	defer cancel()
	s := o.service
	s.mu.Lock()
	defer s.mu.Unlock()
	if !o.active() {
		return ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return run(ctx, s.store)
}

// Resolve is reserved for trusted native consumers that have separately
// authorized the requested access. The provider rechecks its domain policy.
// The callback runs outside the registry lock; stale activations are rejected.
func (s *Service) Resolve(parent context.Context, ref protocol.ResourceRef) (Resource, error) {
	return s.resolve(parent, ref, false)
}

func (s *Service) resolveIndexed(ctx context.Context, ref protocol.ResourceRef) (Resource, error) {
	resource, err := s.Resolve(ctx, ref)
	if resource.IndexExcluded {
		return Resource{}, ErrNotFound
	}
	return resource, err
}

// Refresh reconciles a selected projection with its live provider. Only a
// missing or explicitly excluded resource is removed with its index edges.
// Trusted callers authorize the selection before calling. Providers must
// not publish out-of-order concurrent updates to the same projection.
func (s *Service) Refresh(parent context.Context, ref protocol.ResourceRef) (Resource, error) {
	return s.resolve(parent, ref, true)
}

func (s *Service) resolve(parent context.Context, ref protocol.ResourceRef, refresh bool) (Resource, error) {
	if !ref.Valid() {
		return Resource{}, ErrInvalid
	}
	s.mu.Lock()
	owner := s.owners[ref.Owner]
	if owner == nil || !owner.active() {
		s.mu.Unlock()
		return Resource{}, ErrUnavailable
	}
	s.mu.Unlock()
	ctx, cancel := owner.operation(parent)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return Resource{}, err
	}
	if refresh {
		select {
		case owner.refresh <- struct{}{}:
			defer func() { <-owner.refresh }()
		case <-ctx.Done():
			return Resource{}, ctx.Err()
		}
		if err := ctx.Err(); err != nil {
			return Resource{}, err
		}
	}
	if err := reserveContextProviderCall(ctx,false); err != nil { return Resource{},err }
	result, err := owner.resolve(ctx, ref)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !owner.active() {
		return Resource{}, ErrUnavailable
	}
	if ctx.Err() != nil {
		return Resource{}, ctx.Err()
	}
	if err != nil {
		if refresh && errors.Is(err, ErrNotFound) {
			if removeErr := s.store.remove(ctx, ref); removeErr != nil {
				return Resource{}, removeErr
			}
		}
		return Resource{}, err
	}
	if result.Ref != ref || !result.valid() {
		return Resource{}, ErrInvalid
	}
	if refresh {
		if result.IndexExcluded {
			if err := s.store.remove(ctx, ref); err != nil {
				return Resource{}, err
			}
			return Resource{}, ErrNotFound
		}
		if err := s.store.put(ctx, result); err != nil {
			return Resource{}, err
		}
	}
	return result, nil
}
