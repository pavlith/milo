package agent

import (
	"context"
	"encoding/json"
	"regexp"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
	knowledge "github.com/pavlith/milo/services/graph"
)

const maxContextScope = knowledge.AgentContextMaxResources

const maxRecentContextApprovals = 1024

var contextApprovalID = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)

type contextRecipient struct {
	Provider string `json:"provider"`
	Account  string `json:"account,omitempty"`
	Model    string `json:"model,omitempty"`
}

// This field belongs to the trusted Workbench completion request, not the
// model's function arguments. The approved scope and recipient are bound
// to this one native request; no resource context is stored or replayed.
type resourceContextApproval struct {
	ApprovalID string           `json:"approvalId"`
	ApprovedAt int64            `json:"approvedAt"`
	Recipient  contextRecipient `json:"recipient"`
	CallID     string           `json:"callId"`
	Handle     string           `json:"handle"`
	Content    bool             `json:"content,omitempty"`
	Relations  bool             `json:"relations,omitempty"`
	Scope      []struct {
		Handle  string `json:"handle"`
		Address string `json:"address"`
	} `json:"scope"`
}

// claimResourceContext consumes the trusted frontend's one-use approval
// before any provider read, including when a failed call is later retried.
func (w *Workbench) claimResourceContext(c completion, now time.Time) (time.Time, error) {
	a := c.ResourceContext
	if a == nil || !contextApprovalID.MatchString(a.ApprovalID) {
		return time.Time{}, errInvalid
	}
	recipient := contextRecipient{Provider: "api"}
	if c.Provider == "chatgpt" {
		if !boundedText(c.Account, 256) || !boundedText(c.Model, 200) {
			return time.Time{}, errInvalid
		}
		recipient = contextRecipient{Provider: c.Provider, Account: c.Account, Model: c.Model}
	}
	approved := time.UnixMilli(a.ApprovedAt)
	deadline := approved.Add(knowledge.MaxAIContextLifetime)
	if a.Recipient != recipient || approved.After(now) || !deadline.After(now) {
		return time.Time{}, errInvalid
	}
	w.contextMu.Lock()
	defer w.contextMu.Unlock()
	for id, expires := range w.usedApprovals {
		if !expires.After(now) {
			delete(w.usedApprovals, id)
		}
	}
	if _, used := w.usedApprovals[a.ApprovalID]; used || len(w.usedApprovals) >= maxRecentContextApprovals {
		return time.Time{}, errInvalid
	}
	if w.usedApprovals == nil {
		w.usedApprovals = make(map[string]time.Time)
	}
	w.usedApprovals[a.ApprovalID] = deadline
	return deadline, nil
}

// Receipt is constructed from the exact native payload, never the model reply.
// It is local-only and returned only with a successfully validated completion.
type resourceContextReceipt struct {
	CallID          string                       `json:"callId"`
	JSON            string                       `json:"json"`
	Bytes           int                          `json:"bytes"`
	EstimatedTokens int                          `json:"estimatedTokens"`
	Budget          knowledge.ContextBudgetUsage `json:"budget"`
}

type contextMarker struct {
	OK     bool   `json:"ok"`
	Status string `json:"status"`
}

func isContextTool(name string) bool {
	return name == "get_resource_context" || isContentTool(name)
}

func isContentTool(name string) bool {
	return name == "get_resource_content" || name == "get_data_record" || name == "get_data_schema"
}

func contextApprovalStatus(content bool) string {
	if content {
		return "content_approved"
	}
	return "context_approved"
}

func validContextMarker(raw, name string) bool {
	var marker contextMarker
	if protocol.Decode([]byte(raw), &marker) != nil {
		return false
	}
	if marker.OK {
		return marker.Status == contextApprovalStatus(isContentTool(name))
	}
	switch marker.Status {
	case "unavailable", "not_confirmed", "rejected_by_user", "step_limit", "cancelled_effect_not_confirmed":
		return true
	}
	return false
}

