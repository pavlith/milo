package plugins

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const integrationCall = "integration.call"
const integrationAvailable = "integration.available"
const integrationProvide = "integration.provide"
const integrationDiscover = "integration.discover"

var operationName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)

func validCapability(capability protocol.Capability) bool {
	return len(capability.ID) <= 128 && identifier.MatchString(capability.ID) &&
		capability.Version > 0 && capability.Version <= 65535
}

func validReferenceProvider(owner string, provider protocol.CapabilityProvider) bool {
	if provider.Version != 1 || !(protocol.ResourceRef{Owner: owner, Type: provider.ResourceType, ID: "x"}).Valid() ||
		(len(provider.Operations) < 2 || len(provider.Operations) > 7) {
		return false
	}
	var search, open, resolve, preview, media, files, imports bool
	for _, operation := range provider.Operations {
		switch operation.Name {
		case "search":
			search = operation.Action == ""
		case "open":
			open = operation.Action != ""
		case "resolve":
			if resolve || operation.Action != "" {
				return false
			}
			resolve = true
		case "preview":
			if preview || operation.Action != "" {
				return false
			}
			preview = true
		case "media-read":
			if media || operation.Action != "" {
				return false
			}
			media = true
		case "file-search":
			if files || operation.Action != "" {
				return false
			}
			files = true
		case "file-import":
			if imports || operation.Action != "" { return false }
			imports = true
		default:
			return false
		}
	}
	return search && open && (!(preview || media || files || imports) || resolve) && (!imports || files)
}

func validReferenceRequest(req protocol.IntegrationRequest, available bool) bool {
	if req.ID != protocol.ResourceReferencesCapabilityID {
		return req.Provider == "" && req.ResourceType == ""
	}
	ref := protocol.ResourceRef{Owner: req.Provider, Type: req.ResourceType, ID: "x"}
	if req.Version != 1 || !ref.Valid() || (req.Operation != "search" && req.Operation != "open" && req.Operation != "preview" && req.Operation != "media-read" && req.Operation != "file-search" && req.Operation != "file-import") {
		return false
	}
	if available {
		return true
	}
	if req.Operation == "file-import" {
		var input protocol.ResourceFileImportRequest
		return protocol.Decode(req.Input, &input) == nil && input.Valid()
	}
	if req.Operation == "file-search" {
		var input protocol.ResourceFileSearchRequest
		return protocol.Decode(req.Input, &input) == nil && input.Valid()
	}
	if req.Operation == "media-read" {
		var input protocol.ResourceMediaRequest
		return protocol.Decode(req.Input, &input) == nil && input.ValidFor(req.Provider, req.ResourceType)
	}
	if req.Operation == "search" {
		var input struct {
			Search string `json:"search"`
		}
		return protocol.Decode(req.Input, &input) == nil && len(input.Search) <= 192 && strings.TrimSpace(input.Search) != ""
	}
	if req.Operation == "open" {
		var input protocol.ResourceOpenRequest
		return protocol.Decode(req.Input, &input) == nil && input.ValidFor(req.Provider, req.ResourceType)
	}
	var input struct {
		ID string `json:"id"`
	}
	if protocol.Decode(req.Input, &input) != nil {
		return false
	}
	ref.ID = input.ID
	return ref.Valid()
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
	type providerKey struct {
		protocol.Capability
		resourceType string
	}
	provided := make(map[providerKey]bool)
	for _, provider := range caps.Provides {
		key := providerKey{provider.Capability, provider.ResourceType}
		if provider.ID == protocol.ResourceReferencesCapabilityID {
			if !validReferenceProvider(m.ID, provider) || !validResourcePresentation(m, provider.Presentation) {
				return errors.New("invalid resource reference provider")
			}
			for _, op := range provider.Operations {
				if op.Name == "resolve" && op.Handler != knowledgeResolveHandler(caps) {
					return errors.New("resource metadata must use the declared Knowledge resolver")
				}
			}
		} else if provider.ResourceType != "" || provider.Presentation != nil {
			return errors.New("resourceType and presentation are reserved for resource reference providers")
		}
		if !validRelationTypes(m, provider) {
			return errors.New("invalid resource relation type metadata")
		}
		if provider.ID == protocol.KnowledgeCapabilityID && !validKnowledgeProvider(provider) {
			return errors.New("invalid host knowledge provider")
		}
		if !validCapability(provider.Capability) || provided[key] ||
			len(provider.Operations) == 0 || len(provider.Operations) > 32 {
			return fmt.Errorf("invalid capability provider: %s", provider.ID)
		}
		provided[key] = true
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
			if !operationName.MatchString(operation) || names[operation] ||
				(use.ID == protocol.ResourceReferencesCapabilityID && (use.Version != 1 || (operation != "search" && operation != "open" && operation != "resolve" && operation != "preview" && operation != "media-read" && operation != "file-search" && operation != "file-import"))) {
				return fmt.Errorf("invalid capability requirement operation: %s", operation)
			}
			names[operation] = true
		}
	}
	return nil
}

