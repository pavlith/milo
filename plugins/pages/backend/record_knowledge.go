package backend

import (
	"context"
	"database/sql"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
	"strconv"
)

type recordKnowledgeReader[R interface{ Scan(...any) error }] interface {
	QueryRowContext(context.Context, string, ...any) R
}

func recordKnowledgeToken[R interface{ Scan(...any) error }](ctx context.Context, reader recordKnowledgeReader[R], id string) (string, error) {
	_, token, err := recordKnowledgeMetadata(ctx, reader, id)
	return token, err
}

// Pin the title, schema/cells and independently saved body to one snapshot.
func recordKnowledgeMetadata[R interface{ Scan(...any) error }](ctx context.Context, reader recordKnowledgeReader[R], id string) (string, string, error) {
	var title string
	var collection, body int
	err := reader.QueryRowContext(ctx, `SELECT r.title,c.revision,coalesce(d.revision,0)
 FROM collection_records r JOIN collections c ON c.id=r.collection_id
 LEFT JOIN record_pages p ON p.record_id=r.id
 LEFT JOIN documents d ON d.id=p.document_id AND d.deleted=0
 WHERE r.id=? AND r.deleted=0 AND c.deleted=0`, id).Scan(&title, &collection, &body)
	if err != nil {
		return "", "", err
	}
	token := strconv.Itoa(collection)
	if body > 0 {
		token += ":" + strconv.Itoa(body)
	}
	return title, token + ":p3", nil
}

// Page text is owned by the record; embedded resources remain separately granted.
func appendRecordBody(ctx context.Context, tx *sql.Tx, id string, out *projectionText) (bool, error) {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT d.content FROM record_pages p JOIN documents d ON d.id=p.document_id WHERE p.record_id=? AND d.deleted=0`, id).Scan(&raw)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	text, partial, err := extractOwnedText([]byte(raw), "", out.preserveLines, out.maxBytes)
	if err != nil {
		return false, err
	}
	if text != "" {
		out.append("\n" + text)
	}
	return partial, nil
}

const recordKnowledgeSchema = `
CREATE TRIGGER knowledge_record_body_update AFTER UPDATE OF revision,deleted ON documents BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id)
 SELECT 'record',record_id FROM record_pages WHERE document_id=new.id
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_record_body_attach AFTER INSERT ON record_pages BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('record',new.record_id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
INSERT INTO knowledge_resource_changes(resource_type,resource_id)
 SELECT 'record',record_id FROM record_pages WHERE true
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
`

// Passage IDs are block IDs while Ref remains the canonical record. Only
// separately approved block revisions become cross-resource dependencies.
func (s *Store) ownedRecordPassages(ctx context.Context, req protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return protocol.ResourceContent{}, err
	}
	defer tx.Rollback()
	properties := req
	properties.MaxBytes = max(1, req.MaxBytes/3)
	text, partial, deps, err := recordProjection(ctx, tx, properties, false)
	if err != nil {
		return protocol.ResourceContent{}, err
	}
	fragment, ok := protocol.BoundResourceFragment(req, "properties", text, partial)
	if !ok {
		return protocol.ResourceContent{}, local.Invalid()
	}
	fragment.Dependencies = deps
	var raw []byte
	var bodyRevision int
	err = tx.QueryRowContext(ctx, `SELECT d.content,d.revision FROM record_pages p JOIN documents d ON d.id=p.document_id WHERE p.record_id=? AND d.deleted=0`, req.Ref.ID).Scan(&raw, &bodyRevision)
	if err == sql.ErrNoRows {
		text, partial, deps, err = recordProjection(ctx, tx, req, false)
		if err != nil {
			return protocol.ResourceContent{}, err
		}
		result, ok := protocol.BoundResourceContent(req, "properties", text, partial)
		if !ok {
			return protocol.ResourceContent{}, local.Invalid()
		}
		result.Fragments[0].Dependencies = deps
		return result, nil
	}
	if err != nil {
		return protocol.ResourceContent{}, err
	}
	bodyRequest := req
	bodyRequest.MaxBytes -= len(fragment.Text)
	bodyRequest.MaxFragments--
	body, err := documentPassages(ctx, bodyRequest, raw)
	if err != nil {
		return protocol.ResourceContent{}, err
	}
	body.Fragments = append([]protocol.ResourceFragment{fragment}, body.Fragments...)
	for i := 1; i < len(body.Fragments); i++ {
		f := &body.Fragments[i]
		for _, dep := range req.Dependencies {
			if dep.Ref.Type == "block" && dep.Ref.ID == f.FragmentID && dep.Revision == strconv.Itoa(bodyRevision) {
				f.Dependencies = []protocol.ResourceContentDependency{dep}
				break
			}
		}
	}
	if !body.ValidFor(req) {
		return protocol.ResourceContent{}, local.Invalid()
	}
	return body, nil
}

const recordProjectionSchema = `
INSERT INTO knowledge_resource_changes(resource_type,resource_id)
 SELECT 'record',record_id FROM record_pages WHERE true
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
`

// Retire previously indexed body documents while keeping their canonical
// records and blocks in the index.
const canonicalRecordIndexSchema = `
INSERT INTO knowledge_resource_changes(resource_type,resource_id)
 SELECT 'document',document_id FROM record_pages WHERE true
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
INSERT INTO knowledge_resource_changes(resource_type,resource_id)
 SELECT 'record',id FROM collection_records WHERE deleted=0
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
`
