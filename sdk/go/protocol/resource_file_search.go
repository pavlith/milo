package protocol

import (
	"regexp"
	"strings"
)

var fileSearchCursor = regexp.MustCompile(`^[A-Za-z0-9_=-]*$`)

type ResourceFileSearchRequest struct {
	Kind string `json:"kind"`
	Search string `json:"search"`
	After string `json:"after"`
}

func (q ResourceFileSearchRequest) Valid() bool {
	return (q.Kind == "file" || q.Kind == "image") &&
		strings.TrimSpace(q.Search) != "" && validProjectionText(q.Search, 192) &&
		len(q.After) <= 1024 && fileSearchCursor.MatchString(q.After)
}

type ResourceFileMatch struct {
	ID string `json:"id"`
	Name string `json:"name"`
}

type ResourceFileSearchPage struct {
	Items []ResourceFileMatch `json:"items"`
	Next string `json:"next"`
}

func (p ResourceFileSearchPage) ValidFor(owner, kind string) bool {
	if p.Items == nil || len(p.Items) > 24 || len(p.Next) > 1024 || !fileSearchCursor.MatchString(p.Next) {
		return false
	}
	seen := map[string]bool{}
	for _, item := range p.Items {
		if !(ResourceRef{Owner: owner, Type: kind, ID: item.ID}).Valid() || seen[item.ID] ||
			strings.TrimSpace(item.Name) == "" || !validProjectionText(item.Name, 512) {
			return false
		}
		seen[item.ID] = true
	}
	return true
}
