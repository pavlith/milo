package protocol

import (
	"strings"
	"unicode/utf8"
)

// ResourceContent is a separate, host-only capability operation. Search
// snippets and metadata approvals are not substitutes for content access.
const (
	ResourceContentVersion = 1
	MaxResourceContentBytes = 8192
)

type ResourceContentRequest struct {
	Version int `json:"version"`
	Ref ResourceRef `json:"ref"`
	Revision string `json:"revision"`
	MaxBytes int `json:"maxBytes"`
}

func (q ResourceContentRequest) Valid() bool {
	return q.Version == ResourceContentVersion && q.Ref.Valid() &&
		strings.TrimSpace(q.Revision) != "" &&
		validProjectionText(q.Revision, MaxResourceRevisionBytes) &&
		q.MaxBytes > 0 && q.MaxBytes <= MaxResourceContentBytes
}

type ResourceContent struct {
	Version int `json:"version"`
	Ref ResourceRef `json:"ref"`
	Revision string `json:"revision"`
	Supported bool `json:"supported"`
	Text string `json:"text"`
	Partial bool `json:"partial"`
}

func (r ResourceContent) ValidFor(q ResourceContentRequest) bool {
	return q.Valid() && r.Version == q.Version && r.Ref == q.Ref &&
		r.Revision == q.Revision && validProjectionText(r.Text, q.MaxBytes) &&
		(r.Supported || (r.Text == "" && !r.Partial))
}

// BoundResourceContent bounds provider-selected plain text at a UTF-8 rune
// boundary. It is not a sanitizer, an authorization check, or a wire budget.
func BoundResourceContent(q ResourceContentRequest, value string, partial bool) (ResourceContent, bool) {
	if !q.Valid() || !utf8.ValidString(value) {
		return ResourceContent{}, false
	}
	if len(value) > q.MaxBytes {
		value = value[:q.MaxBytes]
		for !utf8.ValidString(value) {
			value = value[:len(value)-1]
		}
		partial = true
	}
	r := ResourceContent{Version: q.Version, Ref: q.Ref, Revision: q.Revision, Supported: true, Text: value, Partial: partial}
	return r, r.ValidFor(q)
}
