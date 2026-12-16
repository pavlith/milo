package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const integrationCall = "integration.call"
const integrationAvailable = "integration.available"
const integrationProvide = "integration.provide"

var operationName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)

func validCapability(capability protocol.Capability) bool {
	return len(capability.ID) <= 128 && identifier.MatchString(capability.ID) &&
		capability.Version > 0 && capability.Version <= 65535
}

func validateCapabilities(m protocol.Manifest, grants map[string]bool, backend bool) error {
	caps := m.Capabilities
	if caps == nil {
		return nil
	}
	if len(caps.Provides) > 32 || len(caps.Requires) > 32 ||
		(len(caps.Provides) > 0 && (!backend || !grants[integrationProvide])) ||
		(len(caps.Requires) > 0 && !grants[integrationCall]) {
		return errors.New("invalid plugin capability declarations or grants")
	}
	provided := make(map[protocol.Capability]bool)
	for _, provider := range caps.Provides {
		if provider.ID == protocol.KnowledgeCapabilityID && (provider.Version != 1 || len(provider.Operations) != 1 || provider.Operations[0].Name != "resolve" || provider.Operations[0].Action != "") {
			return errors.New("invalid host knowledge provider")
		}
		if !validCapability(provider.Capability) || provided[provider.Capability] ||
			len(provider.Operations) == 0 || len(provider.Operations) > 32 {
			return fmt.Errorf("invalid capability provider: %s", provider.ID)
		}
		provided[provider.Capability] = true
		names := make(map[string]bool)
		for _, operation := range provider.Operations {
			if !operationName.MatchString(operation.Name) || names[operation.Name] || !owns(m.ID, operation.Handler) ||
				(operation.Action != "" && !slices.ContainsFunc(m.Contributes.Actions, func(action protocol.Action) bool {
					return action.ID == operation.Action && (action.Editor != "" || action.Dialog != "")
				})) {
				return fmt.Errorf("invalid capability operation: %s", operation.Name)
			}
			names[operation.Name] = true
		}
	}
	required := make(map[protocol.Capability]bool)
	for _, use := range caps.Requires {
		if use.ID == protocol.KnowledgeCapabilityID || !validCapability(use.Capability) || required[use.Capability] || len(use.Operations) == 0 || len(use.Operations) > 32 {
			return fmt.Errorf("invalid capability requirement: %s", use.ID)
		}
		required[use.Capability] = true
		names := make(map[string]bool)
		for _, operation := range use.Operations {
			if !operationName.MatchString(operation) || names[operation] {
				return fmt.Errorf("invalid capability requirement operation: %s", operation)
			}
			names[operation] = true
		}
	}
	return nil
}

type integrationRoute struct {
	Target  string             `json:"target"`
	Session string             `json:"session"`
	Action  protocol.Reference `json:"action"`
}

type integrationReply struct {
	Value json.RawMessage   `json:"value"`
	Route *integrationRoute `json:"route,omitempty"`
}

// The activation catalog is the registry. Ready publishes the immutable
// manifest and backend together. Deactivation cancels the lease before cleanup.
func (h *Host) resolveIntegration(source *session, req protocol.IntegrationRequest, ui bool) (*session, protocol.CapabilityOperation) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var target *session
	var operation protocol.CapabilityOperation
	for id, candidate := range h.sessions {
		if candidate == source || (target != nil && id >= target.Manifest.ID) || !candidate.ready.Load() ||
			candidate.ctx.Err() != nil || candidate.backend == nil || !candidate.backend.available() ||
			!candidate.grant(integrationProvide) || candidate.Manifest.Capabilities == nil {
			continue
		}
		for _, provider := range candidate.Manifest.Capabilities.Provides {
			if provider.Capability != req.Capability {
				continue
			}
			for _, item := range provider.Operations {
				if item.Name == req.Operation && (ui || item.Action == "") {
					target, operation = candidate, item
					break
				}
			}
		}
	}
	return target, operation
}

func (h *Host) integrate(ctx context.Context, source *session, ui, available bool, params json.RawMessage) (any, *protocol.Error) {
	var req protocol.IntegrationRequest
	if len(params) > protocol.MaxDataRequest || protocol.Decode(params, &req) != nil ||
		!validCapability(req.Capability) || !operationName.MatchString(req.Operation) ||
		(available && len(req.Input) != 0) || (!available && !protocol.ValidObject(req.Input)) {
		return nil, invalid()
	}
	if req.ID == protocol.KnowledgeCapabilityID {
		if available {
			return false, nil
		}
		return nil, denied()
	}
	caps := source.Manifest.Capabilities
	authorized := -1
	if source.ready.Load() && source.grant(integrationCall) && caps != nil {
		authorized = slices.IndexFunc(caps.Requires, func(use protocol.CapabilityUse) bool {
			return use.Capability == req.Capability && slices.Contains(use.Operations, req.Operation)
		})
	}
	if authorized < 0 {
		if available {
			return false, nil
		}
		return nil, denied()
	}
	target, operation := h.resolveIntegration(source, req, ui)
	if available {
		return target != nil, nil
	}
	if target == nil {
		return nil, unavailable()
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	stopSource := context.AfterFunc(source.ctx, cancel)
	defer stopSource()
	stopTarget := context.AfterFunc(target.ctx, cancel)
	defer stopTarget()
	if source.ctx.Err() != nil || target.ctx.Err() != nil {
		return nil, cancelled()
	}
	result, err := target.backend.integration(ctx, protocol.DataRequest{ID: operation.Handler, Input: req.Input})
	if ctx.Err() != nil || source.ctx.Err() != nil || target.ctx.Err() != nil {
		return nil, cancelled()
	}
	if err != nil {
		return operationFailure(err)
	}
	if len(result.Value) == 0 {
		result.Value = json.RawMessage("null")
	}
	if encoded, err := json.Marshal(result); err != nil || len(encoded) > protocol.MaxDataReply {
		return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid or oversized integration result"}
	}
	if !ui && result.Action == nil {
		return result.Value, nil
	}
	reply := integrationReply{Value: result.Value}
	if result.Action != nil {
		if !ui || operation.Action == "" || result.Action.ID != operation.Action || !target.reference(*result.Action) {
			return nil, denied()
		}
		reply.Route = &integrationRoute{Target: target.Manifest.ID, Session: target.Session, Action: *result.Action}
	} else if operation.Action != "" {
		return nil, unavailable()
	}
	return reply, nil
}

func cancelled() *protocol.Error {
	return &protocol.Error{Code: protocol.Cancelled, Message: "request cancelled"}
}

func operationFailure(err error) (any, *protocol.Error) {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return nil, cancelled()
	}
	var failure *protocol.Error
	if errors.As(err, &failure) {
		switch failure.Code {
		case protocol.InvalidArguments:
			return nil, invalid()
		case protocol.PermissionDenied:
			return nil, denied()
		case protocol.Unavailable:
			return nil, unavailable()
		case protocol.Cancelled:
			return nil, cancelled()
		}
	}
	return nil, &protocol.Error{Code: protocol.Internal, Message: "plugin operation failed"}
}
