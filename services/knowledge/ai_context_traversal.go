package knowledge

import (
	"github.com/pavlith/milo/sdk/go/protocol"
)

// TraverseAIContext is a host-internal, read-only adapter to the existing
// graph engine. The approval grant and the host's current resource policy
// must both allow every endpoint before it can be resolved. Providers still
// enforce their own live domain authorization.
//
// A claimed grant can traverse only once. The result remains local and must
// pass context assembly and the guarded encoder before any disclosure.
func (s *Service) TraverseAIContext(access *AIContextAccess, authorize func(protocol.ResourceRef) bool) (AIContextResult, error) {
	if access == nil || !access.grant.active() || authorize == nil ||
		!access.grant.used.Load() || !access.grant.traversed.CompareAndSwap(false, true) {
		return AIContextResult{}, ErrAIContextAccess
	}
	q := access.grant.request
	allowed := func(ref protocol.ResourceRef) bool {
		return access.Allows(ref, AIContextMetadata) &&
			(q.Depth == 0 || access.Allows(ref, AIContextRelations)) && authorize(ref) &&
			access.Allows(ref, AIContextMetadata)
	}
	if !allowed(q.Seed) {
		return AIContextResult{}, ErrAIContextAccess
	}
	ctx := access.retrievalContext()
	graph, err := s.Graph(ctx, GraphRequest{
		Seed: q.Seed, Depth: q.Depth, Direction: q.Direction,
		MaxNodes: q.MaxNodes, MaxEdges: q.MaxEdges,
	}, allowed)
	if !access.grant.active() {
		return AIContextResult{}, ErrAIContextAccess
	}
	if err != nil {
		return AIContextResult{}, err
	}
	result := AIContextResult{
		Version: q.Version, Seed: graph.Seed, Nodes: graph.Nodes, Edges: graph.Edges,
		Truncated: graph.Truncated, Incomplete: graph.Incomplete, IncomingIndexed: graph.IncomingIndexed,
	}
	if contextProviderBudgetExhausted(ctx) { result.Truncated, result.Incomplete = true,true }
	if !result.ValidFor(q) {
		return AIContextResult{}, ErrInvalid
	}
	// Recheck every included endpoint, including the seed, against live
	// metadata. A changed or unavailable projection rejects the entire
	// result instead of returning stale metadata or disconnected edges.
	for _, node := range result.Nodes {
		ref := node.Resource.Ref
		if !allowed(ref) {
			return AIContextResult{}, ErrAIContextAccess
		}
		current, err := s.Resolve(verificationContext(ctx), ref)
		if !allowed(ref) {
			return AIContextResult{}, ErrAIContextAccess
		}
		if err != nil || current != node.Resource {
			return AIContextResult{}, ErrUnavailable
		}
	}
	// Authorization may change during the previous provider reads.
	for _, node := range result.Nodes {
		if !allowed(node.Resource.Ref) {
			return AIContextResult{}, ErrAIContextAccess
		}
	}
	if !access.grant.active() {
		return AIContextResult{}, ErrAIContextAccess
	}
	return result, nil
}
