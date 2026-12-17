package plugins

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
)

var testCapability = protocol.Capability{ID: "example.lookup", Version: 1}

const lookupAvailable = `{"id":"example.lookup","version":1,"operation":"find"}`
const lookupCall = `{"id":"example.lookup","version":1,"operation":"find","input":{}}`

func capabilityUse() *protocol.Capabilities {
	return &protocol.Capabilities{Requires: []protocol.CapabilityUse{{Capability: testCapability, Operations: []string{"find"}}}}
}

func capabilityProvide(owner string) *protocol.Capabilities {
	return &protocol.Capabilities{Provides: []protocol.CapabilityProvider{{
		Capability: testCapability,
		Operations: []protocol.CapabilityOperation{{Name: "find", Handler: owner + ".lookup"}},
	}}}
}

func startPlugin(t *testing.T, w *Workbench, owner string) string {
	t.Helper()
	lease, err := w.Prepare(t.Context(), owner)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Commit(t.Context(), owner, lease.Session); err != nil {
		t.Fatal(err)
	}
	return lease.Session
}

func TestCapabilityLifecycleAndResolution(t *testing.T) {
	source := testBundle()
	source.Manifest.Permissions = []string{integrationCall}
	source.Manifest.Capabilities = capabilityUse()
	provide := func(owner string, handler func(context.Context, json.RawMessage) (protocol.IntegrationResult, error)) Bundle {
		bundle := testBundle()
		bundle.Manifest.ID = owner
		bundle.Manifest.Permissions = []string{integrationProvide}
		bundle.Manifest.Capabilities = capabilityProvide(owner)
		bundle.Backend = func() milo.Handler {
			return milo.Handler{Integrations: map[string]func(context.Context, json.RawMessage) (protocol.IntegrationResult, error){
				owner + ".lookup": handler,
			}}
		}
		return bundle
	}
	started := make(chan struct{}, 1)
	a := provide("example.alpha", func(ctx context.Context, _ json.RawMessage) (protocol.IntegrationResult, error) {
		started <- struct{}{}
		<-ctx.Done()
		return protocol.IntegrationResult{}, ctx.Err()
	})
	b := provide("example.beta", func(_ context.Context, _ json.RawMessage) (protocol.IntegrationResult, error) {
		return protocol.IntegrationResult{Value: json.RawMessage(`"beta"`)}, nil
	})
	host, _ := testHost(t, func(dir string, services Services) *Host {
		host, err := newBundled(dir, services, nil, "android-arm64", []Bundle{source, b, a})
		if err != nil {
			t.Fatal(err)
		}
		return host
	})
	w := NewWorkbench(host)
	sourceToken := startPlugin(t, w, fixture)
	available := func(expected bool) {
		t.Helper()
		reply := w.Call(t.Context(), fixture, sourceToken, integrationAvailable, lookupAvailable)
		if reply.Error != nil || (reply.JSON == "true") != expected {
			t.Fatalf("available = %+v, want %v", reply, expected)
		}
	}
	available(false)
	betaToken := startPlugin(t, w, b.Manifest.ID)
	available(true)
	alphaToken := startPlugin(t, w, a.Manifest.ID)

	callAndCancel := func(deactivate func()) {
		t.Helper()
		replies := make(chan Reply, 1)
		go func() { replies <- w.Call(t.Context(), fixture, sourceToken, integrationCall, lookupCall) }()
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("lowest active owner was not selected")
		}
		deactivate()
		select {
		case reply := <-replies:
			if reply.Error == nil || reply.Error.Code != protocol.Cancelled {
				t.Fatalf("expected cancelled call: %+v", reply)
			}
		case <-time.After(time.Second):
			t.Fatal("call did not cancel")
		}
	}
	callAndCancel(func() { w.Deactivate(a.Manifest.ID, alphaToken) })
	if reply := w.Call(t.Context(), fixture, sourceToken, integrationCall, lookupCall); reply.Error != nil || reply.JSON != `{"value":"beta"}` {
		t.Fatalf("fallback after provider removal: %+v", reply)
	}
	startPlugin(t, w, a.Manifest.ID)
	callAndCancel(func() { w.Deactivate(fixture, sourceToken) })
	if reply := w.Call(t.Context(), fixture, sourceToken, integrationCall, lookupCall); reply.Error == nil || reply.Error.Code != protocol.Unavailable {
		t.Fatalf("expired source lease accepted: %+v", reply)
	}
	w.Deactivate(b.Manifest.ID, betaToken)
}

