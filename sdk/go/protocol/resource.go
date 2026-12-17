package protocol

import (
	"errors"
	"regexp"
	"strings"
)

// ResourceRef identifies an object owned by a plugin or trusted module.
// It is independent of editor routes, action IDs and activation sessions.
// Valid checks syntax only; the host and owner must authorize and resolve it.
type ResourceRef struct {
	Owner string `json:"owner"`
	Type  string `json:"type"`
	ID    string `json:"id"`
}

// ResourceOpenRequest carries an optional provider-owned navigation context.
// The provider validates its relationship to the resource being opened.
type ResourceOpenRequest struct {
	ID      string       `json:"id"`
	Context *ResourceRef `json:"context,omitempty"`
}

func (r ResourceOpenRequest) ValidFor(owner, kind string) bool {
	ref := ResourceRef{Owner: owner, Type: kind, ID: r.ID}
	return ref.Valid() && (r.Context == nil || (r.Context.Owner == owner && r.Context.Valid()))
}

var (
	resourceOwner = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$`)
	resourceType  = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	resourceID    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._~:-]*$`)
)

func (r ResourceRef) Valid() bool {
	return len(r.Owner) <= 90 && resourceOwner.MatchString(r.Owner) &&
		len(r.Type) <= 64 && resourceType.MatchString(r.Type) &&
		len(r.ID) <= 256 && resourceID.MatchString(r.ID)
}

// URI returns the canonical resource address, or an empty string if invalid.
func (r ResourceRef) URI() string {
	if !r.Valid() {
		return ""
	}
	return "milo://" + r.Owner + "/" + r.Type + "/" + r.ID
}

// ParseResourceRef accepts canonical addresses only, without URL normalization.
func ParseResourceRef(uri string) (ResourceRef, error) {
	const prefix = "milo://"
	if len(uri) > len(prefix)+90+64+256+2 || !strings.HasPrefix(uri, prefix) {
		return ResourceRef{}, errors.New("invalid resource reference")
	}
	parts := strings.Split(uri[len(prefix):], "/")
	if len(parts) != 3 {
		return ResourceRef{}, errors.New("invalid resource reference")
	}
	ref := ResourceRef{Owner: parts[0], Type: parts[1], ID: parts[2]}
	if !ref.Valid() {
		return ResourceRef{}, errors.New("invalid resource reference")
	}
	return ref, nil
}
