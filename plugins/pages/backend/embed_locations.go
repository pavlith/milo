package backend

import (
	"context"
	"database/sql"
	"errors"

	"github.com/pavlith/milo/sdk/go/local"
)

type CollectionEmbedRequest struct {
	CollectionID string `json:"collectionId"`
	After string `json:"after"`
}

type CollectionEmbedLocationRequest struct {
	CollectionID string `json:"collectionId"`
	BlockID string `json:"blockId"`
}

type EmbedLocation struct {
	BlockID string `json:"blockId"`
	DocumentID string `json:"documentId"`
	DocumentTitle string `json:"documentTitle"`
	DocumentRevision int `json:"documentRevision"`
	Position int `json:"position"`
	ViewID string `json:"viewId"`
	ViewTitle string `json:"viewTitle"`
}

type EmbedLocationPage struct {
	Items []EmbedLocation `json:"items"`
	Next string `json:"next"`
}

const embedLocationQuery = `SELECT b.id,d.id,d.title,d.revision,b.position,b.view_id,coalesce(v.title,'')
 FROM document_blocks b JOIN documents d ON d.id=b.document_id
 JOIN collections c ON c.id=b.collection_id AND c.deleted=0
 LEFT JOIN collection_views v ON v.id=b.view_id AND v.collection_id=b.collection_id AND v.deleted=0
 WHERE b.collection_id=? AND b.kind='collectionEmbed' AND b.active=1 AND d.deleted=0 AND d.blocks_indexed=1`

func embedLocationArgs(item *EmbedLocation) []any {
	return []any{&item.BlockID,&item.DocumentID,&item.DocumentTitle,&item.DocumentRevision,&item.Position,&item.ViewID,&item.ViewTitle}
}

// One live page, ordered by immutable block ID. Views are joined only
// within their owner collection; a missing target stays visible as missing.
func (s *Store) CollectionEmbeds(ctx context.Context, req CollectionEmbedRequest) (EmbedLocationPage,error) {
	if !local.ValidID(req.CollectionID) || (req.After!="" && !local.ValidID(req.After)) {
		return EmbedLocationPage{},local.Invalid()
	}
	tx,err:=s.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
	if err!=nil { return EmbedLocationPage{},err }
	defer tx.Rollback()
	var exists bool
	if err:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM collections WHERE id=? AND deleted=0)",req.CollectionID).Scan(&exists);err!=nil { return EmbedLocationPage{},err }
	if !exists { return EmbedLocationPage{},local.Unavailable() }
	rows,err:=tx.QueryContext(ctx,embedLocationQuery+" AND b.id>? ORDER BY b.id LIMIT ?",req.CollectionID,req.After,pageSize+1)
	if err!=nil { return EmbedLocationPage{},err }
	defer rows.Close()
	page:=EmbedLocationPage{Items:[]EmbedLocation{}}
	for rows.Next() {
		var item EmbedLocation
		if err:=rows.Scan(embedLocationArgs(&item)...);err!=nil { return EmbedLocationPage{},err }
		if len(page.Items)==pageSize {
			page.Next=page.Items[len(page.Items)-1].BlockID
			break
		}
		page.Items=append(page.Items,item)
	}
	if err:=rows.Err();err!=nil { return EmbedLocationPage{},err }
	return page,rows.Close()
}

// Re-resolve the exact location before navigation. A stale backlink must
// not open a block that was deleted or retargeted to another collection.
func (s *Store) CollectionEmbedLocation(ctx context.Context,req CollectionEmbedLocationRequest) (*EmbedLocation,error) {
	if !local.ValidID(req.CollectionID) || !local.ValidID(req.BlockID) { return nil,local.Invalid() }
	var item EmbedLocation
	err:=s.QueryRowContext(ctx,embedLocationQuery+" AND b.id=?",req.CollectionID,req.BlockID).Scan(embedLocationArgs(&item)...)
	if errors.Is(err,sql.ErrNoRows) { return nil,nil }
	if err!=nil { return nil,err }
	return &item,nil
}