func TestCapabilityManifestAuthorization(t *testing.T) {
	for name, modify := range map[string]func(*protocol.Manifest){
		"missing grant": func(m *protocol.Manifest) { m.Permissions = nil },
		"foreign handler": func(m *protocol.Manifest) {
			m.Capabilities.Provides[0].Operations[0].Handler = "example.foreign.lookup"
		},
		"undeclared action": func(m *protocol.Manifest) {
			m.Capabilities.Provides[0].Operations[0].Action = m.ID + ".open"
		},
		"duplicate operation": func(m *protocol.Manifest) {
			provider := &m.Capabilities.Provides[0]
			provider.Operations = append(provider.Operations, provider.Operations[0])
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := basicManifest()
			m.Permissions = []string{integrationProvide}
			m.Capabilities = capabilityProvide(m.ID)
			modify(&m)
			if err := validateContributions(m, true, true); err == nil {
				t.Fatal("invalid provider accepted")
			}
		})
	}
}

func TestStandaloneCapabilityTransport(t *testing.T) {
	if !strings.HasPrefix(currentPlatform(), "linux-") {
		t.Skip("requires Linux subprocess supervision")
	}
	host, _ := newTestHost(t)
	provider := basicManifest()
	provider.Capabilities = capabilityProvide(fixture)
	provider.Entrypoints.Backend = map[string]string{currentPlatform(): "fixture-backend"}
	provider.Permissions = []string{integrationProvide, "notify.publish"}
	source := basicManifest()
	source.ID = "example.consumer"
	source.Capabilities = capabilityUse()
	source.Permissions = []string{integrationCall}
	w := NewWorkbench(host)
	for _, manifest := range []protocol.Manifest{source, provider} {
		if err := w.Install(writeFixture(t, manifest)); err != nil {
			t.Fatal(err)
		}
	}
	startPlugin(t, w, fixture)
	token := startPlugin(t, w, source.ID)
	if reply := w.Call(t.Context(), source.ID, token, integrationCall, lookupCall); reply.Error != nil || reply.JSON != `{"value":"standalone"}` {
		t.Fatalf("standalone capability result: %+v", reply)
	}
	client := milo.NewClient(func(ctx context.Context, method string, params, result any) error {
		payload, err := json.Marshal(params)
		if err != nil {
			return err
		}
		value, failure := host.handler(host.find(source.ID, token))(ctx, method, payload)
		if failure != nil {
			return failure
		}
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		return protocol.Decode(data, result)
	})
	var value string
	if err := client.CallIntegration(t.Context(), testCapability, "find", struct{}{}, &value); err != nil || value != "standalone" {
		t.Fatalf("Go client result: %q, %v", value, err)
	}
}

func TestIntegrationCannotDispatchAnUndeclaredRoute(t *testing.T) {
	source := testBundle()
	source.Manifest.Permissions = []string{integrationCall}
	source.Manifest.Capabilities = capabilityUse()
	provider := testBundle()
	provider.Manifest.ID = "example.routes"
	owner := provider.Manifest.ID
	editor := owner + ".editor"
	provider.Manifest.Permissions = []string{integrationProvide, "action.register"}
	provider.Manifest.Capabilities = capabilityProvide(owner)
	provider.Manifest.Capabilities.Provides[0].Operations[0].Action = owner + ".open"
	provider.Manifest.Contributes.Editors = []protocol.Editor{{Entry: protocol.Entry{ID: editor, Title: "Example"}}}
	provider.Manifest.Contributes.Actions = []protocol.Action{
		{Entry: protocol.Entry{ID: owner + ".open", Title: "Open"}, Editor: editor},
		{Entry: protocol.Entry{ID: owner + ".other", Title: "Another action"}, Editor: editor},
	}
	calls := 0
	provider.Backend = func() milo.Handler {
		return milo.Handler{Integrations: map[string]func(context.Context, json.RawMessage) (protocol.IntegrationResult, error){
			owner + ".lookup": func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
				calls++
				return protocol.IntegrationResult{Action: &protocol.Reference{ID: owner + ".other"}}, nil
			},
		}}
	}
	host, _ := testHost(t, func(dir string, services Services) *Host {
		host, err := newBundled(dir, services, nil, "android-arm64", []Bundle{source, provider})
		if err != nil {
			t.Fatal(err)
		}
		return host
	})
	w := NewWorkbench(host)
	token := startPlugin(t, w, fixture)
	startPlugin(t, w, owner)
	if _, err := host.handler(host.find(fixture, token))(t.Context(), integrationCall, json.RawMessage(lookupCall)); err == nil || err.Code != protocol.Unavailable || calls != 0 {
		t.Fatalf("backend invoked UI-only operation: %v, %d calls", err, calls)
	}
	if reply := w.Call(t.Context(), fixture, token, integrationCall, lookupCall); reply.Error == nil || reply.Error.Code != protocol.PermissionDenied || calls != 1 {
		t.Fatalf("accepted undeclared action: %+v, %d calls", reply, calls)
	}
}

