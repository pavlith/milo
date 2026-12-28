package agent

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
	knowledge "github.com/pavlith/milo/services/graph"
)

func contextCompletion(t *testing.T) completion {
	t.Helper()
	var c completion
	const fixture = `{
	  "mode":"ask",
	  "messages":[
	    {"role":"user","content":"Find the project"},
	    {"role":"assistant","content":"","tool_calls":[{"id":"search","type":"function","function":{"name":"search_workspace","arguments":"{\"query\":\"project\"}"}}]},
	    {"role":"tool","tool_call_id":"search","content":"{\"ok\":true,\"status\":\"searched\",\"results\":[{\"handle\":\"r1\",\"owner\":\"example.notes\",\"canContext\":true},{\"handle\":\"r2\",\"owner\":\"example.notes\",\"canContext\":true},{\"handle\":\"r3\",\"owner\":\"example.notes\"}]}"},
	    {"role":"assistant","content":"","tool_calls":[{"id":"context","type":"function","function":{"name":"get_resource_context","arguments":"{\"handle\":\"r1\"}"}}]},
	    {"role":"tool","tool_call_id":"context","content":"{\"ok\":true,\"status\":\"context_approved\"}"}
	  ],
	  "resourceContext":{"callId":"context","handle":"r1","relations":true,"scope":[{"handle":"r1","address":"milo://example.notes/block/a"},{"handle":"r2","address":"milo://example.notes/block/b"}]}
	}`
	if err := json.Unmarshal([]byte(fixture), &c); err != nil {
		t.Fatal(err)
	}
	c.ResourceContext.ApprovalID = uuid.NewString()
	c.ResourceContext.ApprovedAt = time.Now().UnixMilli()
	c.ResourceContext.Recipient = contextRecipient{Provider: "api"}
	return c
}

func TestResourceContextApprovalExpiryAndRecipient(t *testing.T) {
	now := time.Now()
	w := &Workbench{}
	for _, mutate := range []func(*completion){
		func(c *completion) { c.ResourceContext.ApprovalID = "missing" },
		func(c *completion) { c.ResourceContext.ApprovedAt = now.Add(-time.Minute).UnixMilli() },
		func(c *completion) { c.ResourceContext.ApprovedAt = now.Add(time.Second).UnixMilli() },
		func(c *completion) { c.ResourceContext.Recipient.Provider = "chatgpt" },
		func(c *completion) { c.ResourceContext.Recipient.Model = "other" },
		func(c *completion) {
			c.Provider, c.Account, c.Model = "chatgpt", "account", "model"
			c.ResourceContext.Recipient = contextRecipient{Provider: "chatgpt", Account: "other", Model: c.Model}
		},
	} {
		c := contextCompletion(t)
		c.ResourceContext.ApprovedAt = now.UnixMilli()
		mutate(&c)
		if _, err := w.claimResourceContext(c, now); !errors.Is(err, errInvalid) {
			t.Fatalf("invalid recipient or approval time accepted: %+v", c.ResourceContext)
		}
	}
	c := contextCompletion(t)
	c.ResourceContext.ApprovedAt = now.UnixMilli()
	c.Provider, c.Account, c.Model = "chatgpt", "account", "model"
	c.ResourceContext.Recipient = contextRecipient{Provider: c.Provider, Account: c.Account, Model: c.Model}
	deadline, err := w.claimResourceContext(c, now)
	if err != nil || deadline != time.UnixMilli(c.ResourceContext.ApprovedAt).Add(time.Minute) {
		t.Fatal("approved recipient rejected", err)
	}
	if _, err := w.claimResourceContext(c, now); !errors.Is(err, errInvalid) {
		t.Fatal("ChatGPT approval replay accepted", err)
	}
}

func TestResourceContextApprovalBinding(t *testing.T) {
	c := contextCompletion(t)
	q, scope, err := approvedContext(c)
	if err != nil || !validHistory(c) || q.Seed.ID != "a" || len(scope.Refs) != 2 ||
		q.MaxNodes != 12 || q.Depth != 2 || q.MaxBytes != 6000 {
		t.Fatalf("valid approval: %+v %+v %v", q, scope, err)
	}
	for _, mode := range []string{"ask", "plan", "agent"} {
		if !allowsTool(mode, "get_resource_context") {
			t.Fatal("missing read-only tool", mode)
		}
	}
	c.ResourceContext.Relations = false
	q, _, err = approvedContext(c)
	if err != nil || q.Depth != 0 || q.Direction != knowledge.Outgoing {
		t.Fatalf("metadata-only approval enabled relations: %+v %v", q, err)
	}
	for _, mutate := range []func(*completion){
		func(c *completion) { c.ResourceContext.CallID = "wrong" },
		func(c *completion) { c.ResourceContext.Handle = "r2" },
		func(c *completion) { c.ResourceContext.Scope[0].Handle = "unknown" },
		func(c *completion) { c.ResourceContext.Scope[1].Handle = "r3" },
		func(c *completion) { c.ResourceContext.Scope[1].Address = "milo://other.notes/block/b" },
		func(c *completion) { c.ResourceContext.Scope[1] = c.ResourceContext.Scope[0] },
		func(c *completion) { c.Messages[4].Content = `{"ok":false,"status":"rejected_by_user"}` },
		func(c *completion) {
			c.Messages = append(c.Messages[:3], append([]message{{Role: "user", Content: "new turn"}}, c.Messages[3:]...)...)
		},
	} {
		bad := contextCompletion(t)
		mutate(&bad)
		if _, _, err := approvedContext(bad); !errors.Is(err, errInvalid) {
			t.Fatal("invalid approval accepted", bad.ResourceContext)
		}
	}
	c.Messages[4].Content = `{"ok":true,"status":"context_read","context":{}}`
	if validHistory(c) {
		t.Fatal("raw graph accepted in frontend history")
	}
	c = contextCompletion(t)
	c.ResourceContext = nil
	if _, _, err := (&Workbench{}).prepareResourceContext(t.Context(), &c); !errors.Is(err, errInvalid) {
		t.Fatal("fresh marker forwarded without approval")
	}
}

