package protocol

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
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
	MaxResourceContentFragments    = 4
	MaxResourceContentQueryBytes   = 192
	MaxResourceContentHeadingBytes = 256
	MaxResourceContentPosition     = 1000000
	maxResourceFragmentIDBytes     = 64
)

var resourceFragmentID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,` + strconv.Itoa(maxResourceFragmentIDBytes-1) + `}$`)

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

// ResourceContent is the provider response for one exact resource revision.
// Every supported response has one or more flat fragments; unsupported
// responses contain an explicit empty array, never source text.
type ResourceContent struct {
	Version   int                `json:"version"`
	Ref       ResourceRef        `json:"ref"`
	Revision  string             `json:"revision"`
	Supported bool               `json:"supported"`
	Fragments []ResourceFragment `json:"fragments"`
}

// UnmarshalJSON requires the wire fields for which a Go zero value would
// otherwise make a missing or null field indistinguishable from a valid value.
func (r *ResourceContent) UnmarshalJSON(raw []byte) error {
	type response ResourceContent
	var wire struct {
		response
		Supported *bool             `json:"supported"`
		Fragments []json.RawMessage `json:"fragments"`
	}
	if err := Decode(raw, &wire); err != nil {
		return err
	}
	if wire.Supported == nil || wire.Fragments == nil || len(wire.Fragments) > MaxResourceContentFragments {
		return errors.New("invalid resource content fields")
	}
	content := ResourceContent(wire.response)
	content.Supported = *wire.Supported
	content.Fragments = make([]ResourceFragment, 0, len(wire.Fragments))
	for _, rawFragment := range wire.Fragments {
		var fragment struct {
			ResourceFragment
			Text    *string `json:"text"`
			Partial *bool   `json:"partial"`
		}
		if err := Decode(rawFragment, &fragment); err != nil {
			return err
		}
		if fragment.Text == nil || fragment.Partial == nil {
			return errors.New("invalid resource fragment fields")
		}
		value := fragment.ResourceFragment
		value.Text, value.Partial = *fragment.Text, *fragment.Partial
		content.Fragments = append(content.Fragments, value)
	}
	*r = content
	return nil
}

// ResourceFragment is a provider-chosen address and text within the
// enclosing resource revision. Position is a structural ordinal, not a byte offset.
type ResourceFragment struct {
	FragmentID string `json:"fragmentId"`
	Kind       string `json:"kind"`
	Text       string `json:"text"`
	Partial    bool   `json:"partial"`
	Position   *int   `json:"position,omitempty"`
	Heading    string `json:"heading,omitempty"`
	// Dependencies records only revisions actually represented in Text.
	Dependencies []ResourceContentDependency `json:"dependencies,omitempty"`
}

func (r ResourceContent) ValidFor(q ResourceContentRequest) bool {
	if !q.Valid() || r.Version != q.Version || r.Ref != q.Ref || r.Revision != q.Revision || r.Fragments == nil {
		return false
	}
	if !r.Supported {
		return len(r.Fragments) == 0
	}
	if len(r.Fragments) == 0 || len(r.Fragments) > max(1, q.MaxFragments) {
		return false
	}
	seen := make(map[string]bool, len(r.Fragments))
	remaining := q.MaxBytes
	for _, fragment := range r.Fragments {
		if !fragment.validFor(q) || seen[fragment.FragmentID] || len(fragment.Text) > remaining {
			return false
		}
		seen[fragment.FragmentID] = true
		remaining -= len(fragment.Text)
	}
	return true
}

// ResourceExcerpt is one admitted fragment bound to its exact source.
// Unlike a provider response it cannot contain other fragments. Knowledge
// uses this flat representation for ranked model context and local receipts.
type ResourceExcerpt struct {
	Version   int         `json:"version"`
	Ref       ResourceRef `json:"ref"`
	Revision  string      `json:"revision"`
	Supported bool        `json:"supported"`
	ResourceFragment
}

func (r ResourceExcerpt) ValidFor(q ResourceContentRequest) bool {
	return q.Valid() && r.Supported && r.Version == q.Version && r.Ref == q.Ref &&
		r.Revision == q.Revision && r.ResourceFragment.validFor(q)
}

func (r ResourceFragment) validFor(q ResourceContentRequest) bool {
	if !validResourceContentDependencies(q.Ref, r.Dependencies) {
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

// BoundResourceContent is the single-fragment provider convenience function.
// It uses the same response contract as multi-fragment providers.
func BoundResourceContent(q ResourceContentRequest, fragmentID, value string, partial bool) (ResourceContent, bool) {
	fragment, ok := BoundResourceFragment(q, fragmentID, value, partial)
	if !ok {
		return ResourceContent{}, false
	}
	r := ResourceContent{
		Version: q.Version, Ref: q.Ref, Revision: q.Revision, Supported: true,
		Fragments: []ResourceFragment{fragment},
	}
	return r, r.ValidFor(q)
}

// BoundResourceFragment bounds provider-selected plain text at a UTF-8 rune
// boundary while preserving its stable address. It is not a sanitizer,
// an authorization check, or a wire budget.
func BoundResourceFragment(q ResourceContentRequest, fragmentID, value string, partial bool) (ResourceFragment, bool) {
	if !q.Valid() || !utf8.ValidString(value) {
		return ResourceFragment{}, false
	}
	if len(value) > q.MaxBytes {
		value = value[:q.MaxBytes]
		for !utf8.ValidString(value) {
			value = value[:len(value)-1]
		}
		partial = true
	}
	r := ResourceFragment{FragmentID: fragmentID, Kind: ResourceContentTextKind, Text: value, Partial: partial}
	return r, r.validFor(q)
}