// referenceProvider exposes only public identity and presentation. No handlers,
// routes, permissions, session tokens or resource data leave the host.
type referenceProvider struct {
	Owner string `json:"owner"`
	Type  string `json:"type"`
	Presentation *referencePresentation `json:"presentation,omitempty"`
	Operations []string `json:"operations"`
}

// discoverReferences returns a live snapshot, not an installed-package catalog.
// The caller's own declarations are included for local resource pickers; peer
// calls still exclude the caller and must pass normal integration authorization.
func (h *Host) discoverReferences(source *session, ui bool, params json.RawMessage) (any, *protocol.Error) {
	var req protocol.Capability
	if len(params) > protocol.MaxDataRequest || protocol.Decode(params, &req) != nil ||
		req.ID != protocol.ResourceReferencesCapabilityID || req.Version != 1 {
		return nil, invalid()
	}
	caps := source.Manifest.Capabilities
	if !ui || !source.ready.Load() || !source.grant(integrationCall) || caps == nil ||
		!slices.ContainsFunc(caps.Requires, func(use protocol.CapabilityUse) bool {
			return use.Capability == req && slices.Contains(use.Operations, "search") && slices.Contains(use.Operations, "open")
		}) {
		return nil, denied()
	}
	return h.referenceProviders(req)
}

