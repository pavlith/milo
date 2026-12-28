package plugins

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
	knowledge "github.com/pavlith/milo/services/graph"
)

func TestPeerResourceResolver(t *testing.T) {
	for _, indexed := range []bool{false, true} {
		name := "without-index"
		if indexed {
			name = "knowledge-service"
		}
		t.Run(name, func(t *testing.T) {
			capability := protocol.Capability{ID: protocol.ResourceReferencesCapabilityID, Version: 1}
			source := testBundle()
			source.Manifest.Permissions = []string{integrationCall}
			source.Manifest.Capabilities = &protocol.Capabilities{Requires: []protocol.CapabilityUse{{
				Capability: capability, Operations: []string{"resolve"},
			}}}
			const owner = "example.metadata"
			provider := testBundle()
			provider.Manifest.ID = owner
			provider.Manifest.Permissions = []string{integrationProvide, "action.register"}
			provider.Manifest.Capabilities = knowledgeProvider(owner)
			editor, action := owner+".editor", owner+".open"
			handler := owner + ".knowledge-resolve"
			provider.Manifest.Contributes.Editors = []protocol.Editor{{Entry: protocol.Entry{ID: editor, Title: "Example"}}}
			provider.Manifest.Contributes.Actions = []protocol.Action{{Entry: protocol.Entry{ID: action, Title: "Open"}, Editor: editor}}
			for _, kind := range []string{"record", "private"} {
				ops := []protocol.CapabilityOperation{
					{Name: "search", Handler: owner + ".search"},
					{Name: "open", Handler: action, Action: action},
				}
				if kind == "record" {
					ops = append(ops, protocol.CapabilityOperation{Name: "resolve", Handler: handler},
						protocol.CapabilityOperation{Name: "preview", Handler: owner + ".preview"})
				}
				provider.Manifest.Capabilities.Provides = append(provider.Manifest.Capabilities.Provides,
					protocol.CapabilityProvider{Capability: capability, ResourceType: kind, Operations: ops})
			}
			var calls atomic.Int32
			started := make(chan struct{}, 1)
			provider.Backend = func() milo.Handler {
				return milo.Handler{Integrations: map[string]func(context.Context, json.RawMessage) (protocol.IntegrationResult, error){
					owner + ".search": func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
						return protocol.IntegrationResult{Value: json.RawMessage("[]")}, nil
					},
					action: func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
						return protocol.IntegrationResult{Action: &protocol.Reference{ID: action}}, nil
					},
					owner + ".preview": func(_ context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
						var request struct {
							ID string `json:"id"`
						}
						if err := protocol.Decode(input, &request); err != nil {
							return protocol.IntegrationResult{}, err
						}
						value, err := json.Marshal(protocol.ResourcePreview{
							Ref:    protocol.ResourceRef{Owner: owner, Type: "record", ID: request.ID},
							Fields: []protocol.ResourcePreviewField{{Label: protocol.ResourcePreviewLabel{EN: "Status", RU: "Статус"}, Value: "Ready"}},
						})
						return protocol.IntegrationResult{Value: value}, err
					},
					handler: func(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
						calls.Add(1)
						var ref protocol.ResourceRef
						if err := protocol.Decode(input, &ref); err != nil {
							return protocol.IntegrationResult{}, err
						}
						if ref.ID == "slow" {
							started <- struct{}{}
							<-ctx.Done()
							return protocol.IntegrationResult{}, ctx.Err()
						}
						if ref.ID == "denied" {
							return protocol.IntegrationResult{}, denied()
						}
						result := protocol.ResourceLookup{Status: "missing"}
						if ref.ID != "missing" {
							result.Status = "found"
							result.Resource = &protocol.ResourceProjection{Ref: ref, Title: "Live title", Revision: "1"}
							if ref.ID == "foreign" {
								result.Resource.Ref.ID = "other"
							}
						}
						value, err := json.Marshal(result)
						return protocol.IntegrationResult{Value: value}, err
					},
				}}
			}
			host, _ := testHost(t, func(dir string, services Services) *Host {
				if indexed {
					services.Data = data.New(dir)
					var err error
					services.Knowledge, err = knowledge.New(services.Data)
					if err != nil {
						t.Fatal(err)
					}
				}
				h, err := newBundled(dir, services, nil, "android-arm64", []Bundle{source, provider})
				if err != nil {
					t.Fatal(err)
				}
				return h
			})
			w := NewWorkbench(host)
			sourceToken := startPlugin(t, w, fixture)
			targetToken := startPlugin(t, w, owner)
			ref := func(kind, id string) protocol.ResourceRef {
				return protocol.ResourceRef{Owner: owner, Type: kind, ID: id}
			}
			encode := func(refs []protocol.ResourceRef) string {
				raw, err := json.Marshal(map[string]any{"refs": refs})
				if err != nil {
					t.Fatal(err)
				}
				return string(raw)
			}
			refs := []protocol.ResourceRef{ref("record", "1"), ref("record", "missing"), ref("record", "1"),
				ref("record", "denied"), ref("record", "foreign"), ref("private", "1")}
			reply := w.Call(t.Context(), fixture, sourceToken, integrationResolve, encode(refs))
			var got []protocol.ResourceDescriptor
			if reply.Error != nil || protocol.Decode([]byte(reply.JSON), &got) != nil || len(got) != len(refs) {
				t.Fatalf("batch: %+v", reply)
			}
			expected := []protocol.ResourceStatus{protocol.ResourceAvailable, protocol.ResourceMissing, protocol.ResourceAvailable,
				protocol.ResourceUnavailable, protocol.ResourceUnavailable, protocol.ResourceUnavailable}
			for i, d := range got {
				if !d.ValidFor(refs[i]) || d.Status != expected[i] {
					t.Fatalf("descriptor %d: %+v", i, d)
				}
			}
			if calls.Load() != 4 {
				t.Fatalf("duplicate or unapproved type reached resolver: %d", calls.Load())
			}
			// The native UI uses the same descriptors without a peer session.
			native := w.ResourceRequest(t.Context(), integrationResolve, encode(refs))
			if native.Error != nil || native.JSON != reply.JSON {
				t.Fatalf("native descriptors differ: %+v", native)
			}
			if calls.Load() != 8 {
				t.Fatalf("native batch did not deduplicate: %d", calls.Load())
			}
			nativeOpen := w.ResourceRequest(t.Context(), integrationCall,
				`{"id":"milo.resource.references","version":1,"provider":"example.metadata","resourceType":"record","operation":"open","input":{"id":"1"}}`)
			var opened integrationReply
			if nativeOpen.Error != nil || protocol.Decode([]byte(nativeOpen.JSON), &opened) != nil ||
				opened.Route == nil || opened.Route.Target != owner || opened.Route.Session != targetToken || opened.Route.Action.ID != action {
				t.Fatalf("invalid native route: %+v", nativeOpen)
			}
			nativePreview := w.ResourceRequest(t.Context(), integrationCall,
				`{"id":"milo.resource.references","version":1,"provider":"example.metadata","resourceType":"record","operation":"preview","input":{"id":"1"}}`)
			var previewReply integrationReply
			var preview protocol.ResourcePreview
			if nativePreview.Error != nil || protocol.Decode([]byte(nativePreview.JSON), &previewReply) != nil ||
				previewReply.Route != nil || protocol.Decode(previewReply.Value, &preview) != nil || !preview.ValidFor(ref("record", "1")) {
				t.Fatalf("invalid native preview: %+v", nativePreview)
			}
			if missing := w.ResourceRequest(t.Context(), integrationCall,
				`{"id":"milo.resource.references","version":1,"provider":"example.metadata","resourceType":"record","operation":"open","input":{"id":"missing"}}`); missing.Error == nil {
				t.Fatal("native route opened a missing resource")
			}
			for _, request := range []struct{ method, payload string }{
				{"knowledge.graph", "{}"},
				{integrationCall, `{"id":"milo.resource.references","version":1,"provider":"example.metadata","resourceType":"record","operation":"search","input":{"search":"x"}}`},
				{integrationAvailable, `{"id":"milo.knowledge","version":1,"operation":"open"}`},
			} {
				if w.ResourceRequest(t.Context(), request.method, request.payload).Error == nil {
					t.Fatalf("native resource API accepted %s: %s", request.method, request.payload)
				}
			}
			query, _ := json.Marshal(protocol.ResourceNeighborQuery{Ref: refs[0], Direction: "outgoing"})
			nativeRelations := w.ResourceRequest(t.Context(), protocol.ResourceRelationsMethod, string(query))
			var relationPage protocol.ResourceNeighborPage
			if indexed {
				if nativeRelations.Error != nil || protocol.Decode([]byte(nativeRelations.JSON), &relationPage) != nil ||
					!relationPage.ValidFor(protocol.ResourceNeighborQuery{Ref: refs[0], Direction: "outgoing"}) || relationPage.Supported {
					t.Fatalf("resolve-only provider relations: %+v", nativeRelations)
				}
			} else if nativeRelations.Error == nil {
				t.Fatal("relations exposed without Knowledge service")
			}
			if peer := w.Call(t.Context(), fixture, sourceToken, protocol.ResourceRelationsMethod, string(query)); peer.Error == nil {
				t.Fatal("peer gained native relations access")
			}
			if reply := w.Call(t.Context(), owner, targetToken, integrationResolve, encode(refs[:1])); reply.Error == nil || reply.Error.Code != protocol.PermissionDenied {
				t.Fatalf("missing consumer opt-in: %+v", reply)
			}
			if reply := w.Call(t.Context(), fixture, sourceToken, integrationResolve, encode(make([]protocol.ResourceRef, 9))); reply.Error == nil || reply.Error.Code != protocol.InvalidArguments {
				t.Fatalf("oversized batch: %+v", reply)
			}
			if reply := w.Call(t.Context(), fixture, sourceToken, integrationCall,
				`{"id":"milo.resource.references","version":1,"provider":"example.metadata","resourceType":"record","operation":"resolve","input":{"id":"1"}}`); reply.Error == nil {
				t.Fatal("generic call bypassed metadata endpoint")
			}
			slow := []protocol.ResourceRef{ref("record", "slow")}
			payload := encode(slow)
			replies := make(chan Reply, 1)
			go func() { replies <- w.Call(t.Context(), fixture, sourceToken, integrationResolve, payload) }()
			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("resolver did not start")
			}
			w.Deactivate(owner, targetToken)
			select {
			case reply := <-replies:
				var result []protocol.ResourceDescriptor
				if reply.Error != nil || protocol.Decode([]byte(reply.JSON), &result) != nil ||
					len(result) != 1 || !result[0].ValidFor(slow[0]) || result[0].Status != protocol.ResourceUnavailable {
					t.Fatalf("deactivated provider disclosed metadata: %+v", reply)
				}
			case <-time.After(time.Second):
				t.Fatal("provider deactivation did not cancel resolution")
			}
		})
	}
}
