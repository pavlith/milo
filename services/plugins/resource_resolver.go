package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
	knowledge "github.com/pavlith/milo/services/graph"
)

const integrationResolve = "integration.resolve"
const maxResourceResolveBatch = 8
const resourceResolveParallel = 4

// The peer opt-in must name the same read-only resolver as Knowledge. This
// makes the provider's disclosure decision explicit without duplicating code.
func knowledgeResolveHandler(caps *protocol.Capabilities) string {
	if caps == nil {
		return ""
	}
	for _, provider := range caps.Provides {
		if provider.ID == protocol.KnowledgeCapabilityID && validKnowledgeProvider(provider) {
			for _, op := range provider.Operations {
				if op.Name == "resolve" {
					return op.Handler
				}
			}
		}
	}
	return ""
}

func (h *Host) resourceResolver(ref protocol.ResourceRef) (*session, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	a := h.sessions[ref.Owner]
	if a == nil || !a.ready.Load() || a.ctx.Err() != nil || a.backend == nil ||
		!a.backend.available() || !a.grant(integrationProvide) || a.Manifest.Capabilities == nil {
		return nil, ""
	}
	handler := knowledgeResolveHandler(a.Manifest.Capabilities)
	if handler == "" {
		return nil, ""
	}
	for _, provider := range a.Manifest.Capabilities.Provides {
		if provider.ID != protocol.ResourceReferencesCapabilityID || provider.ResourceType != ref.Type ||
			!validReferenceProvider(ref.Owner, provider) {
			continue
		}
		for _, op := range provider.Operations {
			if op.Name == "resolve" && op.Handler == handler && op.Action == "" {
				return a, handler
			}
		}
	}
	return nil, ""
}

func (h *Host) describeResource(ctx context.Context, ref protocol.ResourceRef) protocol.ResourceDescriptor {
	result := protocol.ResourceDescriptor{Ref: ref, Status: protocol.ResourceUnavailable}
	target, handler := h.resourceResolver(ref)
	if target == nil || ctx.Err() != nil {
		return result
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	stop := context.AfterFunc(target.ctx, cancel)
	defer stop()
	if target.ctx.Err() != nil {
		return result
	}
	var resource knowledge.Resource
	var err error
	if h.services.Knowledge != nil {
		// Read-only live resolution; never Refresh or inspect graph edges.
		resource, err = h.services.Knowledge.Resolve(ctx, ref)
	} else {
		// Platforms without the Knowledge store use the identical provider
		// adapter and validation, without creating an index or cache.
		resource, err = resolveKnowledge(ctx, target, handler, ref)
	}
	if ctx.Err() != nil || target.ctx.Err() != nil || !h.current(target) || !target.ready.Load() {
		return result
	}
	if errors.Is(err, knowledge.ErrNotFound) {
		result.Status = protocol.ResourceMissing
	} else if err == nil {
		projection := protocol.ResourceProjection(resource)
		candidate := protocol.ResourceDescriptor{Ref: ref, Status: protocol.ResourceAvailable, Resource: &projection}
		if candidate.ValidFor(ref) {
			result = candidate
		}
	}
	return result
}

// Resolve only explicitly requested identities; no enumeration, relations,
// arbitrary handlers or cached metadata. Duplicates are resolved once per batch.
func (h *Host) resolveResources(parent context.Context, source *session, ui bool, params json.RawMessage) (any, *protocol.Error) {
	var req struct {
		Refs []protocol.ResourceRef `json:"refs"`
	}
	if len(params) > protocol.MaxDataRequest || protocol.Decode(params, &req) != nil ||
		len(req.Refs) == 0 || len(req.Refs) > maxResourceResolveBatch {
		return nil, invalid()
	}
	caps := source.Manifest.Capabilities
	if !ui || !source.ready.Load() || !source.grant(integrationCall) || caps == nil ||
		!slices.ContainsFunc(caps.Requires, func(use protocol.CapabilityUse) bool {
			return use.ID == protocol.ResourceReferencesCapabilityID && use.Version == 1 && slices.Contains(use.Operations, "resolve")
		}) {
		return nil, denied()
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	stop := context.AfterFunc(source.ctx, cancel)
	defer stop()
	if source.ctx.Err() != nil {
		return nil, cancelled()
	}
	result, failure := h.describeResourceBatch(ctx, req.Refs)
	if ctx.Err() != nil || source.ctx.Err() != nil || !h.current(source) || !source.ready.Load() {
		return nil, cancelled()
	}
	return result, failure
}

// Shared bounded batch resolver for authorized peers and the native UI.
func (h *Host) describeResourceBatch(ctx context.Context, refs []protocol.ResourceRef) (any, *protocol.Error) {
	if len(refs) == 0 || len(refs) > maxResourceResolveBatch {
		return nil, invalid()
	}
	positions := make(map[protocol.ResourceRef][]int)
	keys := make([]protocol.ResourceRef, 0, len(refs))
	for i, ref := range refs {
		if !ref.Valid() {
			return nil, invalid()
		}
		if _, ok := positions[ref]; !ok {
			keys = append(keys, ref)
		}
		positions[ref] = append(positions[ref], i)
	}
	results := make([]protocol.ResourceDescriptor, len(refs))
	for i := 0; i < len(keys); i += resourceResolveParallel {
		if ctx.Err() != nil {
			return nil, cancelled()
		}
		var wg sync.WaitGroup
		for _, ref := range keys[i:min(i+resourceResolveParallel, len(keys))] {
			wg.Add(1)
			go func() {
				defer wg.Done()
				result := h.describeResource(ctx, ref)
				for _, index := range positions[ref] {
					results[index] = result
				}
			}()
		}
		wg.Wait()
	}
	if ctx.Err() != nil {
		return nil, cancelled()
	}
	if encoded, err := json.Marshal(results); err != nil || len(encoded) > protocol.MaxDataReply {
		return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid or oversized resource descriptors"}
	}
	return results, nil
}
