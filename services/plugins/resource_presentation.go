package plugins

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type referencePresentation struct {
	Title struct {
		EN string `json:"en"`
		RU string `json:"ru"`
	} `json:"title"`
	Icon string `json:"icon,omitempty"`
}

func validResourceTypeTitle(value string) bool {
	return strings.TrimSpace(value) != "" && len(value) <= 160 && utf8.ValidString(value) &&
		strings.IndexFunc(value, unicode.IsControl) < 0
}

func validResourcePresentation(m protocol.Manifest, p *protocol.ResourceTypePresentation) bool {
	if p == nil {
		return true
	}
	if !validResourceTypeTitle(p.Title) || !validContributionIcon(p.Icon) ||
		validateTranslation(m, p.TitleKey, 160) != nil {
		return false
	}
	en, ru := metadataText(m, p.TitleKey, p.Title)
	return validResourceTypeTitle(en) && validResourceTypeTitle(ru)
}

func resourcePresentation(m protocol.Manifest, p *protocol.ResourceTypePresentation) *referencePresentation {
	if p == nil || !validResourcePresentation(m, p) {
		return nil
	}
	result := &referencePresentation{Icon: p.Icon}
	result.Title.EN, result.Title.RU = metadataText(m, p.TitleKey, p.Title)
	return result
}

func resourceOperations(provider protocol.CapabilityProvider) []string {
	result := []string{"search", "open"}
	if slices.ContainsFunc(provider.Operations, func(op protocol.CapabilityOperation) bool { return op.Name == "resolve" }) {
		result = append(result, "resolve")
	}
	if slices.ContainsFunc(provider.Operations, func(op protocol.CapabilityOperation) bool { return op.Name == "preview" }) {
		result = append(result, "preview")
	}
	if slices.ContainsFunc(provider.Operations, func(op protocol.CapabilityOperation) bool { return op.Name == "media-read" }) {
		result = append(result, "media-read")
	}
	if slices.ContainsFunc(provider.Operations, func(op protocol.CapabilityOperation) bool { return op.Name == "file-search" }) {
		result = append(result, "file-search")
	}
	if slices.ContainsFunc(provider.Operations, func(op protocol.CapabilityOperation) bool { return op.Name == "file-import" }) {
		result = append(result, "file-import")
	}
	return result
}
