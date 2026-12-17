package graph

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const MaxSearchResults = 25
const searchCandidateLimit = 100

// SearchHit carries live metadata and canonical provenance, not cached content.
type SearchHit struct {
	Resource Resource          `json:"resource"`
	Match    string            `json:"match"`
	Snippet  string            `json:"snippet,omitempty"`
	Partial  bool              `json:"partial,omitempty"`
	Via      *SearchProvenance `json:"via,omitempty"`
}

type SearchResult struct {
	Items      []SearchHit `json:"items"`
	Incomplete bool        `json:"incomplete"`
	Truncated  bool        `json:"truncated"`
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
		resource, err := s.resolveIndexed(ctx, ref)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			result.Incomplete = true
			continue
		}
		if !titleMatches(resource.Title, query) {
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

func titleMatches(title, query string) bool {
	title, query = strings.ToLower(title), strings.ToLower(query)
	if strings.Contains(title, query) {
		return true
	}
	if !strings.ContainsFunc(query, unicode.IsLetter) {
		return false
	}
	words := searchWords(query)
	titleWords := searchWords(title)
	for _, word := range words {
		if !slices.Contains(titleWords, word) {
			return false
		}
	}
	return len(words) != 0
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
	// Title-only term matching uses Unicode61. Order without FTS document
	// length or body statistics, which can reflect private content.
	querySQL := `SELECT owner,type,id FROM resources WHERE instr(lower(title),lower(?))>0`
	args := []any{query}
	if expression := fullTextQuery(query); expression != "" && strings.ContainsFunc(query, unicode.IsLetter) {
		querySQL += ` OR (owner,type,id) IN (
 SELECT d.owner,d.type,d.id FROM search_fts JOIN search_documents d ON d.rowid=search_fts.rowid
 WHERE search_fts MATCH ?)`
		args = append(args, "title : ("+expression+")")
	}
	querySQL += ` ORDER BY CASE WHEN lower(title)=lower(?) THEN 0 WHEN instr(lower(title),lower(?))=1 THEN 1 ELSE 2 END,
 owner,type,id LIMIT ?`
	args = append(args, query, query, searchCandidateLimit+1)
	rows, err := s.store.db.QueryContext(ctx, querySQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	refs := []protocol.ResourceRef{}
	for rows.Next() {
		var ref protocol.ResourceRef
		if err := rows.Scan(&ref.Owner, &ref.Type, &ref.ID); err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, rows.Err()
}