func TestResourceContextNativeEgress(t *testing.T) {
	manager := lifecycle.NewManager(slog.New(slog.DiscardHandler))
	catalog := data.New(t.TempDir())
	service, err := knowledge.New(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Register(catalog.Definition()); err != nil {
		t.Fatal(err)
	}
	if err := manager.Register(service.Definition()); err != nil {
		t.Fatal(err)
	}
	if err := manager.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := manager.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	ref := func(id string) protocol.ResourceRef {
		return protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: id}
	}
	a, b, denied := ref("a"), ref("b"), ref("secret")
	var forbidden atomic.Int32
	_, err = service.AttachProvider(&lifecycle.Scope{}, a.Owner,
		func(_ context.Context, r protocol.ResourceRef) (knowledge.Resource, error) {
			if r == denied {
				forbidden.Add(1)
			}
			return knowledge.Resource{Ref: r, Title: "live-" + r.ID, Revision: "r1"}, nil
		}, func(_ context.Context, r protocol.ResourceRef) (protocol.ResourceRelations, error) {
			edges := []protocol.ResourceEdge{}
			if r == a {
				edges = append(edges, protocol.ResourceEdge{Target: b, Kind: "contains"}, protocol.ResourceEdge{Target: denied, Kind: "references"})
			}
			return protocol.ResourceRelations{Source: r, Edges: edges}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
			http.Error(w, "invalid", 400)
			return
		}
		n := requests.Add(1)
		if n == 1 {
			var output struct {
				OK      bool                      `json:"ok"`
				Status  string                    `json:"status"`
				Context knowledge.AIContextResult `json:"context"`
			}
			last := payload.Messages[len(payload.Messages)-1].Content
			if err := json.Unmarshal([]byte(last), &output); err != nil || !output.OK || output.Status != "context_read" ||
				len(output.Context.Nodes) != 2 || len(output.Context.Edges) != 1 || !output.Context.Incomplete ||
				output.Context.Seed != a || strings.Contains(last, "secret") {
				t.Errorf("unexpected outgoing context: %s (%v)", last, err)
			}
		} else {
			for _, m := range payload.Messages {
				if strings.Contains(m.Content, "context_read") || strings.Contains(m.Content, "live-a") || strings.Contains(m.Content, "live-b") {
					t.Errorf("raw context replayed: %s", m.Content)
				}
			}
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"Hello"}}]}`))
	}))
	defer server.Close()
	w := &Workbench{endpoint: server.URL, model: "test", client: server.Client(), knowledge: service}
	c := contextCompletion(t)
	raw, _ := json.Marshal(c)
	reply, err := w.Complete(t.Context(), string(raw))
	if err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		Reply   message                `json:"reply"`
		Context resourceContextReceipt `json:"context"`
	}
	if err := json.Unmarshal([]byte(reply), &envelope); err != nil || envelope.Reply.Content != "Hello" ||
		envelope.Context.CallID != "context" || envelope.Context.Bytes != len(envelope.Context.JSON) ||
		envelope.Context.EstimatedTokens != knowledge.EstimateAIContextTokens(envelope.Context.Bytes) ||
		!strings.Contains(envelope.Context.JSON, "live-a") || strings.Contains(envelope.Context.JSON, "secret") {
		t.Fatalf("invalid native receipt: %s (%v)", reply, err)
	}
	if forbidden.Load() != 0 {
		t.Fatal("unapproved endpoint resolved")
	}
	c.ResourceContext = nil
	c.Messages = append(c.Messages, message{Role: "assistant", Content: "Hello"}, message{Role: "user", Content: "Continue"})
	raw, _ = json.Marshal(c)
	if reply, err := w.Complete(t.Context(), string(raw)); err != nil || strings.Contains(reply, "context") {
		t.Fatalf("unexpected receipt: %s %v", reply, err)
	}
	if requests.Load() != 2 {
		t.Fatal("unexpected provider requests")
	}
}

func TestDataToolScope(t *testing.T) {
	c := contextCompletion(t)
	a := c.ResourceContext
	a.Content = true
	a.Relations = false
	c.Messages[2].Content = strings.ReplaceAll(c.Messages[2].Content, "example.notes", "milo.data")
	c.Messages[3].ToolCalls[0].Function.Name = "get_data_record"
	c.Messages[4].Content = `{"ok":true,"status":"content_approved"}`
	a.Scope[0].Address = "milo://milo.data/record/" + strings.Repeat("a", 32) + ":" + strings.Repeat("b", 32)
	a.Scope[1].Address = "milo://milo.data/collection/" + strings.Repeat("a", 32)
	if _, _, err := approvedContext(c); err == nil {
		t.Fatal("extra scope")
	}
	a.Scope = a.Scope[:1]
	if _, _, err := approvedContext(c); err != nil {
		t.Fatal(err)
	}
	c.Messages[3].ToolCalls[0].Function.Name = "get_data_schema"
	if _, _, err := approvedContext(c); err == nil {
		t.Fatal("wrong resource kind")
	}
	a.Scope[0].Address = "milo://milo.data/collection/" + strings.Repeat("a", 32)
	if _, _, err := approvedContext(c); err != nil {
		t.Fatal(err)
	}
	a.Relations = true
	if _, _, err := approvedContext(c); err == nil {
		t.Fatal("relation expansion")
	}
}
