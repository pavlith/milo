package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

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


func recordEditorResource(id string) string { return "record:"+id }

// Route document and block references into their owning record's editor.
func (s *Store) documentEditorResource(ctx context.Context,id string)(string,error){
	if !local.ValidID(id){return "",local.Invalid()}
	var record string
	err:=s.QueryRowContext(ctx,`SELECT coalesce(p.record_id,'') FROM documents d
 LEFT JOIN record_pages p ON p.document_id=d.id WHERE d.id=? AND d.deleted=0`,id).Scan(&record)
	if errors.Is(err,sql.ErrNoRows){return "",local.Unavailable()}
	if err!=nil{return "",err}
	if record!=""{return recordEditorResource(record),nil}
	return id,nil
}

type RecordPageNeighbor struct {
	ID string `json:"id"`
	Title string `json:"title"`
}
type RecordPageNavigation struct {
	CollectionID string `json:"collectionId"`
	CollectionTitle string `json:"collectionTitle"`
	CollectionRevision int `json:"collectionRevision"`
	ViewID string `json:"viewId,omitempty"`
	Previous *RecordPageNeighbor `json:"previous"`
	Next *RecordPageNeighbor `json:"next"`
}

func (s *Store) RecordNavigation(ctx context.Context,id,viewID string)(*RecordPageNavigation,error){
	if !local.ValidID(id) || (viewID!="" && !local.ValidID(viewID)){return nil,local.Invalid()}
	tx,err:=s.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
	if err!=nil{return nil,err}
	defer tx.Rollback()
	var nav RecordPageNavigation
	var key string
	err=tx.QueryRowContext(ctx,`SELECT c.id,c.title,c.revision,r.title_key FROM collection_records r
 JOIN collections c ON c.id=r.collection_id WHERE r.id=? AND r.deleted=0 AND c.deleted=0`,id).
		Scan(&nav.CollectionID,&nav.CollectionTitle,&nav.CollectionRevision,&key)
	if errors.Is(err,sql.ErrNoRows){return nil,nil}
	if err!=nil{return nil,err}
	if viewID != "" {
		view, err := readCollectionView(ctx, tx, nav.CollectionID, viewID)
		if err != nil {
			return nil, err
		}
		if view != nil && view.Valid {
			nav.ViewID = viewID
			return &nav, readRecordViewNeighbors(ctx, tx, id, view.Config.Query, &nav)
		}
	}
	for _, direction:=range []struct{query string; target **RecordPageNeighbor}{
		{`SELECT id,title FROM collection_records WHERE collection_id=? AND deleted=0
 AND (title_key<? OR (title_key=? AND id<?)) ORDER BY title_key DESC,id DESC LIMIT 1`,&nav.Previous},
		{`SELECT id,title FROM collection_records WHERE collection_id=? AND deleted=0
 AND (title_key>? OR (title_key=? AND id>?)) ORDER BY title_key,id LIMIT 1`,&nav.Next},
	}{
		var item RecordPageNeighbor
		err=tx.QueryRowContext(ctx,direction.query,nav.CollectionID,key,key,id).Scan(&item.ID,&item.Title)
		if errors.Is(err,sql.ErrNoRows){continue}
		if err!=nil{return nil,err}
		*direction.target=&item
	}
	return &nav,nil
}

func readRecordViewNeighbors(ctx context.Context, tx *sql.Tx, id string, view RecordViewSpec, nav *RecordPageNavigation) error {
	from, order, args, err := recordViewQuery(ctx, tx, nav.CollectionID, view)
	if err != nil {
		return err
	}
	var previousID, previousTitle, nextID, nextTitle sql.NullString
	err = tx.QueryRowContext(ctx, `WITH ordered AS (
 SELECT r.id,lag(r.id) OVER positions AS previous_id,lag(r.title) OVER positions AS previous_title,
 lead(r.id) OVER positions AS next_id,lead(r.title) OVER positions AS next_title`+
		from+" WINDOW positions AS (ORDER BY "+order+`))
 SELECT previous_id,previous_title,next_id,next_title FROM ordered WHERE id=?`, append(args, id)...).
		Scan(&previousID, &previousTitle, &nextID, &nextTitle)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // The record may have stopped matching after an edit.
	}
	if err != nil {
		return err
	}
	if previousID.Valid {
		nav.Previous = &RecordPageNeighbor{ID: previousID.String, Title: previousTitle.String}
	}
	if nextID.Valid {
		nav.Next = &RecordPageNeighbor{ID: nextID.String, Title: nextTitle.String}
	}
	return nil
}
