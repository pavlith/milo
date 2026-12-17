package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// KnowledgeContent projects only the requested resource from a live revision.
// Embedded and referenced resources must be fetched through their own grants.
func (s *Store) KnowledgeContent(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req protocol.ResourceContentRequest
	if protocol.Decode(input, &req) != nil || !req.Valid() || req.Ref.Owner != ID || !local.ValidID(req.Ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	if req.Ref.Type == "document" || (req.Ref.Type == "record" && req.MaxFragments > 1 && req.MaxBytes > 1) {
		var result protocol.ResourceContent
		var err error
		if req.Ref.Type == "record" {
			result, err = s.ownedRecordPassages(ctx, req)
		} else {
			result, err = s.ownedDocumentPassages(ctx, req)
		}
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		value, err := json.Marshal(result)
		return protocol.IntegrationResult{Value: value}, err
	}
	var text string
	var partial bool
	var dependencies []protocol.ResourceContentDependency
	var err error
	switch req.Ref.Type {
	case "block":
		text, partial, err = s.ownedDocumentText(ctx, req.Ref, req.Revision, true, req.MaxBytes)
	case "record":
		text, partial, dependencies, err = s.ownedRecordContent(ctx, req)
	case "collection":
		text, partial, err = s.ownedCollectionContent(ctx, req)
	case "view":
		text, partial, err = s.ownedViewContent(ctx, req)
	default:
		return protocol.IntegrationResult{}, local.Invalid()
	}
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	fragmentID := "body"
	if req.Ref.Type == "block" {
		fragmentID = req.Ref.ID
	}
	result, ok := protocol.BoundResourceContent(req, fragmentID, text, partial)
	if !ok {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	result.Fragments[0].Dependencies = dependencies
	if !result.ValidFor(req) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}

func (s *Store) ownedRecordContent(ctx context.Context, req protocol.ResourceContentRequest) (string, bool, []protocol.ResourceContentDependency, error) {
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", false, nil, err
	}
	defer tx.Rollback()
	return recordProjection(ctx, tx, req, true)
}

func recordProjection(ctx context.Context, tx *sql.Tx, req protocol.ResourceContentRequest, includeBody bool) (string, bool, []protocol.ResourceContentDependency, error) {
	var err error
	var title, collectionID, collectionTitle string
	var recordRevision int
	var revision int
	var hasExternalValues bool
	err = tx.QueryRowContext(ctx, `SELECT r.title,c.id,c.title,r.revision,c.revision,
 r.block_id IS NOT NULL
 OR EXISTS (SELECT 1 FROM collection_record_links l WHERE l.collection_id=c.id AND l.record_id=r.id)
 FROM collection_records r JOIN collections c ON c.id=r.collection_id
 WHERE r.id=? AND r.deleted=0 AND c.deleted=0`, req.Ref.ID).Scan(&title, &collectionID, &collectionTitle, &recordRevision, &revision, &hasExternalValues)
	if err != nil {
		return "", false, nil, err
	}
	token, err := recordKnowledgeToken(ctx, tx, req.Ref.ID)
	if err != nil {
		return "", false, nil, err
	}
	if token != req.Revision {
		return "", false, nil, local.Unavailable()
	}
	rows, err := tx.QueryContext(ctx, `SELECT p.name,p.kind,v.value FROM collection_cells v JOIN collection_properties p
 ON p.id=v.property_id AND p.collection_id=v.collection_id
 WHERE v.collection_id=? AND v.record_id=? AND p.deleted=0 ORDER BY p.position,p.id LIMIT ?`,
		collectionID, req.Ref.ID, maxCollectionProperties)
	if err != nil {
		return "", false, nil, err
	}
	defer rows.Close()
	out := projectionText{preserveLines: true, maxBytes: req.MaxBytes}
	out.append(title)
	out.append(fmt.Sprintf("\nCollection: %s (%s)\nRecord revision: %d\nCollection revision: %d", collectionTitle, protocol.ResourceRef{Owner: ID, Type: "collection", ID: collectionID}.URI(), recordRevision, revision))
	for rows.Next() {
		var name, kind, raw string
		if err := rows.Scan(&name, &kind, &raw); err != nil {
			return "", false, nil, err
		}
		if kind == "reference" {
			hasExternalValues = true
			continue
		}
		value, err := NormalizeCellValue(kind, json.RawMessage(raw))
		if err != nil {
			return "", false, nil, err
		}
		out.append(fmt.Sprintf("\n%s (%s): %s", name, kind, value))
		if out.partial {
			text, _ := out.result()
			return text, true, nil, nil
		}
	}
	if err := rows.Err(); err != nil {
		return "", false, nil, err
	}
	if err := rows.Close(); err != nil {
		return "", false, nil, err
	}
	bodyPartial := false
	if includeBody {
		bodyPartial, err = appendRecordBody(ctx, tx, req.Ref.ID, &out)
	}
	if err != nil {
		return "", false, nil, err
	}
	dependencies, incomplete, err := appendApprovedRollups(ctx, tx, collectionID, req, &out)
	if err != nil {
		return "", false, nil, err
	}
	text, partial := out.result()
	return text, partial || bodyPartial || incomplete || hasExternalValues, dependencies, nil
}

func (s *Store) ownedCollectionContent(ctx context.Context, req protocol.ResourceContentRequest) (string, bool, error) {
	collection, err := s.Collection(ctx, req.Ref.ID)
	if err != nil {
		return "", false, err
	}
	if collection == nil || strconv.Itoa(collection.Revision) != req.Revision {
		return "", false, local.Unavailable()
	}
	out := projectionText{preserveLines: true, maxBytes: req.MaxBytes}
	out.append(collection.Title)
	for _, field := range collection.Properties {
		out.append(fmt.Sprintf("\n%s (%s)", field.Name, field.Kind))
	}
	// Relation and rollup definitions are owned schema, not linked values.
	// Pin both reads to the same collection revision; do not resolve target
	// collections or expose their IDs, property values or filter contents.
	ref := Ref{ID: req.Ref.ID, Revision: collection.Revision}
	relations, err := s.ListRelations(ctx, ref)
	if err != nil {
		return "", false, err
	}
	for _, relation := range relations {
		out.append(fmt.Sprintf("\n%s (relation %s)", relation.Name, relation.Cardinality))
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback()
	if err := checkCollectionRevision(ctx, tx, ref); err != nil {
		return "", false, err
	}
	rollups, err := listRollupDefinitions(ctx, tx, req.Ref.ID)
	if err != nil {
		return "", false, err
	}
	for _, rollup := range rollups {
		out.append(fmt.Sprintf("\n%s (rollup %s)", rollup.Name, rollup.Operation))
	}
	text, _ := out.result()
	// Collection membership and values belong to separately addressable records.
	return text, true, nil
}

func (s *Store) ownedViewContent(ctx context.Context, req protocol.ResourceContentRequest) (string, bool, error) {
	var title string
	var revision int
	var raw []byte
	err := s.QueryRowContext(ctx, `SELECT v.title,v.revision,v.config FROM collection_views v
 JOIN collections c ON c.id=v.collection_id WHERE v.id=? AND v.deleted=0 AND c.deleted=0`,
		req.Ref.ID).Scan(&title, &revision, &raw)
	if err != nil {
		return "", false, err
	}
	if strconv.Itoa(revision) != req.Revision {
		return "", false, local.Unavailable()
	}
	var config CollectionViewConfig
	if protocol.Decode(raw, &config) != nil {
		return "", false, local.Invalid()
	}
	layout := config.Layout
	switch layout {
	case "":
		layout = "table"
	case "table", "board", "list", "grid":
	default:
		return "", false, local.Invalid()
	}
	out := projectionText{preserveLines: true, maxBytes: req.MaxBytes}
	out.append(fmt.Sprintf("%s\nLayout: %s\nColumn count: %d\nSort fields: %d\nGrouped: %t\nFiltered: %t",
		title, layout, len(config.Columns), len(config.Query.Sort), config.Query.Group != "", config.Query.Filter != nil))
	text, _ := out.result()
	// Never evaluate a view or return its stored filter values from this operation.
	return text, true, nil
}
