package knowledge

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	MaxAIContextLifetime   = time.Minute
	MaxAIContextScopeTypes = 16
)

var ErrAIContextAccess = errors.New("AI resource context access denied")

type AIContextAccessKind string

const (
	AIContextMetadata  AIContextAccessKind = "metadata"
	AIContextRelations AIContextAccessKind = "relations"
	AIContextContent   AIContextAccessKind = "content"
)

// AIContextTypeScope matches one exact owner/type pair, never a wildcard.
type AIContextTypeScope struct {
	Owner string
	Type  string
}

// AIContextScope is supplied by the trusted approval controller, not the
// model. The approved seed is implicit; all other resources must match an
// explicitly approved ref or exact owner/type pair. No transitive grants.
type AIContextScope struct {
	Refs  []protocol.ResourceRef
	Types []AIContextTypeScope
}

type aiContextGrant struct {
	request          AIContextRequest
	refs             map[protocol.ResourceRef]bool
	types            map[AIContextTypeScope]bool
	ctx              context.Context
	retrieval        context.Context
	budget           *providerBudget
	started          time.Time
	cancel           context.CancelFunc
	used             atomic.Bool
	traversed        atomic.Bool
	contentAssembled atomic.Bool
}

// AIContextPolicy is an ephemeral, single-operation approval. A copied
// handle shares the same consumed state and cancellation lifetime.
type AIContextPolicy struct {
	grant *aiContextGrant
}

// NewAIContextPolicy must be called only after trusted user approval of the
// exact request and scope. No model-facing or plugin-facing constructor is
// registered. Scope is copied; subsequent caller mutation cannot widen it.
// This grant is independent of the owning provider's live authorization.
func NewAIContextPolicy(parent context.Context, approved AIContextRequest, scope AIContextScope, lifetime time.Duration) (*AIContextPolicy, error) {
	if parent == nil || !approved.Valid() || lifetime <= 0 || lifetime > MaxAIContextLifetime ||
		len(scope.Refs) > MaxAIContextNodes || len(scope.Types) > MaxAIContextScopeTypes {
		return nil, ErrInvalid
	}
	if parent.Err() != nil {
		return nil, ErrAIContextAccess
	}
	refs := make(map[protocol.ResourceRef]bool, len(scope.Refs)+1)
	for _, ref := range scope.Refs {
		if !ref.Valid() || refs[ref] {
			return nil, ErrInvalid
		}
		refs[ref] = true
	}
	refs[approved.Seed] = true
	types := make(map[AIContextTypeScope]bool, len(scope.Types))
	for _, pair := range scope.Types {
		if !(protocol.ResourceRef{Owner: pair.Owner, Type: pair.Type, ID: "scope"}).Valid() || types[pair] {
			return nil, ErrInvalid
		}
		types[pair] = true
	}
	ctx, cancel := context.WithTimeout(parent, lifetime)
	budget := &providerBudget{}
	retrieval, stopRetrieval := context.WithTimeout(context.WithValue(ctx,providerBudgetKey{},budget),MaxContextRetrievalTime)
	g := &aiContextGrant{request: approved, refs: refs, types: types, ctx: ctx, retrieval: retrieval,
		budget: budget, started: time.Now(), cancel: func() { stopRetrieval(); cancel() }}
	if !g.active() {
		g.cancel()
		return nil, ErrAIContextAccess
	}
	return &AIContextPolicy{grant: g}, nil
}

func (g *aiContextGrant) active() bool {
	if g == nil || g.ctx.Err() != nil {
		return false
	}
	deadline, ok := g.ctx.Deadline()
	return ok && time.Now().Before(deadline)
}

// Begin binds the grant to exactly one execution of the approved request.
// A changed request cannot consume or expand the grant.
func (p *AIContextPolicy) Begin(request AIContextRequest) (*AIContextAccess, error) {
	if p == nil || !p.grant.active() || request != p.grant.request ||
		!p.grant.used.CompareAndSwap(false, true) {
		return nil, ErrAIContextAccess
	}
	if !p.grant.active() {
		return nil, ErrAIContextAccess
	}
	return &AIContextAccess{grant: p.grant}, nil
}

// Revoke cancels an active operation and invalidates unused approval.
func (p *AIContextPolicy) Revoke() {
	if p != nil && p.grant != nil {
		p.grant.cancel()
	}
}

// AIContextAccess is the internal handle for one approved operation.
type AIContextAccess struct {
	grant *aiContextGrant
}

// Context must be the parent of all retrieval calls made for this grant.
// An invalid handle yields an already-cancelled context.
func (a *AIContextAccess) Context() context.Context {
	if a != nil && a.grant != nil {
		return a.grant.ctx
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// Allows is a scope and lifetime check, not a substitute for provider
// authorization or traversal bounds. An explicitly approved positive
// depth enables relations. Text requires a separate content approval.
func (a *AIContextAccess) Allows(ref protocol.ResourceRef, kind AIContextAccessKind) bool {
	if a == nil || !a.grant.active() || !ref.Valid() {
		return false
	}
	if kind != AIContextMetadata && (kind != AIContextRelations || a.grant.request.Depth == 0) {
		return false
	}
	return a.grant.refs[ref] || a.grant.types[AIContextTypeScope{Owner: ref.Owner, Type: ref.Type}]
}

func (a *AIContextAccess) Close() {
	if a != nil && a.grant != nil {
		a.grant.cancel()
	}
}

// Encode rechecks the full result scope and the actual wire budget. No
// unauthorized endpoint is serialized for disclosure. This is not a
// transport: the caller still owns final recipient/session checks and
// must not send buffered bytes after the grant is revoked or expired.
func (a *AIContextAccess) Encode(result AIContextResult) ([]byte, error) {
	if a == nil || !a.grant.active() || a.retrievalContext().Err() != nil {
		return nil, ErrAIContextAccess
	}
	if !result.ValidFor(a.grant.request) {
		return nil, ErrInvalid
	}
	for _, node := range result.Nodes {
		if !a.Allows(node.Resource.Ref, AIContextMetadata) {
			return nil, ErrAIContextAccess
		}
	}
	for _, edge := range result.Edges {
		if !a.Allows(edge.Source, AIContextRelations) || !a.Allows(edge.Target, AIContextRelations) {
			return nil, ErrAIContextAccess
		}
	}
	data, err := EncodeAIContext(a.grant.request, result)
	if err != nil {
		return nil, err
	}
	if !a.grant.active() {
		return nil, ErrAIContextAccess
	}
	return data, nil
}
