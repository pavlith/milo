package plugins

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/knowledge"
)

// registerKnowledge binds the declared provider to the actual activation.
// No owner identity, handler ID or authorization comes from a model or UI.
func (h *Host) registerKnowledge(a *session) error {
	if h.services.Knowledge == nil || a.backend == nil || !a.grant(integrationProvide) || a.Manifest.Capabilities == nil {
		return nil
	}
	for _, provider := range a.Manifest.Capabilities.Provides {
		if provider.ID != protocol.KnowledgeCapabilityID || provider.Version != 1 {
			continue
		}
		if len(provider.Operations) != 1 || provider.Operations[0].Name != "resolve" ||
			provider.Operations[0].Action != "" || !owns(a.Manifest.ID, provider.Operations[0].Handler) {
			return knowledge.ErrInvalid
		}
		handler := provider.Operations[0].Handler
		_, err := h.services.Knowledge.AttachOwner(&a.scope, a.Manifest.ID,
			func(ctx context.Context, ref protocol.ResourceRef) (knowledge.Resource, error) {
				return resolveKnowledge(ctx, a, handler, ref)
			})
		return err
	}
	return nil
}

func resolveKnowledge(ctx context.Context, a *session, handler string, ref protocol.ResourceRef) (knowledge.Resource, error) {
	if !a.ready.Load() || a.ctx.Err() != nil || !a.backend.available() || ref.Owner != a.Manifest.ID {
		return knowledge.Resource{}, knowledge.ErrUnavailable
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(a.ctx, cancel)
	defer stop()
	if a.ctx.Err() != nil {
		return knowledge.Resource{}, knowledge.ErrUnavailable
	}
	input, err := json.Marshal(ref)
	if err != nil {
		return knowledge.Resource{}, err
	}
	reply, err := a.backend.integration(ctx, protocol.DataRequest{ID: handler, Input: input})
	if ctx.Err() != nil {
		return knowledge.Resource{}, ctx.Err()
	}
	if !a.ready.Load() || a.ctx.Err() != nil {
		return knowledge.Resource{}, knowledge.ErrUnavailable
	}
	if err != nil {
		return knowledge.Resource{}, err
	}
	var result protocol.ResourceLookup
	if reply.Action != nil || len(reply.Value) > protocol.MaxDataReply ||
		protocol.Decode(reply.Value, &result) != nil {
		return knowledge.Resource{}, knowledge.ErrInvalid
	}
	switch result.Status {
	case "missing":
		if result.Resource == nil {
			return knowledge.Resource{}, knowledge.ErrNotFound
		}
	case "found":
		if result.Resource != nil && result.Resource.Ref == ref {
			return knowledge.Resource{Ref: ref, Title: result.Resource.Title, Revision: result.Resource.Revision}, nil
		}
	}
	return knowledge.Resource{}, knowledge.ErrInvalid
}
