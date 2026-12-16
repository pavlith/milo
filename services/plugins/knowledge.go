package plugins

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/knowledge"
)

func validKnowledgeProvider(provider protocol.CapabilityProvider) bool {
	if provider.Version != 1 || len(provider.Operations) < 1 || len(provider.Operations) > 2 {
		return false
	}
	resolve, relations := false, false
	for _, op := range provider.Operations {
		if op.Action != "" {
			return false
		}
		switch op.Name {
		case "resolve":
			if resolve {
				return false
			}
			resolve = true
		case "relations", "relations-page":
			if relations {
				return false
			}
			relations = true
		default:
			return false
		}
	}
	return resolve
}

// registerKnowledge binds the declared provider to the actual activation.
func (h *Host) registerKnowledge(a *session) error {
	if h.services.Knowledge == nil || a.backend == nil || !a.grant(integrationProvide) || a.Manifest.Capabilities == nil {
		return nil
	}
	for _, provider := range a.Manifest.Capabilities.Provides {
		if provider.ID != protocol.KnowledgeCapabilityID {
			continue
		}
		if !validKnowledgeProvider(provider) {
			return knowledge.ErrInvalid
		}
		var resolveHandler, relationHandler, pageHandler string
		for _, op := range provider.Operations {
			if !owns(a.Manifest.ID, op.Handler) {
				return knowledge.ErrInvalid
			}
			if op.Name == "resolve" {
				resolveHandler = op.Handler
			} else if op.Name == "relations-page" {
				pageHandler = op.Handler
			} else {
				relationHandler = op.Handler
			}
		}
		resolve := func(ctx context.Context, ref protocol.ResourceRef) (knowledge.Resource, error) {
			return resolveKnowledge(ctx, a, resolveHandler, ref)
		}
		if pageHandler != "" {
			_, err := h.services.Knowledge.AttachPagedProvider(&a.scope, a.Manifest.ID, resolve,
				func(ctx context.Context, req protocol.ResourceRelationRequest) (protocol.ResourceRelationPage, error) {
					var result protocol.ResourceRelationPage
					err := callKnowledgeInput(ctx, a, pageHandler, req.Source, req, &result)
					return result, err
				})
			return err
		}
		var snapshot knowledge.RelationResolver
		if relationHandler != "" {
			snapshot = func(ctx context.Context, ref protocol.ResourceRef) (protocol.ResourceRelations, error) {
				var result protocol.ResourceRelations
				err := callKnowledge(ctx, a, relationHandler, ref, &result)
				return result, err
			}
		}
		_, err := h.services.Knowledge.AttachProvider(&a.scope, a.Manifest.ID,
			resolve, snapshot)
		return err
	}
	return nil
}

func callKnowledge(ctx context.Context, a *session, handler string, ref protocol.ResourceRef, output any) error {
	return callKnowledgeInput(ctx, a, handler, ref, ref, output)
}

func callKnowledgeInput(ctx context.Context, a *session, handler string, ref protocol.ResourceRef, request any, output any) error {
	if !a.ready.Load() || a.ctx.Err() != nil || !a.backend.available() || ref.Owner != a.Manifest.ID {
		return knowledge.ErrUnavailable
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(a.ctx, cancel)
	defer stop()
	if a.ctx.Err() != nil {
		return knowledge.ErrUnavailable
	}
	input, err := json.Marshal(request)
	if err != nil {
		return err
	}
	reply, err := a.backend.integration(ctx, protocol.DataRequest{ID: handler, Input: input})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !a.ready.Load() || a.ctx.Err() != nil {
		return knowledge.ErrUnavailable
	}
	if err != nil {
		return err
	}
	if reply.Action != nil || len(reply.Value) > protocol.MaxDataReply ||
		protocol.Decode(reply.Value, output) != nil {
		return knowledge.ErrInvalid
	}
	return nil
}

func resolveKnowledge(ctx context.Context, a *session, handler string, ref protocol.ResourceRef) (knowledge.Resource, error) {
	var result protocol.ResourceLookup
	if err := callKnowledge(ctx, a, handler, ref, &result); err != nil {
		return knowledge.Resource{}, err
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
