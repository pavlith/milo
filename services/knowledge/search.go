package knowledge

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const MaxSearchResults = 25
const searchCandidateLimit = 100

// SearchHit carries live metadata and canonical provenance, not cached content.
type SearchHit struct {
	Resource Resource `json:"resource"`
	Match string `json:"match"`
	Snippet string `json:"snippet,omitempty"`
	Partial bool `json:"partial,omitempty"`
	Via *SearchProvenance `json:"via,omitempty"`
}

type SearchResult struct {
	Items []SearchHit `json:"items"`
	Incomplete bool `json:"incomplete"`
	Truncated bool `json:"truncated"`
}

// SearchTitles is the initial indexed discovery contract. It searches only
// published titles, then rechecks authorization, existence and live matching.
// It deliberately does not expose provider bodies or mutate the index.
func (s *Service) SearchTitles(parent context.Context, query string, limit int, authorize func(protocol.ResourceRef) bool) (SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 1024 || !utf8.ValidString(query) || strings.ContainsRune(query, 0) ||
		limit < 1 || limit > MaxSearchResults || authorize == nil {
		return SearchResult{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(parent, graphTimeout)
	defer cancel()
	refs, err := s.titleCandidates(ctx, query)
	if err != nil {
		return SearchResult{}, err
	}
	result := SearchResult{Items: []SearchHit{}, Truncated: len(refs) > searchCandidateLimit}
	for _, ref := range refs[:min(len(refs), searchCandidateLimit)] {
		if ctx.Err() != nil {
			result.Truncated = true
			break
		}
		if !ref.Valid() || !authorize(ref) {
			result.Incomplete = true
			continue
		}
		resource, err := s.Resolve(ctx, ref)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			result.Incomplete = true
			continue
		}
		if !strings.Contains(strings.ToLower(resource.Title), strings.ToLower(query)) {
			continue
		}
		if len(result.Items) == limit {
			result.Truncated = true
			break
		}
		result.Items = append(result.Items, SearchHit{Resource: resource, Match: "title"})
	}
	if err := parent.Err(); err != nil {
		return SearchResult{}, err
	}
	return result, nil
}

func (s *Service) titleCandidates(parent context.Context, query string) ([]protocol.ResourceRef, error) {
	ctx, cancel := context.WithTimeout(parent, operationTimeout)
	defer cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running() {
		return nil, ErrUnavailable
	}
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	// SQLite lower() is ASCII-only. Scan a bounded result set using a
	// registered Unicode-aware expression in the next FTS stage; for now
	// use literal case-sensitive matching plus ASCII case folding.
	rows, err := s.store.db.QueryContext(ctx, `SELECT owner,type,id FROM resources
WHERE instr(lower(title),lower(?))>0
ORDER BY CASE WHEN lower(title)=lower(?) THEN 0 WHEN instr(lower(title),lower(?))=1 THEN 1 ELSE 2 END,
owner,type,id LIMIT ?`, query, query, query, searchCandidateLimit+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	refs := []protocol.ResourceRef{}
	for rows.Next() {
		var ref protocol.ResourceRef
		if err := rows.Scan(&ref.Owner,&ref.Type,&ref.ID); err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, rows.Err()
}
