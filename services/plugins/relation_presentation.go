package plugins

import (
	"slices"
	"strings"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// Relation metadata is optional and only belongs to the source-owner's
// host-only relation provider. It is not a predicate allowlist or a grant.
func validRelationTypes(m protocol.Manifest, provider protocol.CapabilityProvider) bool {
	types := provider.RelationTypes
	if len(types) == 0 {
		return true
	}
	if len(types) > 64 || provider.ID != protocol.KnowledgeCapabilityID ||
		!slices.ContainsFunc(provider.Operations, func(op protocol.CapabilityOperation) bool {
			return op.Name == "relations" || op.Name == "relations-page"
		}) {
		return false
	}
	seen := map[string]bool{}
	for _, item := range types {
		if !protocol.ValidRelationKind(item.Kind) || seen[item.Kind] ||
			(item.Family && (len(item.Kind) > protocol.MaxRelationKindLength-2 || strings.HasSuffix(item.Kind, "-"))) {
			return false
		}
		seen[item.Kind] = true
		p := item.Presentation
		if p.Icon != "" && !validContributionIcon(p.Icon) && p.Icon != "table" {
			return false
		}
		for _, label := range []struct{ title, key string }{{p.Title, p.TitleKey}, {p.InverseTitle, p.InverseTitleKey}} {
			if !validResourceTypeTitle(label.title) || validateTranslation(m, label.key, 160) != nil {
				return false
			}
			en, ru := metadataText(m, label.key, label.title)
			if !validResourceTypeTitle(en) || !validResourceTypeTitle(ru) {
				return false
			}
		}
	}
	return true
}
