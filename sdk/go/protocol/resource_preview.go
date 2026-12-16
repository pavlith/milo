package protocol

import "strings"

// Preview is a separate, explicitly opted-in disclosure contract.
// All fields are bounded plain text; no actions, URLs, markup or object payloads.
type ResourcePreviewField struct {
	Label ResourcePreviewLabel `json:"label"`
	Value string               `json:"value"`
}

type ResourcePreviewLabel struct {
	EN string `json:"en"`
	RU string `json:"ru"`
}

type ResourcePreview struct {
	Ref    ResourceRef          `json:"ref"`
	Fields []ResourcePreviewField `json:"fields"`
}

func (p ResourcePreview) ValidFor(ref ResourceRef) bool {
	if !ref.Valid() || p.Ref != ref || p.Fields == nil || len(p.Fields) > 8 {
		return false
	}
	for _, field := range p.Fields {
		if strings.TrimSpace(field.Label.EN) == "" || strings.TrimSpace(field.Label.RU) == "" ||
			!validProjectionText(field.Label.EN, 80) || !validProjectionText(field.Label.RU, 80) ||
			strings.TrimSpace(field.Value) == "" || !validProjectionText(field.Value, 512) {
			return false
		}
	}
	return true
}
