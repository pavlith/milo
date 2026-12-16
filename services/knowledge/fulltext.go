package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type SearchContentResolver func(context.Context, protocol.ResourceSearchContentRequest) (protocol.ResourceSearchContent, error)

// AttachSearchContent is an activation-bound native registration, not a
// plugin-callable write API. The host binds the manifest's declared handler.
func (o *Owner) AttachSearchContent(resolve SearchContentResolver) error {
	s := o.service
	s.mu.Lock()
	defer s.mu.Unlock()
	if !o.active() || resolve == nil || o.searchContent != nil {
		return ErrInvalid
	}
	o.searchContent = resolve
	return nil
}

// RefreshSearchContent is explicitly requested by a trusted local caller.
// Revision pinning makes stale text ineligible even before reindexing.
func (s *Service) RefreshSearchContent(parent context.Context, ref protocol.ResourceRef, authorize func(protocol.ResourceRef) bool) (bool, error) {
	if !ref.Valid() || authorize == nil {
		return false, ErrInvalid
	}
	if !authorize(ref) {
		return false, ErrOwner
	}
	s.mu.Lock()
	owner := s.owners[ref.Owner]
	if owner == nil || !owner.active() {
		s.mu.Unlock()
		return false, ErrUnavailable
	}
	resolve := owner.searchContent
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(parent, graphTimeout)
	defer cancel()
	stop := context.AfterFunc(owner.ctx, cancel)
	defer stop()
	select {
	case owner.snapshotGate <- struct{}{}:
		defer func() { <-owner.snapshotGate }()
	case <-ctx.Done():
		return false, ctx.Err()
	}
	resource, err := s.Refresh(ctx, ref)
	if err != nil {
		return false, err
	}
	if resolve == nil || resource.Revision == "" {
		return false, nil
	}
	req := protocol.ResourceSearchContentRequest{Ref: ref, Revision: resource.Revision}
	result, err := resolve(ctx, req)
	if err != nil {
		return false, err
	}
	if result.Ref != ref || result.Revision != resource.Revision ||
		!local.TextOK(result.Text, protocol.MaxSearchContentBytes) ||
		(!result.Supported && (result.Text != "" || result.Partial)) {
		return false, ErrInvalid
	}
	current, err := s.Resolve(ctx, ref)
	if err != nil {
		return false, err
	}
	if current.Revision != resource.Revision || current.Title != resource.Title {
		return false, ErrUnavailable
	}
	err = owner.withStore(ctx, func(ctx context.Context, db *store) error {
		updated, err := db.db.ExecContext(ctx, `UPDATE search_documents SET content=?,partial=?
 WHERE owner=? AND type=? AND id=? AND revision=? AND title=?`,
			result.Text, result.Partial, ref.Owner, ref.Type, ref.ID, resource.Revision, resource.Title)
		if err != nil {
			return err
		}
		n, err := updated.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrUnavailable
		}
		return nil
	})
	return result.Supported, err
}

// Treat user input as words, not an FTS query language. No operators,
// column selectors, wildcards or quote injection are accepted.
func fullTextQuery(query string) string {
	words := searchWords(query)
	if len(words) > 16 {
		words = words[:16]
	}
	for i, word := range words {
		words[i] = "\"" + word + "\""
	}
	return strings.Join(words, " AND ")
}

func searchWords(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	})
}

type textCandidate struct {
	ref                      protocol.ResourceRef
	title, revision, snippet string
	body, partial            bool
}

// SearchFullText uses FTS5 BM25 candidate ordering, not a global scan of
// domains. Indexed content is disclosed only for a live matching revision
// and an active content-capable provider.
func (s *Service) SearchFullText(parent context.Context, query string, limit int, authorize func(protocol.ResourceRef) bool) (SearchResult, error) {
	return s.searchFullText(parent, query, limit, nil, authorize)
}

