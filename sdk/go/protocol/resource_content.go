package protocol

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// ResourceContent is a separate, host-only capability operation. Search
// snippets and metadata approvals are not substitutes for content access.
const (
	ResourceContentVersion         = 1
	MaxResourceContentBytes        = 8192
	MaxResourceContentDependencies = 8
	ResourceContentTextKind        = "text"
	MaxResourceContentFragments   = 4
	MaxResourceContentQueryBytes  = 192
	MaxResourceContentHeadingBytes = 256
	MaxResourceContentPosition    = 1000000
)

var resourceFragmentID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

type ResourceContentRequest struct {
	Version  int         `json:"version"`
	Ref      ResourceRef `json:"ref"`
	Revision string      `json:"revision"`
	MaxBytes int         `json:"maxBytes"`
	// MaxFragments is the total number of passages allowed in this read.
	// Zero requests a single passage. Query contains plain search terms, not FTS syntax.
	MaxFragments int    `json:"maxFragments,omitempty"`
	Query        string `json:"query,omitempty"`
	// Dependencies lists exactly approved related revisions available for
	// derived values. Absence grants access only to Ref's own fields.
	Dependencies []ResourceContentDependency `json:"dependencies,omitempty"`
}

func (q ResourceContentRequest) Valid() bool {
	return q.Version == ResourceContentVersion && q.Ref.Valid() &&
		strings.TrimSpace(q.Revision) != "" &&
		validProjectionText(q.Revision, MaxResourceRevisionBytes) &&
		q.MaxBytes > 0 && q.MaxBytes <= MaxResourceContentBytes &&
		q.MaxFragments >= 0 && q.MaxFragments <= MaxResourceContentFragments &&
		validProjectionText(q.Query, MaxResourceContentQueryBytes) &&
		validResourceContentDependencies(q.Ref, q.Dependencies)
}

// ResourceContentDependency identifies an exact revision used to derive
// part of an owned resource's projection.
type ResourceContentDependency struct {
	Ref      ResourceRef `json:"ref"`
	Revision string      `json:"revision"`
}

func validResourceContentDependencies(source ResourceRef, dependencies []ResourceContentDependency) bool {
	if len(dependencies) > MaxResourceContentDependencies {
		return false
	}
	seen := make(map[ResourceRef]bool, len(dependencies))
	for _, dependency := range dependencies {
		ref := dependency.Ref
		if !ref.Valid() || ref.Owner != source.Owner || ref == source || seen[ref] ||
			strings.TrimSpace(dependency.Revision) == "" || !validProjectionText(dependency.Revision, MaxResourceRevisionBytes) {
			return false
		}
		seen[ref] = true
	}
	return true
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
	// Position is a provider-owned structural ordinal, not a byte offset.
	Position *int   `json:"position,omitempty"`
	Heading  string `json:"heading,omitempty"`
	// Additional contains other passages of this exact resource and revision.
	// Children must be leaves; the aggregate text and count share the request budget.
	Additional []ResourceContent `json:"additional,omitempty"`
	// Dependencies records only revisions actually represented in Text.
	Dependencies []ResourceContentDependency `json:"dependencies,omitempty"`
}

func (r ResourceContent) ValidFor(q ResourceContentRequest) bool {
	if !q.Valid() {
		return false
	}
	limit := max(1, q.MaxFragments)
	if len(r.Additional) >= limit || (!r.Supported && len(r.Additional) != 0) {
		return false
	}
	// Validate the root and every additional leaf against the same request.
	// Validation does not need to allocate the flattened assembly slice.
	first := r
	first.Additional = nil
	if !first.validPassage(q) {
		return false
	}
	if len(r.Additional) == 0 {
		return true
	}
	seen := map[string]bool{first.FragmentID: true}
	remaining := q.MaxBytes - len(first.Text)
	for _, fragment := range r.Additional {
		if !fragment.validPassage(q) || !fragment.Supported || seen[fragment.FragmentID] || len(fragment.Text) > remaining {
			return false
		}
		seen[fragment.FragmentID] = true
		remaining -= len(fragment.Text)
	}
	return true
}

// Passages returns a flat copy for assembly. Call only after ValidFor.
func (r ResourceContent) Passages() []ResourceContent {
	additional := r.Additional
	r.Additional = nil
	return append([]ResourceContent{r}, additional...)
}

func (r ResourceContent) validPassage(q ResourceContentRequest) bool {
	if len(r.Additional) != 0 || r.Version != q.Version || r.Ref != q.Ref || r.Revision != q.Revision {
		return false
	}
	if !r.Supported {
		return r.Text == "" && !r.Partial && r.FragmentID == "" && r.Kind == "" && len(r.Dependencies) == 0 && r.Position == nil && r.Heading == ""
	}
	if !validResourceContentDependencies(r.Ref, r.Dependencies) {
		return false
	}
	for _, dependency := range r.Dependencies {
		if !slices.Contains(q.Dependencies, dependency) {
			return false
		}
	}
	return resourceFragmentID.MatchString(r.FragmentID) &&
		r.Kind == ResourceContentTextKind && validProjectionText(r.Text, q.MaxBytes) &&
		(r.Position == nil || (*r.Position >= 0 && *r.Position <= MaxResourceContentPosition)) &&
		validProjectionText(r.Heading, MaxResourceContentHeadingBytes)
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
