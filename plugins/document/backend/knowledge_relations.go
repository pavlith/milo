package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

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
	var id, body string
	var err error
	switch ref.Type {
	case "document":
		err = s.QueryRowContext(ctx, `SELECT id,content FROM documents
 WHERE id=? AND deleted=0 AND blocks_indexed=1`, ref.ID).Scan(&id, &body)
	case "block":
		err = s.QueryRowContext(ctx, `SELECT d.id,d.content FROM document_blocks b
 JOIN documents d ON d.id=b.document_id
 WHERE b.id=? AND b.active=1 AND d.deleted=0 AND d.blocks_indexed=1`, ref.ID).Scan(&id, &body)
	default:
		return protocol.IntegrationResult{}, local.Invalid()
	}
	if errors.Is(err, sql.ErrNoRows) {
		// A missing source is not an authoritative empty relation snapshot.
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	result, err := documentRelations(ref, id, json.RawMessage(body))
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return protocol.IntegrationResult{}, err
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}

// Only actual editor nodes participate, never extension attributes, plain
// text, display labels or marks. References belong to the nearest identified
// text block; legacy unassigned blocks fall back to their document.
func documentRelations(source protocol.ResourceRef, document string, raw json.RawMessage) (protocol.ResourceRelations, error) {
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
		if len(result.Edges) >= protocol.MaxResourceEdges {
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