// A scope, when present, filters the FTS candidates before the candidate
// limit is applied. Private matches cannot crowd out approved resources.
func (s *Service) searchFullText(parent context.Context, query string, limit int, scope []protocol.ResourceRef, authorize func(protocol.ResourceRef) bool) (SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" || !local.TextOK(query, 1024) || limit < 1 || limit > MaxSearchResults || authorize == nil {
		return SearchResult{}, ErrInvalid
	}
	result := SearchResult{Items: []SearchHit{}}
	expression := fullTextQuery(query)
	if expression == "" {
		return result, parent.Err()
	}
	ctx, cancel := context.WithTimeout(parent, graphTimeout)
	defer cancel()
	candidates, err := s.fullTextCandidates(ctx, expression, scope)
	if err != nil {
		return SearchResult{}, err
	}
	result.Truncated = len(candidates) > searchCandidateLimit
	for _, c := range candidates[:min(len(candidates), searchCandidateLimit)] {
		if ctx.Err() != nil {
			result.Truncated = true
			break
		}
		if !c.ref.Valid() || !authorize(c.ref) {
			result.Incomplete = true
			continue
		}
		resource, err := s.Resolve(ctx, c.ref)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			result.Incomplete = true
			continue
		}
		if resource.Title != c.title || resource.Revision != c.revision {
			result.Incomplete = true
			continue
		}
		match := "title"
		if c.body {
			s.mu.Lock()
			owner := s.owners[c.ref.Owner]
			allowed := owner != nil && owner.active() && owner.searchContent != nil
			s.mu.Unlock()
			if !allowed || resource.Revision == "" {
				result.Incomplete = true
				continue
			}
			match = "content"
		}
		if len(result.Items) == limit {
			result.Truncated = true
			break
		}
		result.Items = append(result.Items, SearchHit{Resource: resource, Match: match, Snippet: boundedSnippet(c.snippet), Partial: c.partial})
	}
	if err := parent.Err(); err != nil {
		return SearchResult{}, err
	}
	return result, nil
}

func boundedSnippet(value string) string {
	if len(value) <= 509 {
		return value
	}
	value = value[:509]
	for !utf8.ValidString(value) {
		value = value[:len(value)-1]
	}
	return value + "…"
}

func (s *Service) fullTextCandidates(parent context.Context, expression string, scope []protocol.ResourceRef) ([]textCandidate, error) {
	ctx, cancel := context.WithTimeout(parent, operationTimeout)
	defer cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running() {
		return nil, ErrUnavailable
	}
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	query := `SELECT d.owner,d.type,d.id,d.title,d.revision,
 CASE WHEN search_fts.rowid IN (SELECT rowid FROM search_fts WHERE search_fts MATCH ?) THEN 0 ELSE 1 END,
 CASE WHEN search_fts.rowid IN (SELECT rowid FROM search_fts WHERE search_fts MATCH ?) THEN snippet(search_fts,0,'','',' … ',16)
 ELSE snippet(search_fts,1,'','',' … ',16) END,d.partial
 FROM search_fts JOIN search_documents d ON d.rowid=search_fts.rowid
 WHERE search_fts MATCH ?`
	titleExpression := "title : (" + expression + ")"
	args := []any{titleExpression, titleExpression, expression}
	if scope != nil {
		refs, err := json.Marshal(scope)
		if err != nil {
			return nil, err
		}
		query += ` AND (d.owner,d.type,d.id) IN (
 SELECT value->>'owner',value->>'type',value->>'id' FROM json_each(?))`
		args = append(args, string(refs))
	}
	query += ` ORDER BY bm25(search_fts,5.0,1.0),d.owner,d.type,d.id LIMIT ?`
	args = append(args, searchCandidateLimit+1)
	rows, err := s.store.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []textCandidate{}
	for rows.Next() {
		var c textCandidate
		if err := rows.Scan(&c.ref.Owner, &c.ref.Type, &c.ref.ID, &c.title, &c.revision, &c.body, &c.snippet, &c.partial); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}