// Only the final paired approval marker can initiate retrieval. Scope handles
// must be from successful current-turn search results marked canContext;
// the trusted frontend owns the local handle-to-canonical-address mapping.
func approvedContext(c completion) (knowledge.AIContextRequest, knowledge.AIContextScope, error) {
	var q knowledge.AIContextRequest
	var scope knowledge.AIContextScope
	a := c.ResourceContext
	if a == nil || len(c.Messages) < 3 || len(a.Scope) < 1 || len(a.Scope) > maxContextScope {
		return q, scope, errInvalid
	}
	last := len(c.Messages) - 1
	callMessage, markerMessage := c.Messages[last-1], c.Messages[last]
	if len(callMessage.ToolCalls) != 1 || markerMessage.Role != "tool" {
		return q, scope, errInvalid
	}
	call := callMessage.ToolCalls[0]
	var args struct {
		Handle string `json:"handle"`
	}
	var marker contextMarker
	if !isContextTool(call.Function.Name) || a.Content != isContentTool(call.Function.Name) || call.ID != a.CallID ||
		markerMessage.ToolCallID != a.CallID || !validCall(call) ||
		protocol.Decode([]byte(call.Function.Arguments), &args) != nil || args.Handle != a.Handle ||
		protocol.Decode([]byte(markerMessage.Content), &marker) != nil || !marker.OK || marker.Status != contextApprovalStatus(a.Content) {
		return q, scope, errInvalid
	}
	handles := map[string]string{}
	for i := last - 2; i >= 1; i-- {
		msg := c.Messages[i]
		if msg.Role == "user" {
			break
		}
		prev := c.Messages[i-1]
		if msg.Role != "tool" || len(prev.ToolCalls) != 1 ||
			prev.ToolCalls[0].Function.Name != "search_workspace" || prev.ToolCalls[0].ID != msg.ToolCallID {
			continue
		}
		var result struct {
			OK      bool   `json:"ok"`
			Status  string `json:"status"`
			Results []struct {
				Handle     string `json:"handle"`
				Owner      string `json:"owner"`
				CanContext bool   `json:"canContext"`
			} `json:"results"`
		}
		if json.Unmarshal([]byte(msg.Content), &result) != nil || !result.OK || result.Status != "searched" ||
			len(result.Results) > maxContextScope {
			continue
		}
		for _, hit := range result.Results {
			if hit.CanContext && boundedText(hit.Handle, 128) {
				if _, exists := handles[hit.Handle]; exists {
					return q, scope, errInvalid
				}
				handles[hit.Handle] = hit.Owner
			}
		}
	}
	seen := map[protocol.ResourceRef]bool{}
	seenHandles := map[string]bool{}
	for _, entry := range a.Scope {
		ref, err := protocol.ParseResourceRef(entry.Address)
		if err != nil || handles[entry.Handle] != ref.Owner || seen[ref] || seenHandles[entry.Handle] {
			return q, scope, errInvalid
		}
		seen[ref], seenHandles[entry.Handle] = true, true
		if entry.Handle == a.Handle {
			q.Seed = ref
		}
		scope.Refs = append(scope.Refs, ref)
	}
	if call.Function.Name == "get_data_record" || call.Function.Name == "get_data_schema" {
		kind := "record"
		if call.Function.Name == "get_data_schema" {
			kind = "collection"
		}
		if len(scope.Refs) != 1 || a.Relations || q.Seed.Owner != "milo.data" || q.Seed.Type != kind {
			return q, scope, errInvalid
		}
	}
	q.Version, q.Direction = knowledge.AIContextVersion, knowledge.Outgoing
	if a.Relations {
		q.Depth, q.Direction = knowledge.AgentContextMaxDepth, knowledge.Both
	}
	q.MaxNodes, q.MaxEdges, q.MaxBytes = maxContextScope, knowledge.AgentContextMaxRelations, knowledge.AgentContextMaxBytes
	if !q.Valid() {
		return q, scope, errInvalid
	}
	return q, scope, nil
}

