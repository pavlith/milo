package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// KnowledgeRelations reads a complete outgoing snapshot from one committed
// document revision. The body and block catalog are updated in the same
// transaction by Save; no second mutable relation store is needed here.
func (s *Store) KnowledgeRelations(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var ref protocol.ResourceRef
	if protocol.Decode(input, &ref) != nil || !ref.Valid() || ref.Owner != ID || !local.ValidID(ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	result, _, err := s.relationSnapshot(ctx, ref, protocol.MaxResourceEdges)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}

// KnowledgeRelationPage derives stable pages from a single committed
// revision, rejecting changes between calls rather than mixing revisions.
func (s *Store) KnowledgeRelationPage(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req protocol.ResourceRelationRequest
	if protocol.Decode(input, &req) != nil || !req.Source.Valid() || req.Source.Owner != ID ||
		!local.ValidID(req.Source.ID) || req.Revision == "" || req.Offset < 0 ||
		req.Offset >= protocol.MaxPagedResourceEdges || req.Offset%protocol.MaxResourceEdges != 0 {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	result, revision, err := s.relationSnapshot(ctx, req.Source, protocol.MaxPagedResourceEdges)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if revision != req.Revision || req.Offset > len(result.Edges) ||
		(req.Offset > 0 && req.Offset == len(result.Edges)) {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	end := min(req.Offset+protocol.MaxResourceEdges, len(result.Edges))
	page := protocol.ResourceRelationPage{Source: req.Source, Revision: revision, Offset: req.Offset, Edges: result.Edges[req.Offset:end]}
	if end < len(result.Edges) {
		page.Next = end
	}
	value, err := json.Marshal(page)
	return protocol.IntegrationResult{Value: value}, err
}

func (s *Store) relationSnapshot(ctx context.Context, ref protocol.ResourceRef, limit int) (protocol.ResourceRelations, string, error) {
	if ref.Type == "collection" {
		item, err := s.CollectionMetadata(ctx, ref.ID)
		if err != nil {
			return protocol.ResourceRelations{}, "", err
		}
		if item == nil {
			return protocol.ResourceRelations{}, "", local.Unavailable()
		}
		// Record containment edges are added with the record store.
		return protocol.ResourceRelations{Source: ref, Edges: []protocol.ResourceEdge{}}, strconv.Itoa(item.Revision), nil
	}
	var id, body string
	var revision int
	var err error
	switch ref.Type {
	case "document":
		err = s.QueryRowContext(ctx, `SELECT id,content,revision FROM documents
 WHERE id=? AND deleted=0 AND blocks_indexed=1`, ref.ID).Scan(&id, &body, &revision)
	case "block":
		err = s.QueryRowContext(ctx, `SELECT d.id,d.content,d.revision FROM document_blocks b
 JOIN documents d ON d.id=b.document_id
 WHERE b.id=? AND b.active=1 AND d.deleted=0 AND d.blocks_indexed=1`, ref.ID).Scan(&id, &body, &revision)
	default:
		return protocol.ResourceRelations{}, "", local.Invalid()
	}
	if errors.Is(err, sql.ErrNoRows) {
		return protocol.ResourceRelations{}, "", local.Unavailable()
	}
	if err != nil {
		return protocol.ResourceRelations{}, "", err
	}
	result, err := documentRelationsLimit(ref, id, json.RawMessage(body), limit)
	if err != nil {
		return protocol.ResourceRelations{}, "", err
	}
	if err := ctx.Err(); err != nil {
		return protocol.ResourceRelations{}, "", err
	}
	return result, strconv.Itoa(revision), nil
}

// Only actual editor nodes participate, never extension attributes, plain
// text, display labels or marks. References belong to the nearest identified
// text block; legacy unassigned blocks fall back to their document.
func documentRelations(source protocol.ResourceRef, document string, raw json.RawMessage) (protocol.ResourceRelations, error) {
	return documentRelationsLimit(source, document, raw, protocol.MaxResourceEdges)
}

func documentRelationsLimit(source protocol.ResourceRef, document string, raw json.RawMessage, limit int) (protocol.ResourceRelations, error) {
	envelope, err := validatedContent(raw)
	if err != nil {
		return protocol.ResourceRelations{}, err
	}
	doc := protocol.ResourceRef{Owner: ID, Type: "document", ID: document}
	result := protocol.ResourceRelations{Source: source, Edges: []protocol.ResourceEdge{}}
	seen := map[protocol.ResourceEdge]bool{}
	found := source == doc
	add := func(from, target protocol.ResourceRef, kind string) error {
		if from != source || target == source {
			return nil
		}
		edge := protocol.ResourceEdge{Target: target, Kind: kind}
		if seen[edge] {
			return nil
		}
		if len(result.Edges) >= limit {
			// The host replaces the full snapshot; never publish a prefix.
			return local.Invalid()
		}
		seen[edge] = true
		result.Edges = append(result.Edges, edge)
		return nil
	}
	var walk func(map[string]any, protocol.ResourceRef) error
	walk = func(node map[string]any, parent protocol.ResourceRef) error {
		kind := node["type"].(string)
		attrs, _ := attributes(node)
		if textBlock(kind) {
			parent = doc
			if id, ok := attrs["blockId"].(string); ok {
				parent = protocol.ResourceRef{Owner: ID, Type: "block", ID: id}
				if parent == source {
					found = true
				}
				if err := add(doc, parent, "contains"); err != nil {
					return err
				}
			}
		}
		if kind == "resourceReference" {
			target, err := protocol.ParseResourceRef(attrs["uri"].(string))
			if err != nil {
				return local.Invalid()
			}
			if err := add(parent, target, "references"); err != nil {
				return err
			}
		}
		children, _ := node["content"].([]any)
		for _, child := range children {
			if err := walk(child.(map[string]any), parent); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(envelope["content"].(map[string]any), doc); err != nil {
		return protocol.ResourceRelations{}, err
	}
	if !found {
		return protocol.ResourceRelations{}, local.Unavailable()
	}
	return result, nil
}
