package plugins

import (
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestRelationTypeMetadata(t *testing.T) {
	m := basicManifest()
	m.Dictionaries = protocol.Dictionaries{
		"en": {"relationTitle": "Contains"},
		"ru": {"relationTitle": "Содержит"},
	}
	meta := protocol.ResourceRelationType{Kind: "contains", Presentation: protocol.RelationTypePresentation{
		Title: "Contains", TitleKey: "relationTitle", InverseTitle: "Contained in",
	}}
	provider := protocol.CapabilityProvider{
		Capability: protocol.Capability{ID: protocol.KnowledgeCapabilityID, Version: 1},
		Operations: []protocol.CapabilityOperation{{Name: "resolve", Handler: m.ID+".resolve"}, {Name: "relations-page", Handler: m.ID+".relations"}},
		RelationTypes: []protocol.ResourceRelationType{meta},
	}
	if !validRelationTypes(m, provider) {
		t.Fatal("valid relation presentation rejected")
	}
	family := meta
	family.Kind, family.Family = "relation", true
	provider.RelationTypes = append(provider.RelationTypes, family)
	if !validRelationTypes(m, provider) {
		t.Fatal("valid family rejected")
	}
	for name, modify := range map[string]func(*protocol.CapabilityProvider){
		"wrong capability": func(p *protocol.CapabilityProvider) { p.ID = protocol.ResourceReferencesCapabilityID },
		"resolve only": func(p *protocol.CapabilityProvider) { p.Operations = p.Operations[:1] },
		"duplicate": func(p *protocol.CapabilityProvider) { p.RelationTypes = append(p.RelationTypes, p.RelationTypes[0]) },
		"bad kind": func(p *protocol.CapabilityProvider) { p.RelationTypes[0].Kind = "Contains" },
		"bad family": func(p *protocol.CapabilityProvider) { p.RelationTypes[1].Kind = strings.Repeat("x", 63) },
		"no inverse": func(p *protocol.CapabilityProvider) { p.RelationTypes[0].Presentation.InverseTitle = "" },
		"missing key": func(p *protocol.CapabilityProvider) { p.RelationTypes[0].Presentation.TitleKey = "missing" },
		"bad icon": func(p *protocol.CapabilityProvider) { p.RelationTypes[0].Presentation.Icon = "https://example.test/icon.svg" },
	} {
		t.Run(name, func(t *testing.T) {
			copy := provider
			copy.RelationTypes = append([]protocol.ResourceRelationType{}, provider.RelationTypes...)
			modify(&copy)
			if validRelationTypes(m, copy) {
				t.Fatal("invalid metadata accepted")
			}
		})
	}
}