func (w *Workbench) prepareResourceContext(ctx context.Context, c *completion) (context.Context, func(), error) {
	noop := func() {}
	if c.ResourceContext == nil {
		// A fresh approved marker must not be forwarded as a successful read.
		if len(c.Messages) >= 2 {
			last := c.Messages[len(c.Messages)-1]
			prev := c.Messages[len(c.Messages)-2]
			var marker contextMarker
			if last.Role == "tool" && len(prev.ToolCalls) == 1 && isContextTool(prev.ToolCalls[0].Function.Name) &&
				json.Unmarshal([]byte(last.Content), &marker) == nil && marker.OK {
				return ctx, noop, errInvalid
			}
		}
		return ctx, noop, nil
	}
	q, scope, err := approvedContext(*c)
	if err != nil {
		return ctx, noop, err
	}
	if w.knowledge == nil {
		return ctx, noop, errConfig
	}
	deadline, err := w.claimResourceContext(*c, time.Now())
	if err != nil {
		return ctx, noop, err
	}
	approved, cancel := context.WithDeadline(ctx, deadline)
	policy, err := knowledge.NewAIContextPolicy(approved, q, scope, knowledge.MaxAIContextLifetime)
	if err != nil {
		cancel()
		return ctx, noop, errProvider
	}
	access, err := policy.Begin(q)
	if err != nil {
		policy.Revoke()
		cancel()
		return ctx, noop, errProvider
	}
	ok := false
	close := func() {
		access.Close()
		cancel()
	}
	defer func() {
		if !ok {
			close()
		}
	}()
	result, err := w.knowledge.TraverseAIContext(access, func(ref protocol.ResourceRef) bool { return ref.Valid() })
	if err != nil {
		return ctx, noop, errProvider
	}
	contentMode := c.ResourceContext.Content
	metadataTokens := knowledge.AgentContextMaxTokens
	if contentMode {
		metadataTokens = knowledge.AgentContextMetadataTokens
	}
	assembly, err := access.Assemble(result, metadataTokens)
	if err != nil || access.Context().Err() != nil {
		return ctx, noop, errProvider
	}
	data, bytes, tokens := assembly.JSON, assembly.Bytes, assembly.EstimatedTokens
	status := "context_read"
	if contentMode {
		query := approvedSearchQuery(*c)
		grants, err := access.NewGraphContentApprovals(assembly, query)
		if err != nil {
			return ctx, noop, errProvider
		}
		content, err := w.knowledge.AssembleContentContext(access, assembly, query, grants, knowledge.AgentContextMaxTokens)
		if err != nil {
			return ctx, noop, errProvider
		}
		data, bytes, tokens = content.JSON, content.Bytes, content.EstimatedTokens
		status = "content_read"
	}
	raw, err := json.Marshal(struct {
		OK      bool            `json:"ok"`
		Status  string          `json:"status"`
		Context json.RawMessage `json:"context"`
	}{true, status, data})
	if err != nil {
		return ctx, noop, errInvalid
	}
	c.Messages[len(c.Messages)-1].Content = string(raw)
	usage, err := access.BudgetUsage()
	if err != nil {
		return ctx, noop, errProvider
	}
	c.contextReceipt = &resourceContextReceipt{CallID: c.ResourceContext.CallID, JSON: string(data), Bytes: bytes, EstimatedTokens: tokens, Budget: usage}
	c.ResourceContext = nil
	hydrated, err := json.Marshal(c)
	if err != nil || len(hydrated) > maxRequest || access.Context().Err() != nil {
		return ctx, noop, errInvalid
	}
	// Keep the grant alive through the outbound provider request; cancellation
	// and expiry cancel the HTTP request. The input copy is never persisted.
	ok = true
	return access.Context(), close, nil
}

// Recover only the query associated with the approved seed handle, not a new
// model-controlled scope or an unapproved workspace search.
func approvedSearchQuery(c completion) string {
	if c.ResourceContext == nil {
		return ""
	}
	for i := len(c.Messages) - 3; i >= 1; i-- {
		msg, prev := c.Messages[i], c.Messages[i-1]
		if msg.Role == "user" {
			break
		}
		if msg.Role != "tool" || len(prev.ToolCalls) != 1 || prev.ToolCalls[0].Function.Name != "search_workspace" ||
			prev.ToolCalls[0].ID != msg.ToolCallID {
			continue
		}
		var result struct {
			OK      bool   `json:"ok"`
			Status  string `json:"status"`
			Results []struct {
				Handle     string `json:"handle"`
				CanContext bool   `json:"canContext"`
			} `json:"results"`
		}
		if json.Unmarshal([]byte(msg.Content), &result) != nil || !result.OK || result.Status != "searched" {
			continue
		}
		for _, hit := range result.Results {
			if hit.Handle == c.ResourceContext.Handle && hit.CanContext {
				var args struct {
					Query string `json:"query"`
				}
				if json.Unmarshal([]byte(prev.ToolCalls[0].Function.Arguments), &args) == nil && boundedText(args.Query, 192) {
					return args.Query
				}
			}
		}
	}
	return ""
}
