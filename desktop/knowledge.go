package desktop

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/pavlith/milo/sdk/go/protocol"
	knowledge "github.com/pavlith/milo/services/graph"
)

// KnowledgeInspect is a trusted Workbench-only operation. The local user
// selects a canonical resource and optionally authorizes reading its direct
// outgoing domain links. No plugin RPC or agent action delegates to this.
func (h *Host) KnowledgeInspect(ctx context.Context, uri string, includeRelations bool) (string, error) {
	if h.knowledge == nil || h.stopping.Load() {
		return "", knowledge.ErrUnavailable
	}
	ref, err := protocol.ParseResourceRef(uri)
	if err != nil {
		return "", knowledge.ErrInvalid
	}
	// The Desktop workbench runs under the local user's identity. Limit the
	// grant to this selection and, only if explicitly requested, its direct
	// provider-declared targets. The source provider checks live existence.
	result, err := h.knowledge.Inspect(ctx, ref, includeRelations, func(candidate protocol.ResourceRef) bool {
		return candidate.Valid() && (candidate == ref || includeRelations)
	})
	if err != nil {
		// Avoid disclosing raw plugin/SQL diagnostics through the UI bridge.
		switch {
		case errors.Is(err, knowledge.ErrNotFound):
			return "", knowledge.ErrNotFound
		case errors.Is(err, knowledge.ErrInvalid):
			return "", knowledge.ErrInvalid
		case errors.Is(err, context.Canceled):
			return "", context.Canceled
		default:
			return "", knowledge.ErrUnavailable
		}
	}
	raw, err := json.Marshal(result)
	return string(raw), err
}

// KnowledgeBacklinks verifies indexed incoming links for an explicitly
// selected local resource. It is not a complete scan of plugin databases.
func (h *Host) KnowledgeBacklinks(ctx context.Context, uri string, after int64) (string, error) {
	if h.knowledge == nil || h.stopping.Load() {
		return "", knowledge.ErrUnavailable
	}
	ref, err := protocol.ParseResourceRef(uri)
	if err != nil || after < 0 {
		return "", knowledge.ErrInvalid
	}
	result, err := h.knowledge.Backlinks(ctx, ref, after, func(candidate protocol.ResourceRef) bool {
		return candidate.Valid()
	})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", context.Canceled
		}
		return "", knowledge.ErrUnavailable
	}
	raw, err := json.Marshal(result)
	return string(raw), err
}

// KnowledgeGraph is a bounded local-user Workbench query, not a plugin or
// agent RPC. All endpoints are resolved by their live owning providers.
func (h *Host) KnowledgeGraph(ctx context.Context, uri string, depth int, direction string, maxNodes, maxEdges int) (string, error) {
	if h.knowledge == nil || h.stopping.Load() {
		return "", knowledge.ErrUnavailable
	}
	ref, err := protocol.ParseResourceRef(uri)
	if err != nil {
		return "", knowledge.ErrInvalid
	}
	result, err := h.knowledge.Graph(ctx, knowledge.GraphRequest{
		Seed: ref, Depth: depth, Direction: knowledge.Direction(direction),
		MaxNodes: maxNodes, MaxEdges: maxEdges,
	}, func(candidate protocol.ResourceRef) bool {
		return candidate.Valid()
	})
	if err != nil {
		switch {
		case errors.Is(err, knowledge.ErrNotFound):
			return "", knowledge.ErrNotFound
		case errors.Is(err, knowledge.ErrInvalid):
			return "", knowledge.ErrInvalid
		case errors.Is(err, context.Canceled):
			return "", context.Canceled
		default:
			return "", knowledge.ErrUnavailable
		}
	}
	raw, err := json.Marshal(result)
	return string(raw), err
}

// KnowledgeGlobalGraph is a bounded, local-user Workbench index query.
// It is not a complete scan of plugin databases or an agent endpoint.
func (h *Host) KnowledgeGlobalGraph(ctx context.Context, after string) (string, error) {
	if h.knowledge == nil || h.stopping.Load() {
		return "", knowledge.ErrUnavailable
	}
	page, err := h.knowledge.GlobalGraph(ctx, after, func(ref protocol.ResourceRef) bool {
		return ref.Valid()
	})
	if err != nil {
		switch {
		case errors.Is(err, knowledge.ErrInvalid):
			return "", knowledge.ErrInvalid
		case errors.Is(err, context.Canceled):
			return "", context.Canceled
		default:
			return "", knowledge.ErrUnavailable
		}
	}
	raw, err := json.Marshal(page)
	return string(raw), err
}

// KnowledgeSearch searches the local, revision-verified full-text index.
func (h *Host) KnowledgeSearch(ctx context.Context, query string, limit int) (string, error) {
	if h.knowledge == nil || h.stopping.Load() {
		return "", knowledge.ErrUnavailable
	}
	result, err := h.knowledge.SearchFullText(ctx, query, limit, func(ref protocol.ResourceRef) bool { return ref.Valid() })
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", context.Canceled
		}
		if errors.Is(err, knowledge.ErrInvalid) {
			return "", knowledge.ErrInvalid
		}
		return "", knowledge.ErrUnavailable
	}
	raw, err := json.Marshal(result)
	return string(raw), err
}

// KnowledgeSearchTitles discovers live metadata for Agent search without consulting bodies.
func (h *Host) KnowledgeSearchTitles(ctx context.Context, query string, limit int) (string, error) {
	if h.knowledge == nil || h.stopping.Load() {
		return "", knowledge.ErrUnavailable
	}
	result, err := h.knowledge.SearchTitles(ctx, query, limit, protocol.ResourceRef.Valid)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(result)
	return string(raw), err
}

// KnowledgeIndexContent explicitly refreshes selected provider-approved text.
func (h *Host) KnowledgeIndexContent(ctx context.Context, uri string) (bool, error) {
	if h.knowledge == nil || h.stopping.Load() {
		return false, knowledge.ErrUnavailable
	}
	ref, err := protocol.ParseResourceRef(uri)
	if err != nil {
		return false, knowledge.ErrInvalid
	}
	supported, err := h.knowledge.RefreshSearchContent(ctx, ref, func(candidate protocol.ResourceRef) bool { return candidate == ref })
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return false, context.Canceled
		}
		return false, knowledge.ErrUnavailable
	}
	return supported, nil
}

// KnowledgeGraphSearch is an explicit Workbench-only one-hop expansion of
// verified text matches. It does not grant agent access or write the index.
func (h *Host) KnowledgeGraphSearch(ctx context.Context, query string, limit int) (string, error) {
	if h.knowledge == nil || h.stopping.Load() {
		return "", knowledge.ErrUnavailable
	}
	result, err := h.knowledge.SearchGraph(ctx, query, limit, func(ref protocol.ResourceRef) bool { return ref.Valid() })
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", context.Canceled
		}
		if errors.Is(err, knowledge.ErrInvalid) {
			return "", knowledge.ErrInvalid
		}
		return "", knowledge.ErrUnavailable
	}
	raw, err := json.Marshal(result)
	return string(raw), err
}
