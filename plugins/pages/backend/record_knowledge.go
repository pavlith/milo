package backend

import (
	"context"
	"database/sql"
	"strconv"
)

// Record projections depend on schema/cells and independently saved page bodies.
// Keep body edits out of collection revisions while pinning every knowledge read.
func recordKnowledgeToken(ctx context.Context, tx interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, id string) (string, error) {
	var collection, body int
	err := tx.QueryRowContext(ctx, `SELECT c.revision,coalesce(d.revision,0)
 FROM collection_records r JOIN collections c ON c.id=r.collection_id
 LEFT JOIN record_pages p ON p.record_id=r.id
 LEFT JOIN documents d ON d.id=p.document_id AND d.deleted=0
 WHERE r.id=? AND r.deleted=0 AND c.deleted=0`, id).Scan(&collection, &body)
	if err != nil {
		return "", err
	}
	token := strconv.Itoa(collection)
	if body > 0 {
		token += ":" + strconv.Itoa(body)
	}
	return token, nil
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
