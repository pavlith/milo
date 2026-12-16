package plugins

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/protocol"
	knowledge "github.com/pavlith/milo/services/graph"
)

func validKnowledgeProvider(provider protocol.CapabilityProvider) bool {
	if provider.Version != 1 || len(provider.Operations) < 1 || len(provider.Operations) > 5 {
		return false
	}
	resolve, relations, content, changes, resourceContent := false, false, false, false, false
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
		case "search-content":
			if content { return false }; content = true
		case "resource-content":
			if resourceContent { return false }; resourceContent = true
		case "index-changes":
			if changes { return false }; changes = true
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
		var resolveHandler, relationHandler, pageHandler, contentHandler, changesHandler, resourceContentHandler string
		for _, op := range provider.Operations {
			if !owns(a.Manifest.ID, op.Handler) {
				return knowledge.ErrInvalid
			}
			if op.Name == "resolve" {
				resolveHandler = op.Handler
			} else if op.Name == "index-changes" {
				changesHandler = op.Handler
			} else if op.Name == "resource-content" {
				resourceContentHandler = op.Handler
			} else if op.Name == "search-content" {
				contentHandler = op.Handler
			} else if op.Name == "relations-page" {
				pageHandler = op.Handler
			} else {
				relationHandler = op.Handler
			}
		}
		resolve := func(ctx context.Context, ref protocol.ResourceRef) (knowledge.Resource, error) {
			return resolveKnowledge(ctx, a, resolveHandler, ref)
		}
		attachIndexing := func(owner *knowledge.Owner, err error) error {
			if err != nil {
				return err
			}
			if contentHandler != "" {
				if err := owner.AttachSearchContent(func(ctx context.Context, req protocol.ResourceSearchContentRequest) (protocol.ResourceSearchContent, error) {
					var result protocol.ResourceSearchContent
					err := callKnowledgeInput(ctx, a, contentHandler, req.Ref, req, &result)
					return result, err
				}); err != nil {
					return err
				}
			}
			if resourceContentHandler != "" {
				if err := owner.AttachContent(func(ctx context.Context, req protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
					var result protocol.ResourceContent
					err := callKnowledgeInput(ctx, a, resourceContentHandler, req.Ref, req, &result)
					return result, err
				}); err != nil { return err }
			}
			if changesHandler != "" {
				return owner.AttachIndexChanges(func(ctx context.Context, req protocol.IndexChangesRequest) (protocol.IndexChangesPage, error) {
					var result protocol.IndexChangesPage
					// The transport is bound to this activation, not an
					// identity supplied by the feed request.
					err := callKnowledgeOwner(ctx, a, changesHandler, req, &result)
					return result, err
				})
			}
			return nil
		}
		if pageHandler != "" {
			owner, err := h.services.Knowledge.AttachPagedProvider(&a.scope, a.Manifest.ID, resolve,
				func(ctx context.Context, req protocol.ResourceRelationRequest) (protocol.ResourceRelationPage, error) {
					var result protocol.ResourceRelationPage
					err := callKnowledgeInput(ctx, a, pageHandler, req.Source, req, &result)
					return result, err
				})
			return attachIndexing(owner,err)
		}
		var snapshot knowledge.RelationResolver
		if relationHandler != "" {
			snapshot = func(ctx context.Context, ref protocol.ResourceRef) (protocol.ResourceRelations, error) {
				var result protocol.ResourceRelations
				err := callKnowledge(ctx, a, relationHandler, ref, &result)
				return result, err
			}
		}
		owner, err := h.services.Knowledge.AttachProvider(&a.scope, a.Manifest.ID,
			resolve, snapshot)
		return attachIndexing(owner,err)
	}
	return nil
}

func callKnowledge(ctx context.Context, a *session, handler string, ref protocol.ResourceRef, output any) error {
	return callKnowledgeInput(ctx, a, handler, ref, ref, output)
}

func callKnowledgeInput(ctx context.Context, a *session, handler string, ref protocol.ResourceRef, request any, output any) error {
	if ref.Owner != a.Manifest.ID {
		return knowledge.ErrOwner
	}
	return callKnowledgeOwner(ctx, a, handler, request, output)
}

func callKnowledgeOwner(ctx context.Context, a *session, handler string, request any, output any) error {
	if !a.ready.Load() || a.ctx.Err() != nil || !a.backend.available() {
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
	if !result.ValidFor(ref) {
		return knowledge.Resource{}, knowledge.ErrInvalid
	}
	if result.Status == "missing" {
		return knowledge.Resource{}, knowledge.ErrNotFound
	}
	return knowledge.Resource(*result.Resource), nil
}
