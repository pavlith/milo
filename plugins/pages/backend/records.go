package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const recordSchema = `
CREATE TABLE collection_records (
 id TEXT PRIMARY KEY NOT NULL,
 collection_id TEXT NOT NULL REFERENCES collections(id),
 title TEXT NOT NULL,
 title_key TEXT NOT NULL,
 block_id TEXT REFERENCES document_blocks(id),
 revision INTEGER NOT NULL CHECK(revision > 0),
 created INTEGER NOT NULL,
 updated INTEGER NOT NULL,
 deleted INTEGER NOT NULL DEFAULT 0 CHECK(deleted IN (0,1)),
 UNIQUE(collection_id,id)
);
CREATE INDEX collection_record_order ON collection_records(collection_id,deleted,title_key,id);
CREATE UNIQUE INDEX collection_record_block ON collection_records(collection_id,block_id) WHERE deleted=0 AND block_id IS NOT NULL;
CREATE UNIQUE INDEX collection_property_identity ON collection_properties(collection_id,id);
CREATE TABLE collection_cells (
 collection_id TEXT NOT NULL,
 record_id TEXT NOT NULL,
 property_id TEXT NOT NULL,
 value TEXT NOT NULL CHECK(json_valid(value) AND json_type(value) IN ('text','integer','real','true','false')),
 PRIMARY KEY(record_id,property_id),
 FOREIGN KEY(collection_id,record_id) REFERENCES collection_records(collection_id,id),
 FOREIGN KEY(collection_id,property_id) REFERENCES collection_properties(collection_id,id)
);
CREATE INDEX collection_cell_property ON collection_cells(collection_id,property_id);
`

// Bound collection containment to the complete-snapshot graph contract.
const maxCollectionRecords = protocol.MaxPagedResourceEdges
const cellPageSize = 4

type Record struct {
	Summary
	CollectionID string `json:"collectionId"`
	CollectionRevision int `json:"collectionRevision"`
	BlockID string `json:"blockId"`
}

type RecordSaveRequest struct {
 PreserveBinding bool `json:"preserveBinding,omitempty"`
 TemplateID *string `json:"templateId,omitempty"`
 TemplateRevision int `json:"templateRevision,omitempty"`
	Ref // collection identity and expected revision
	RecordID string `json:"recordId"`
	RecordRevision int `json:"recordRevision"`
	Title string `json:"title"`
	BlockID string `json:"blockId"`
	Changes []CellChange `json:"changes"`
}

type RecordDeleteRequest struct {
	Ref
	RecordID string `json:"recordId"`
	RecordRevision int `json:"recordRevision"`
}

type RecordListRequest struct {
	Ref
	Search string `json:"search"`
	After string `json:"after"`
}

type RecordPage struct {
	Items []Record `json:"items"`
	Next string `json:"next"`
}

type CellReadRequest struct {
	Ref
	RecordID string `json:"recordId"`
	After string `json:"after"`
}

type CellPage struct {
	Items []CellChange `json:"items"`
	Next string `json:"next"`
}

const recordColumns = "r.id,r.revision,r.title,r.created,r.updated,r.collection_id,c.revision,coalesce(r.block_id,'')"

func recordArgs(r *Record) []any {
	return append(summaryArgs(&r.Summary), &r.CollectionID, &r.CollectionRevision, &r.BlockID)
}

func (s *Store) RecordMetadata(ctx context.Context, id string) (*Record, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var item Record
	err := s.QueryRowContext(ctx, "SELECT "+recordColumns+` FROM collection_records r JOIN collections c ON c.id=r.collection_id
 WHERE r.id=? AND r.deleted=0 AND c.deleted=0`, id).Scan(recordArgs(&item)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func checkCollectionRevision(ctx context.Context, tx *sql.Tx, ref Ref) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM collections WHERE id=? AND revision=? AND deleted=0)", ref.ID, ref.Revision).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return local.Unavailable()
	}
	return nil
}