// Shared active-provider discovery; caller authorization stays at the boundary.
func (h *Host) referenceProviders(req protocol.Capability) (any, *protocol.Error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	result := make([]referenceProvider, 0)
	for id, candidate := range h.sessions {
		if !candidate.ready.Load() || candidate.ctx.Err() != nil || candidate.backend == nil ||
			!candidate.backend.available() || !candidate.grant(integrationProvide) || candidate.Manifest.Capabilities == nil {
			continue
		}
		for _, provider := range candidate.Manifest.Capabilities.Provides {
			if provider.Capability == req && validReferenceProvider(id, provider) {
				result = append(result, referenceProvider{Owner: id, Type: provider.ResourceType, Presentation: resourcePresentation(candidate.Manifest, provider.Presentation), Operations: resourceOperations(provider)})
			}
		}
	}
	slices.SortFunc(result, func(a, b referenceProvider) int {
		if order := strings.Compare(a.Owner, b.Owner); order != 0 {
			return order
		}
		return strings.Compare(a.Type, b.Type)
	})
	if encoded, err := json.Marshal(result); err != nil || len(encoded) > protocol.MaxDataReply {
		return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid or oversized discovery result"}
	}
	return result, nil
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
	// A resource dialog uses the authenticated open route for a handoff,
	// including when the destination editor belongs to the same plugin.
	selfReferenceUI := ui && req.ID == protocol.ResourceReferencesCapabilityID &&
		(req.Operation == "preview" || req.Operation == "open")
	for id, candidate := range h.sessions {
		if (candidate == source && !selfReferenceUI) || (req.Provider != "" && id != req.Provider) || (target != nil && id >= target.Manifest.ID) || !candidate.ready.Load() ||
			candidate.ctx.Err() != nil || candidate.backend == nil || !candidate.backend.available() ||
			!candidate.grant(integrationProvide) || candidate.Manifest.Capabilities == nil {
			continue
		}
		for _, provider := range candidate.Manifest.Capabilities.Provides {
			if provider.Capability != req.Capability || provider.ResourceType != req.ResourceType {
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
		(available && len(req.Input) != 0) || (!available && !protocol.ValidObject(req.Input)) || !validReferenceRequest(req, available) {
		return nil, invalid()
	}
	if req.ID == protocol.ResourceReferencesCapabilityID && (req.Operation == "preview" || req.Operation == "media-read" || req.Operation == "file-search" || req.Operation == "file-import") && !ui {
		if available {
			return false, nil
		}
		return nil, denied()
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
	if req.ID == protocol.ResourceReferencesCapabilityID && req.Operation == "file-import" && !available {
		// The caller never sees the provider's stage token. A different
		// plugin, activation, or provider cannot address the same upload.
		var input protocol.ResourceFileImportRequest
		if protocol.Decode(req.Input, &input) != nil { return nil, invalid() }
		digest := sha256.Sum256([]byte(source.Session + "\\x00" + req.Provider + "\\x00" + req.ResourceType + "\\x00" + input.Token))
		input.Token = hex.EncodeToString(digest[:16])
		encoded, err := json.Marshal(input)
		if err != nil { return nil, invalid() }
		req.Input = encoded
	}
	return h.performIntegration(ctx, source, req, ui, available)
}

// A nil source is reserved for the trusted Workbench resource API, which
// independently restricts the capability and operation before reaching here.
func (h *Host) performIntegration(ctx context.Context, source *session, req protocol.IntegrationRequest, ui, available bool) (any, *protocol.Error) {
	target, operation := h.resolveIntegration(source, req, ui)
	if available {
		return target != nil, nil
	}
	if target == nil {
		return nil, unavailable()
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	if source != nil {
		stopSource := context.AfterFunc(source.ctx, cancel)
		defer stopSource()
	}
	stopTarget := context.AfterFunc(target.ctx, cancel)
	defer stopTarget()
	if (source != nil && source.ctx.Err() != nil) || target.ctx.Err() != nil {
		return nil, cancelled()
	}
	result, err := target.backend.integration(ctx, protocol.DataRequest{ID: operation.Handler, Input: req.Input})
	if ctx.Err() != nil || (source != nil && source.ctx.Err() != nil) || target.ctx.Err() != nil || !h.current(target) || !target.ready.Load() {
		return nil, cancelled()
	}
	if err != nil {
		return operationFailure(err)
	}
	if req.ID == protocol.ResourceReferencesCapabilityID && req.Operation == "preview" {
		var input struct {
			ID string `json:"id"`
		}
		var preview *protocol.ResourcePreview
		if result.Action != nil || protocol.Decode(req.Input, &input) != nil || protocol.Decode(result.Value, &preview) != nil ||
			(preview != nil && !preview.ValidFor(protocol.ResourceRef{Owner: req.Provider, Type: req.ResourceType, ID: input.ID})) {
			return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid resource preview"}
		}
	}
	if req.ID == protocol.ResourceReferencesCapabilityID && req.Operation == "media-read" {
		var input protocol.ResourceMediaRequest
		var block protocol.ResourceMediaBlock
		if !ui || result.Action != nil || protocol.Decode(req.Input, &input) != nil ||
			protocol.Decode(result.Value, &block) != nil ||
			!block.ValidFor(protocol.ResourceRef{Owner: req.Provider, Type: req.ResourceType, ID: input.ID}, input) {
			return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid resource media block"}
		}
	}
	if req.ID == protocol.ResourceReferencesCapabilityID && req.Operation == "file-search" {
		var page protocol.ResourceFileSearchPage
		if !ui || result.Action != nil || protocol.Decode(result.Value, &page) != nil ||
			!page.ValidFor(req.Provider, req.ResourceType) {
			return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid file search page"}
		}
	}
	if req.ID == protocol.ResourceReferencesCapabilityID && req.Operation == "file-import" {
		var input protocol.ResourceFileImportRequest
		var receipt *protocol.ResourceFileImportReceipt
		if !ui || source == nil || result.Action != nil || protocol.Decode(req.Input, &input) != nil ||
			protocol.Decode(result.Value, &receipt) != nil ||
			(input.Phase == "finish" && (receipt == nil || !receipt.ValidFor(req.Provider, req.ResourceType))) ||
			(input.Phase != "finish" && receipt != nil) {
			return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid file import receipt"}
		}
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
