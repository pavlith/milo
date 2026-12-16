package protocol

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// ResourceContent is a separate, host-only capability operation. Search
// snippets and metadata approvals are not substitutes for content access.
const (
	ResourceContentVersion  = 1
	MaxResourceContentBytes = 8192
	ResourceContentTextKind = "text"
)

var resourceFragmentID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

type ResourceContentRequest struct {
	Version  int         `json:"version"`
	Ref      ResourceRef `json:"ref"`
	Revision string      `json:"revision"`
	MaxBytes int         `json:"maxBytes"`
}

func (q ResourceContentRequest) Valid() bool {
	return q.Version == ResourceContentVersion && q.Ref.Valid() &&
		strings.TrimSpace(q.Revision) != "" &&
		validProjectionText(q.Revision, MaxResourceRevisionBytes) &&
		q.MaxBytes > 0 && q.MaxBytes <= MaxResourceContentBytes
}

type ResourceContent struct {
	Version   int         `json:"version"`
	Ref       ResourceRef `json:"ref"`
	Revision  string      `json:"revision"`
	Supported bool        `json:"supported"`
	// FragmentID is a provider-chosen address local to Ref. The enclosing
	// Revision identifies the exact version of the cited fragment.
	FragmentID string `json:"fragmentId,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Text       string `json:"text"`
	Partial    bool   `json:"partial"`
}

func (r ResourceContent) ValidFor(q ResourceContentRequest) bool {
	if !q.Valid() || r.Version != q.Version || r.Ref != q.Ref || r.Revision != q.Revision {
		return false
	}
	if !r.Supported {
		return r.Text == "" && !r.Partial && r.FragmentID == "" && r.Kind == ""
	}
	return resourceFragmentID.MatchString(r.FragmentID) &&
		r.Kind == ResourceContentTextKind && validProjectionText(r.Text, q.MaxBytes)
}

// BoundResourceContent bounds provider-selected plain text at a UTF-8 rune
// boundary. It is not a sanitizer, an authorization check, or a wire budget.
func BoundResourceContent(q ResourceContentRequest, value string, partial bool) (ResourceContent, bool) {
	return BoundResourceFragment(q, "body", value, partial)
}

// BoundResourceFragment preserves a stable, provider-defined fragment
// address when the projection is shortened to the requested budget.
func BoundResourceFragment(q ResourceContentRequest, fragmentID, value string, partial bool) (ResourceContent, bool) {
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
	r := ResourceContent{
		Version: q.Version, Ref: q.Ref, Revision: q.Revision, Supported: true,
		FragmentID: fragmentID, Kind: ResourceContentTextKind, Text: value, Partial: partial,
	}
	return r, r.ValidFor(q)
}