func readProperties(ctx context.Context, tx *sql.Tx, id string) ([]CollectionProperty, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id,name,kind,position FROM collection_properties WHERE collection_id=? AND deleted=0
 ORDER BY position,id LIMIT ?`, id, maxCollectionProperties+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	properties := []CollectionProperty{}
	for rows.Next() {
		var p CollectionProperty
		if err := rows.Scan(&p.ID, &p.Name, &p.Kind, &p.Position); err != nil {
			return nil, err
		}
		properties = append(properties, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(properties) > maxCollectionProperties {
		return nil, local.Invalid()
	}
	return properties, nil
}

// SaveRecord checks the collection and record CAS tokens, reads the active
// schema, validates the entire sparse patch, and commits all changes together.
func (s *Store) SaveRecord(ctx context.Context, req RecordSaveRequest) error {
	title := strings.TrimSpace(req.Title)
	if (req.PreserveBinding&&(req.RecordRevision==0||req.BlockID!=""))||!validCollectionRevision(req.Ref) || !validSaveHeader(Ref{ID:req.RecordID, Revision:req.RecordRevision}, title) ||
		(req.BlockID != "" && !local.ValidID(req.BlockID)) || len(req.Changes) > maxCollectionProperties {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
        if req.RecordRevision==0 {
            var template string;var revision int
            if req.TemplateID!=nil { template=*req.TemplateID;revision=req.TemplateRevision
                if template!=""&&(!local.ValidID(template)||revision<1){return local.Invalid()}
            } else {
                err:=tx.QueryRowContext(ctx,"SELECT id,revision FROM collection_templates WHERE collection_id=? AND deleted=0 AND is_default=1",req.ID).Scan(&template,&revision)
                if err!=nil&&!errors.Is(err,sql.ErrNoRows){return err}
            }
            if template!="" {
                if req.BlockID!="" {return local.Invalid()}
                document,err:=newPageIdentity();if err!=nil{return err}
                return instantiateTemplate(ctx,tx,InstantiateTemplateRequest{TemplateRef:TemplateRef{Ref:req.Ref,TemplateID:template,TemplateRevision:revision},RecordID:req.RecordID,DocumentID:document,Title:title,Changes:req.Changes})
            }
        } else if req.TemplateID!=nil||req.TemplateRevision!=0 {return local.Invalid()}
		properties, err := readProperties(ctx, tx, req.ID)
		if err != nil {
			return err
		}
		var patch []CellChange
		if len(req.Changes) != 0 {
			patch, err = NormalizeCellChanges(properties, req.Changes)
			if err != nil {
				return err
			}
		}
		var oldBlock string
		if req.RecordRevision > 0 {
			err := tx.QueryRowContext(ctx, `SELECT coalesce(block_id,'') FROM collection_records
 WHERE id=? AND collection_id=? AND revision=? AND deleted=0`, req.RecordID, req.ID, req.RecordRevision).Scan(&oldBlock)
			if errors.Is(err, sql.ErrNoRows) {
				return local.Unavailable()
			}
			if err != nil {
				return err
			}
		}
        if req.PreserveBinding {req.BlockID=oldBlock}
		// A retained dangling binding is not revalidated on unrelated edits.
		// New bindings must point to a live, persisted local block.
		if req.BlockID != "" && req.BlockID != oldBlock {
			var exists bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM document_blocks b JOIN documents d ON d.id=b.document_id
 WHERE b.id=? AND b.active=1 AND d.deleted=0 AND d.blocks_indexed=1)`, req.BlockID).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				return local.Unavailable()
			}
		}
		if req.BlockID != "" {
			var duplicate bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM collection_records
 WHERE collection_id=? AND block_id=? AND id<>? AND deleted=0)`, req.ID, req.BlockID, req.RecordID).Scan(&duplicate); err != nil {
				return err
			}
			if duplicate {
				return local.Invalid()
			}
		}
		now := time.Now().UnixMilli()
		if req.RecordRevision == 0 {
			var count int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM collection_records WHERE collection_id=? AND deleted=0", req.ID).Scan(&count); err != nil {
				return err
			}
			if count >= maxCollectionRecords {
				return local.Invalid()
			}
			err = local.Changed(tx.ExecContext(ctx, `INSERT INTO collection_records(id,collection_id,title,title_key,block_id,revision,created,updated)
 VALUES(?,?,?,?,nullif(?,''),1,?,?) ON CONFLICT(id) DO NOTHING`, req.RecordID, req.ID, title, strings.ToLower(title), req.BlockID, now, now))
		} else {
			err = local.Changed(tx.ExecContext(ctx, `UPDATE collection_records SET title=?,title_key=?,block_id=nullif(?,''),revision=revision+1,updated=?
 WHERE id=? AND collection_id=? AND revision=? AND deleted=0`, title, strings.ToLower(title), req.BlockID, now, req.RecordID, req.ID, req.RecordRevision))
		}
		if err != nil {
			return err
		}
		if req.RecordRevision > 0 {
			if _, err := tx.ExecContext(ctx, `UPDATE documents SET title=?,title_key=?,revision=revision+1,updated=?
 WHERE id=(SELECT document_id FROM record_pages WHERE record_id=?) AND deleted=0 AND title<>?`, title, strings.ToLower(title), now, req.RecordID, title); err != nil {
				return err
			}
		}
		for _, change := range patch {
			if string(change.Value) == "null" {
				_, err = tx.ExecContext(ctx, "DELETE FROM collection_cells WHERE collection_id=? AND record_id=? AND property_id=?", req.ID, req.RecordID, change.PropertyID)
			} else {
				_, err = tx.ExecContext(ctx, `INSERT INTO collection_cells(collection_id,record_id,property_id,value) VALUES(?,?,?,?)
 ON CONFLICT(record_id,property_id) DO UPDATE SET value=excluded.value`, req.ID, req.RecordID, change.PropertyID, string(change.Value))
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) DeleteRecord(ctx context.Context, req RecordDeleteRequest) error {
	if !validCollectionRevision(req.Ref) || !local.ValidID(req.RecordID) || req.RecordRevision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		if err := local.Changed(tx.ExecContext(ctx, `UPDATE collection_records SET title='',title_key='',block_id=NULL,deleted=1,revision=revision+1,updated=?
 WHERE id=? AND collection_id=? AND revision=? AND deleted=0`, time.Now().UnixMilli(), req.RecordID, req.ID, req.RecordRevision)); err != nil {
			return err
		}
		if err := removeRecordLinks(ctx, tx, req.ID, req.RecordID); err != nil { return err }
		_, err := tx.ExecContext(ctx, "DELETE FROM collection_cells WHERE collection_id=? AND record_id=?", req.ID, req.RecordID)
		return err
	})
}

func (s *Store) ListRecords(ctx context.Context, req RecordListRequest) (RecordPage, error) {
	if !validCollectionRevision(req.Ref) || !local.TextOK(req.Search, 192) {
		return RecordPage{}, local.Invalid()
	}
	cursor, err := local.DecodeCursor(req.After)
	if err != nil {
		return RecordPage{}, err
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly:true})
	if err != nil {
		return RecordPage{}, err
	}
	defer tx.Rollback()
	if err := checkCollectionRevision(ctx, tx, req.Ref); err != nil {
		return RecordPage{}, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+recordColumns+`,r.title_key FROM collection_records r JOIN collections c ON c.id=r.collection_id
 WHERE r.collection_id=? AND r.deleted=0 AND c.deleted=0 AND instr(r.title_key,?)>0
 AND (r.title_key>? OR (r.title_key=? AND r.id>?)) ORDER BY r.title_key,r.id LIMIT ?`, req.ID, strings.ToLower(strings.TrimSpace(req.Search)), cursor.Key, cursor.Key, cursor.ID, pageSize+1)
	if err != nil {
		return RecordPage{}, err
	}
	defer rows.Close()
	page := RecordPage{Items: []Record{}}
	var last local.Cursor
	for rows.Next() {
		var item Record
		var key string
		if err := rows.Scan(append(recordArgs(&item), &key)...); err != nil {
			return RecordPage{}, err
		}
		if len(page.Items) == pageSize {
			page.Next = last.Encode()
			break
		}
		page.Items = append(page.Items, item)
		last = local.Cursor{Key:key,ID:item.ID}
	}
	if err := rows.Err(); err != nil {
		return RecordPage{}, err
	}
	return page, rows.Close()
}

// Read cells separately from row metadata to remain below the 64 KiB
// reply bound even when every text scalar needs JSON escaping.
func (s *Store) ReadCells(ctx context.Context, req CellReadRequest) (CellPage, error) {
	if !validCollectionRevision(req.Ref) || !local.ValidID(req.RecordID) ||
		(req.After != "" && !local.ValidID(req.After)) {
		return CellPage{}, local.Invalid()
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly:true})
	if err != nil {
		return CellPage{}, err
	}
	defer tx.Rollback()
	if err := checkCollectionRevision(ctx, tx, req.Ref); err != nil {
		return CellPage{}, err
	}
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM collection_records WHERE id=? AND collection_id=? AND deleted=0)", req.RecordID, req.ID).Scan(&exists); err != nil {
		return CellPage{}, err
	}
	if !exists {
		return CellPage{}, local.Unavailable()
	}
	if s.bridge != nil {
		if page, ok, err := s.dataCells(ctx, tx, req); ok || err != nil {
			return page, err
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT v.property_id,v.value,p.kind FROM collection_cells v JOIN collection_properties p
 ON p.id=v.property_id AND p.collection_id=v.collection_id
 WHERE v.collection_id=? AND v.record_id=? AND p.deleted=0 AND v.property_id>? ORDER BY v.property_id LIMIT ?`, req.ID, req.RecordID, req.After, cellPageSize+1)
	if err != nil {
		return CellPage{}, err
	}
	defer rows.Close()
	page := CellPage{Items: []CellChange{}}
	for rows.Next() {
		var item CellChange
		var value, kind string
		if err := rows.Scan(&item.PropertyID, &value, &kind); err != nil {
			return CellPage{}, err
		}
		if len(page.Items) == cellPageSize {
			page.Next = page.Items[len(page.Items)-1].PropertyID
			break
		}
		item.Value, err = NormalizeCellValue(kind, json.RawMessage(value))
		if err != nil {
			return CellPage{}, err
		}
		page.Items = append(page.Items, item)
	}
	if err := rows.Err(); err != nil {
		return CellPage{}, err
	}
	return page, rows.Close()
}
