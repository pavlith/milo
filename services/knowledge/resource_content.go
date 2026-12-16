package knowledge

import (
	"context"
	"slices"
	"sync/atomic"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type ContentResolver func(context.Context, protocol.ResourceContentRequest) (protocol.ResourceContent, error)

// AttachContent registers an explicitly opted-in, activation-bound provider.
// No index or metadata API implicitly grants content access.
func (o *Owner) AttachContent(resolve ContentResolver) error {
	s := o.service
	s.mu.Lock()
	defer s.mu.Unlock()
	if !o.active() || resolve == nil || o.content != nil {
		return ErrInvalid
	}
	o.content = resolve
	return nil
}

type contentGrant struct {
	request protocol.ResourceContentRequest
	ctx     context.Context
	cancel  context.CancelFunc
	used    atomic.Bool
}

// ContentApproval is a separate, native, one-use approval for one exact
// reference, revision and byte limit. Construct only after explicit user
// approval for the intended recipient. It is not registered as a model tool.
type ContentApproval struct{ grant *contentGrant }

func NewContentApproval(parent context.Context, q protocol.ResourceContentRequest, lifetime time.Duration) (*ContentApproval, error) {
	if parent == nil || !q.Valid() || lifetime <= 0 || lifetime > MaxAIContextLifetime {
		return nil, ErrInvalid
	}
	if parent.Err() != nil {
		return nil, ErrAIContextAccess
	}
	ctx, cancel := context.WithTimeout(parent, lifetime)
	q.Dependencies = slices.Clone(q.Dependencies)
	return &ContentApproval{grant: &contentGrant{request: q, ctx: ctx, cancel: cancel}}, nil
}

func (a *ContentApproval) Revoke() {
	if a != nil && a.grant != nil {
		a.grant.cancel()
	}
}

func (a *ContentApproval) Context() context.Context {
	if a != nil && a.grant != nil {
		return a.grant.ctx
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// ReadResourceContent never reads cached FTS text. A separate caller
// authorization and a live owner read are mandatory. The caller must keep
// the grant active through any later transport and separately budget JSON.
func (s *Service) ReadResourceContent(a *ContentApproval, q protocol.ResourceContentRequest, authorize func(protocol.ResourceRef) bool) (protocol.ResourceContent, error) {
	return s.readResourceContent(a.Context(),a,q,authorize)
}

func (s *Service) readResourceContent(parent context.Context,a *ContentApproval, q protocol.ResourceContentRequest, authorize func(protocol.ResourceRef) bool) (protocol.ResourceContent, error) {
	if parent.Err() != nil || a == nil || a.grant == nil || !q.Valid() || !sameContentRequest(q, a.grant.request) ||
		authorize == nil || a.Context().Err() != nil || !authorize(q.Ref) ||
		!a.grant.used.CompareAndSwap(false, true) {
		return protocol.ResourceContent{}, ErrAIContextAccess
	}
	s.mu.Lock()
	owner := s.owners[q.Ref.Owner]
	if owner == nil || !owner.active() || owner.content == nil {
		s.mu.Unlock()
		return protocol.ResourceContent{}, ErrUnavailable
	}
	read := owner.content
	s.mu.Unlock()
	readParent, cancel := context.WithCancel(parent)
	defer cancel()
	stop := context.AfterFunc(a.Context(),cancel)
	defer stop()
	ctx, done := owner.operation(readParent)
	defer done()
	current, err := s.Resolve(ctx, q.Ref)
	if err != nil {
		return protocol.ResourceContent{}, err
	}
	if current.Revision != q.Revision {
		return protocol.ResourceContent{}, ErrUnavailable
	}
	if ctx.Err() != nil || !authorize(q.Ref) {
		return protocol.ResourceContent{}, ErrAIContextAccess
	}
	if err := s.verifyContentDependencies(ctx, q.Dependencies, authorize); err != nil {
		return protocol.ResourceContent{}, err
	}
	if ctx.Err() != nil || !authorize(q.Ref) {
		return protocol.ResourceContent{}, ErrAIContextAccess
	}
	providerRequest := q
	providerRequest.Dependencies = slices.Clone(q.Dependencies)
	if err := reserveContextProviderCall(ctx,true); err != nil { return protocol.ResourceContent{},err }
	result, err := read(ctx, providerRequest)
	if err != nil {
		return protocol.ResourceContent{}, err
	}
	if !result.ValidFor(q) {
		return protocol.ResourceContent{}, ErrInvalid
	}
	for _, fragment := range result.Passages() {
		if err := s.verifyContentDependencies(ctx, fragment.Dependencies, authorize); err != nil {
			return protocol.ResourceContent{}, err
		}
	}
	if ctx.Err() != nil || !authorize(q.Ref) {
		return protocol.ResourceContent{}, ErrAIContextAccess
	}
	after, err := s.Resolve(ctx, q.Ref)
	if err != nil {
		return protocol.ResourceContent{}, err
	}
	if after != current {
		return protocol.ResourceContent{}, ErrUnavailable
	}
	if !authorize(q.Ref) {
		return protocol.ResourceContent{}, ErrAIContextAccess
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !owner.active() || ctx.Err() != nil || a.Context().Err() != nil {
		return protocol.ResourceContent{}, ErrUnavailable
	}
	return result, nil
}

func sameContentRequest(a, b protocol.ResourceContentRequest) bool {
	return a.Version == b.Version && a.Ref == b.Ref && a.Revision == b.Revision &&
		a.MaxBytes == b.MaxBytes && a.MaxFragments == b.MaxFragments && a.Query == b.Query && slices.Equal(a.Dependencies, b.Dependencies)
}

func (s *Service) verifyContentDependencies(ctx context.Context, dependencies []protocol.ResourceContentDependency, authorize func(protocol.ResourceRef) bool) error {
	for _, dependency := range dependencies {
		if ctx.Err() != nil || !authorize(dependency.Ref) {
			return ErrAIContextAccess
		}
		current, err := s.Resolve(ctx, dependency.Ref)
		if err != nil || current.Revision != dependency.Revision {
			return ErrUnavailable
		}
		if ctx.Err() != nil || !authorize(dependency.Ref) {
			return ErrAIContextAccess
		}
	}
	return nil
}
