package desktop

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/knowledge"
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
