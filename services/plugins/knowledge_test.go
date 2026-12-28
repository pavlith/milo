package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
	knowledge "github.com/pavlith/milo/services/graph"
)

func knowledgeProvider(owner string) *protocol.Capabilities {
	return &protocol.Capabilities{Provides: []protocol.CapabilityProvider{{
		Capability: protocol.Capability{ID: protocol.KnowledgeCapabilityID, Version: 1},
		Operations: []protocol.CapabilityOperation{{Name: "resolve", Handler: owner + ".knowledge-resolve"}},
	}}}
}

func TestKnowledgeProviderLease(t *testing.T) {
	bundle := testBundle()
	bundle.Manifest.Permissions = []string{integrationProvide}
	bundle.Manifest.Capabilities = knowledgeProvider(bundle.Manifest.ID)
	ref := protocol.ResourceRef{Owner: bundle.Manifest.ID, Type: "item", ID: "1"}
	bundle.Backend = func() milo.Handler {
		return milo.Handler{Integrations: map[string]func(context.Context, json.RawMessage) (protocol.IntegrationResult, error){
			bundle.Manifest.ID + ".knowledge-resolve": func(_ context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
				var requested protocol.ResourceRef
				if err := protocol.Decode(input, &requested); err != nil {
					return protocol.IntegrationResult{}, err
				}
				if requested != ref {
					return protocol.IntegrationResult{}, errors.New("wrong reference")
				}
				value, err := json.Marshal(protocol.ResourceLookup{Status: "found", Resource: &protocol.ResourceProjection{Ref: ref, Title: "Fixture", Revision: "1"}})
				return protocol.IntegrationResult{Value: value}, err
			},
		}}
	}
	host, _ := testHost(t, func(dir string, services Services) *Host {
		services.Data = data.New(dir)
		var err error
		services.Knowledge, err = knowledge.New(services.Data)
		if err != nil {
			t.Fatal(err)
		}
		host, err := newBundled(dir, services, nil, "android-arm64", []Bundle{bundle})
		if err != nil {
			t.Fatal(err)
		}
		return host
	})
	k := host.services.Knowledge
	w := NewWorkbench(host)
	if _, err := k.Resolve(t.Context(), ref); !errors.Is(err, knowledge.ErrUnavailable) {
		t.Fatalf("inactive provider: %v", err)
	}
	token := startPlugin(t, w, bundle.Manifest.ID)
	got, err := k.Refresh(t.Context(), ref)
	if err != nil || got.Ref != ref || got.Title != "Fixture" {
		t.Fatalf("resolution: %+v %v", got, err)
	}
	w.Deactivate(bundle.Manifest.ID, token)
	if _, err := k.Resolve(t.Context(), ref); !errors.Is(err, knowledge.ErrUnavailable) {
		t.Fatalf("expired provider: %v", err)
	}
	startPlugin(t, w, bundle.Manifest.ID)
	if _, err := k.Resolve(t.Context(), ref); err != nil {
		t.Fatalf("reactivated provider: %v", err)
	}
}

func TestKnowledgeCapabilityIsHostOnly(t *testing.T) {
	m := basicManifest()
	m.Permissions = []string{integrationCall}
	m.Capabilities = &protocol.Capabilities{Requires: []protocol.CapabilityUse{{
		Capability: protocol.Capability{ID: protocol.KnowledgeCapabilityID, Version: 1},
		Operations: []string{"resolve"},
	}}}
	if err := validateContributions(m, true, true); err == nil {
		t.Fatal("peer-plugin knowledge access accepted")
	}
	m.Permissions = []string{integrationProvide}
	m.Capabilities = knowledgeProvider(m.ID)
	if err := validateContributions(m, true, true); err != nil {
		t.Fatal(err)
	}
	m.Capabilities.Provides[0].Operations[0].Name = "other"
	if err := validateContributions(m, true, true); err == nil {
		t.Fatal("invalid knowledge operation accepted")
	}
}

func TestPagedKnowledgeProviderDeclaration(t *testing.T) {
	m := basicManifest()
	m.Permissions = []string{integrationProvide}
	m.Capabilities = knowledgeProvider(m.ID)
	provider := &m.Capabilities.Provides[0]
	provider.Operations = append(provider.Operations, protocol.CapabilityOperation{
		Name: "relations-page", Handler: m.ID + ".knowledge-relations-page",
	})
	if err := validateContributions(m, true, true); err != nil {
		t.Fatal(err)
	}
	provider.Operations = append(provider.Operations, protocol.CapabilityOperation{
		Name: "relations", Handler: m.ID + ".knowledge-relations",
	})
	if err := validateContributions(m, true, true); err == nil {
		t.Fatal("ambiguous relation contract accepted")
	}
}