func TestCapabilityDialogRouteAuthorization(t *testing.T) {
	m := basicManifest()
	m.Permissions = []string{integrationProvide, "action.register"}
	m.Capabilities = capabilityProvide(m.ID)
	entry := protocol.Entry{ID: m.ID + ".dialog", Title: "Details"}
	m.Contributes.Dialogs = []protocol.Dialog{{Entry: entry, Resource: true}}
	m.Contributes.Actions = []protocol.Action{{
		Entry: protocol.Entry{ID: m.ID + ".open", Title: "Open"}, Dialog: entry.ID, AcceptsArguments: true,
	}}
	m.Capabilities.Provides[0].Operations[0].Action = m.ID + ".open"
	if err := validateContributions(m, true, true); err != nil {
		t.Fatalf("valid resource dialog capability rejected: %v", err)
	}
	m.Contributes.Actions[0].Dialog = "other.owner.dialog"
	if err := validateContributions(m, true, true); err == nil {
		t.Fatal("foreign dialog accepted")
	}
	m.Contributes.Actions[0].Dialog = ""
	if err := validateContributions(m, true, true); err == nil {
		t.Fatal("backend-only action accepted as a UI route")
	}
}

func TestResourceReferenceRouting(t *testing.T) {
	capability := protocol.Capability{ID: protocol.ResourceReferencesCapabilityID, Version: 1}
	source := testBundle()
	source.Manifest.Permissions = []string{integrationCall}
	source.Manifest.Capabilities = &protocol.Capabilities{Requires: []protocol.CapabilityUse{{
		Capability: capability, Operations: []string{"search", "open"},
	}}}
	provide := func(owner string, types ...string) Bundle {
		bundle := testBundle()
		bundle.Manifest.ID = owner
		bundle.Manifest.Permissions = []string{integrationProvide, "action.register"}
		bundle.Manifest.Capabilities = &protocol.Capabilities{}
		editor := owner + ".editor"
		bundle.Manifest.Contributes.Editors = []protocol.Editor{{Entry: protocol.Entry{ID: editor, Title: "Example"}}}
		bundle.Manifest.Contributes.Actions = nil
		handlers := map[string]func(context.Context, json.RawMessage) (protocol.IntegrationResult, error){}
		for _, kind := range types {
			search, open := owner+".search-"+kind, owner+".open-"+kind
			bundle.Manifest.Capabilities.Provides = append(bundle.Manifest.Capabilities.Provides, protocol.CapabilityProvider{
				Capability: capability, ResourceType: kind,
				Operations: []protocol.CapabilityOperation{
					{Name: "search", Handler: search},
					{Name: "open", Handler: open, Action: open},
				},
			})
			bundle.Manifest.Contributes.Actions = append(bundle.Manifest.Contributes.Actions, protocol.Action{
				Entry: protocol.Entry{ID: open, Title: "Open"}, Editor: editor,
			})
			handlers[search] = func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
				value, err := json.Marshal([]map[string]string{{"id": "r1", "name": owner + "/" + kind}})
				return protocol.IntegrationResult{Value: value}, err
			}
			handlers[open] = func(_ context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
				return protocol.IntegrationResult{Action: &protocol.Reference{ID: open}, Value: input}, nil
			}
		}
		bundle.Backend = func() milo.Handler { return milo.Handler{Integrations: handlers} }
		return bundle
	}
	alpha := provide("example.alpha", "record")
	alpha.Manifest.Permissions = append(alpha.Manifest.Permissions, integrationCall)
	alpha.Manifest.Capabilities.Requires = []protocol.CapabilityUse{{Capability: capability, Operations: []string{"search", "open"}}}
	alpha.Manifest.Capabilities.Provides[0].Presentation = &protocol.ResourceTypePresentation{Title: "Record", Icon: "table"}
	beta := provide("example.beta", "record", "block")
	host, _ := testHost(t, func(dir string, services Services) *Host {
		host, err := newBundled(dir, services, nil, "android-arm64", []Bundle{source, alpha, beta})
		if err != nil {
			t.Fatal(err)
		}
		return host
	})
	w := NewWorkbench(host)
	token := startPlugin(t, w, fixture)
	discover := func(expected string) {
		t.Helper()
		reply := w.Call(t.Context(), fixture, token, integrationDiscover, `{"id":"milo.resource.references","version":1}`)
		if reply.Error != nil || reply.JSON != expected {
			t.Fatalf("discover = %+v, want %s", reply, expected)
		}
	}
	discover(`[]`)
	alphaToken := startPlugin(t, w, alpha.Manifest.ID)
	discover(`[{"owner":"example.alpha","type":"record","presentation":{"title":{"en":"Record","ru":"Record"},"icon":"table"},"operations":["search","open"]}]`)
	betaToken := startPlugin(t, w, beta.Manifest.ID)
	discover(`[{"owner":"example.alpha","type":"record","presentation":{"title":{"en":"Record","ru":"Record"},"icon":"table"},"operations":["search","open"]},{"owner":"example.beta","type":"block","operations":["search","open"]},{"owner":"example.beta","type":"record","operations":["search","open"]}]`)
	if reply := w.Call(t.Context(), beta.Manifest.ID, betaToken, integrationDiscover, `{"id":"milo.resource.references","version":1}`); reply.Error == nil || reply.Error.Code != protocol.PermissionDenied {
		t.Fatalf("unauthorized discovery: %+v", reply)
	}
	call := func(owner, kind, operation, input string) Reply {
		req := protocol.IntegrationRequest{Capability: capability, Provider: owner, ResourceType: kind, Operation: operation, Input: json.RawMessage(input)}
		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		method := integrationCall
		if input == "" {
			method = integrationAvailable
		}
		return w.Call(t.Context(), fixture, token, method, string(raw))
	}
	for _, kind := range []string{"record", "block"} {
		if reply := call(beta.Manifest.ID, kind, "search", `{"search":"x"}`); reply.Error != nil || !strings.Contains(reply.JSON, "example.beta/"+kind) {
			t.Fatalf("wrong provider/type: %+v", reply)
		}
		reply := call(beta.Manifest.ID, kind, "open", `{"id":"r1"}`)
		var result integrationReply
		if reply.Error != nil || json.Unmarshal([]byte(reply.JSON), &result) != nil || result.Route == nil ||
			result.Route.Target != beta.Manifest.ID || result.Route.Session != betaToken || result.Route.Action.ID != beta.Manifest.ID+".open-"+kind {
			t.Fatalf("wrong open route: %+v", reply)
		}
	}
	withContext := call(beta.Manifest.ID, "record", "open", `{"id":"r1","context":{"owner":"example.beta","type":"view","id":"saved"}}`)
	var routed integrationReply
	var openInput protocol.ResourceOpenRequest
	if withContext.Error != nil || protocol.Decode([]byte(withContext.JSON), &routed) != nil ||
		routed.Route == nil || protocol.Decode(routed.Value, &openInput) != nil ||
		openInput.Context == nil || openInput.Context.ID != "saved" {
		t.Fatalf("provider-owned navigation context did not reach the handler: %+v", withContext)
	}
	foreignContext := call(beta.Manifest.ID, "record", "open", `{"id":"r1","context":{"owner":"example.alpha","type":"view","id":"saved"}}`)
	if foreignContext.Error == nil || foreignContext.Error.Code != protocol.InvalidArguments {
		t.Fatalf("foreign navigation context was accepted: %+v", foreignContext)
	}
	selfOpen := w.Call(t.Context(), alpha.Manifest.ID, alphaToken, integrationCall,
		`{"id":"milo.resource.references","version":1,"provider":"example.alpha","resourceType":"record","operation":"open","input":{"id":"r1"}}`)
	if selfOpen.Error != nil || protocol.Decode([]byte(selfOpen.JSON), &routed) != nil ||
		routed.Route == nil || routed.Route.Target != alpha.Manifest.ID || routed.Route.Session != alphaToken {
		t.Fatalf("owned dialog handoff did not return an authenticated route: %+v", selfOpen)
	}
	if reply := call(alpha.Manifest.ID, "block", "search", ""); reply.Error != nil || reply.JSON != "false" {
		t.Fatalf("undeclared resource type available: %+v", reply)
	}
	for _, reply := range []Reply{
		call("", "record", "search", `{"search":"x"}`),
		call(beta.Manifest.ID, "record", "open", `{"id":"bad/id"}`),
		call(beta.Manifest.ID, "record", "search", `{"search":"x","extra":true}`),
	} {
		if reply.Error == nil || reply.Error.Code != protocol.InvalidArguments {
			t.Fatalf("invalid reference call accepted: %+v", reply)
		}
	}
	w.Deactivate(beta.Manifest.ID, betaToken)
	discover(`[{"owner":"example.alpha","type":"record","presentation":{"title":{"en":"Record","ru":"Record"},"icon":"table"},"operations":["search","open"]}]`)
	if reply := call(beta.Manifest.ID, "record", "search", `{"search":"x"}`); reply.Error == nil || reply.Error.Code != protocol.Unavailable {
		t.Fatalf("inactive owner fell back to another provider: %+v", reply)
	}
}
