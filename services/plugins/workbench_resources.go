package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
	knowledge "github.com/pavlith/milo/services/graph"
)

// ResourceRequest is a native Workbench-only transport for explicitly selected
// resource identities. It is not a plugin method, does not impersonate a
// plugin, and cannot invoke arbitrary capabilities or backend handlers.
func (w *Workbench) ResourceRequest(parent context.Context, method, payload string) Reply {
	if len(payload) > protocol.MaxDataRequest || !json.Valid([]byte(payload)) {
		return Reply{Error: invalid()}
	}
	timeout := 5*time.Second
	if method == protocol.ResourceRelationsMethod { timeout = 20*time.Second }
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	raw := json.RawMessage(payload)
	var result any
	var failure *protocol.Error
	switch method {
	case protocol.ResourceRelationsMethod:
		var req protocol.ResourceNeighborQuery
		if protocol.Decode(raw, &req) != nil || !req.Valid() { return Reply{Error: invalid()} }
		if w.host.services.Knowledge == nil { return Reply{Error: unavailable()} }
		// Limit the native resource API to owners/types explicitly opted into
		// universal resource resolution, including every returned endpoint.
		authorize := func(ref protocol.ResourceRef) bool {
			target, _ := w.host.resourceResolver(ref)
			return target != nil
		}
		page, err := w.host.services.Knowledge.ResourceNeighbors(ctx, req, authorize)
		switch {
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return Reply{Error: cancelled()}
		case errors.Is(err, knowledge.ErrInvalid):
			return Reply{Error: invalid()}
		case err != nil:
			return Reply{Error: unavailable()}
		}
		result = page
	case integrationDiscover:
		var req protocol.Capability
		if protocol.Decode(raw, &req) != nil || req.ID != protocol.ResourceReferencesCapabilityID || req.Version != 1 {
			return Reply{Error: invalid()}
		}
		result, failure = w.host.referenceProviders(req)
	case integrationResolve:
		var req struct {
			Refs []protocol.ResourceRef `json:"refs"`
		}
		if protocol.Decode(raw, &req) != nil {
			return Reply{Error: invalid()}
		}
		result, failure = w.host.describeResourceBatch(ctx, req.Refs)
	case integrationAvailable, integrationCall:
		var req protocol.IntegrationRequest
		available := method == integrationAvailable
		if protocol.Decode(raw, &req) != nil || req.ID != protocol.ResourceReferencesCapabilityID ||
			(req.Operation != "open" && req.Operation != "preview") || !validReferenceRequest(req, available) ||
			(available && len(req.Input) != 0) || (!available && !protocol.ValidObject(req.Input)) {
			return Reply{Error: invalid()}
		}
		if !available {
			var input struct {
				ID string `json:"id"`
			}
			if protocol.Decode(req.Input, &input) != nil {
				return Reply{Error: invalid()}
			}
			ref := protocol.ResourceRef{Owner: req.Provider, Type: req.ResourceType, ID: input.ID}
			if w.host.describeResource(ctx, ref).Status != protocol.ResourceAvailable {
				return Reply{Error: unavailable()}
			}
		}
		result, failure = w.host.performIntegration(ctx, nil, req, true, available)
	default:
		return Reply{Error: denied()}
	}
	if ctx.Err() != nil {
		return Reply{Error: cancelled()}
	}
	if failure != nil {
		return Reply{Error: failure}
	}
	encoded, err := json.Marshal(result)
	if err != nil || len(encoded) > protocol.MaxDataReply {
		return Reply{Error: &protocol.Error{Code: protocol.Internal, Message: "invalid or oversized resource result"}}
	}
	return Reply{JSON: string(encoded)}
}
