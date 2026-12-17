package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

// A record owns at most one body. The body uses the ordinary document
// storage and block catalog; block_id remains an independent binding.
// A record tombstone also retires its body in the same transaction.
const recordPageSchema = `
CREATE TABLE record_pages (
 record_id TEXT PRIMARY KEY REFERENCES collection_records(id),
 document_id TEXT NOT NULL UNIQUE REFERENCES documents(id)
);
CREATE TRIGGER record_page_delete_guard BEFORE UPDATE OF deleted ON documents
 WHEN OLD.deleted=0 AND NEW.deleted=1 AND EXISTS(
 SELECT 1 FROM record_pages p JOIN collection_records r ON r.id=p.record_id
 WHERE p.document_id=OLD.id AND r.deleted=0)
 BEGIN SELECT RAISE(ABORT,'delete owning record instead'); END;
CREATE TRIGGER record_page_retire AFTER UPDATE OF deleted ON collection_records
 WHEN OLD.deleted=0 AND NEW.deleted=1
 BEGIN
 UPDATE documents SET deleted=1,title='',title_key='',content='{}',revision=revision+1,updated=NEW.updated,blocks_indexed=1
 WHERE id=(SELECT document_id FROM record_pages WHERE record_id=NEW.id) AND deleted=0;
 UPDATE document_blocks SET active=0,collection_id='',view_id=''
 WHERE document_id=(SELECT document_id FROM record_pages WHERE record_id=NEW.id) AND active=1;
 DELETE FROM page_recovery WHERE id=(SELECT document_id FROM record_pages WHERE record_id=NEW.id);
 END;
`

type EnsureRecordPageRequest struct {
	Ref // owning collection revision
	RecordID string `json:"recordId"`
	RecordRevision int `json:"recordRevision"`
	DocumentID string `json:"documentId"`
}

// EnsureRecordPage materializes the empty body on demand. Retrying an
// already materialized live record is safe, even with an older revision.
func (s *Store) EnsureRecordPage(ctx context.Context, req EnsureRecordPageRequest) error {
	if !validCollectionRevision(req.Ref) || !local.ValidID(req.RecordID) ||
		!local.ValidID(req.DocumentID) || req.RecordRevision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var title, page string
		var revision, collectionRevision int
		err := tx.QueryRowContext(ctx, `SELECT r.title,r.revision,c.revision,coalesce(p.document_id,'')
 FROM collection_records r JOIN collections c ON c.id=r.collection_id
 LEFT JOIN record_pages p ON p.record_id=r.id
 WHERE r.id=? AND r.collection_id=? AND r.deleted=0 AND c.deleted=0`, req.RecordID, req.ID).
			Scan(&title, &revision, &collectionRevision, &page)
		if errors.Is(err, sql.ErrNoRows) { return local.Unavailable() }
		if err != nil { return err }
		if page != "" { return nil }
		if revision != req.RecordRevision || collectionRevision != req.Revision {
			return local.Unavailable()
		}
		body, entries, err := prepareBlocks(json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph"}]}}`), true)
		if err != nil { return err }
		if err := bumpCollection(ctx, tx, req.Ref); err != nil { return err }
		if err := insertDocument(ctx, tx, req.DocumentID, title, body); err != nil { return err }
		if err := replaceBlocks(ctx, tx, req.DocumentID, entries); err != nil { return err }
		_, err = tx.ExecContext(ctx, "INSERT INTO record_pages(record_id,document_id) VALUES(?,?)", req.RecordID, req.DocumentID)
		return err
	})
}

// Return metadata only; body reads continue through the chunked document API.
func (s *Store) RecordPageDocument(ctx context.Context, req documentID) (*Summary, error) {
	if !local.ValidID(req.ID) { return nil, local.Invalid() }
	var item Summary
	err := s.QueryRowContext(ctx, `SELECT d.id,d.revision,d.title,d.created,d.updated
 FROM record_pages p JOIN documents d ON d.id=p.document_id
 JOIN collection_records r ON r.id=p.record_id JOIN collections c ON c.id=r.collection_id
 WHERE p.record_id=? AND d.deleted=0 AND r.deleted=0 AND c.deleted=0`, req.ID).
		Scan(summaryArgs(&item)...)
	if errors.Is(err, sql.ErrNoRows) { return nil, nil }
	if err != nil { return nil, err }
	return &item, nil
}

// Document title edits synchronize the canonical record title. Property-only
// changes and body-only changes do not churn unrelated collection revisions.
func syncRecordPageTitle(ctx context.Context, tx *sql.Tx, document, title string, now int64) error {
	var record, collection, previous string
	var revision int
	err := tx.QueryRowContext(ctx, `SELECT r.id,c.id,r.title,c.revision
 FROM record_pages p JOIN collection_records r ON r.id=p.record_id
 JOIN collections c ON c.id=r.collection_id
 WHERE p.document_id=? AND r.deleted=0 AND c.deleted=0`, document).
		Scan(&record, &collection, &previous, &revision)
	if errors.Is(err, sql.ErrNoRows) { return nil }
	if err != nil { return err }
	if previous == title { return nil }
	if err := bumpCollection(ctx, tx, Ref{ID: collection, Revision: revision}); err != nil { return err }
	return local.Changed(tx.ExecContext(ctx, `UPDATE collection_records SET title=?,title_key=?,revision=revision+1,updated=?
 WHERE id=? AND collection_id=? AND deleted=0`, title, strings.ToLower(title), now, record, collection))
}
