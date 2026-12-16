package backend

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
)

// Collections are independent of document bodies. Property definitions
// have stable identities, so renaming a column cannot orphan future cells.
const collectionSchema = `
CREATE TABLE collections (
 id TEXT PRIMARY KEY NOT NULL,
 title TEXT NOT NULL,
 title_key TEXT NOT NULL,
 revision INTEGER NOT NULL CHECK(revision > 0),
 created INTEGER NOT NULL,
 updated INTEGER NOT NULL,
 deleted INTEGER NOT NULL DEFAULT 0 CHECK(deleted IN (0,1))
);
CREATE INDEX collections_title ON collections(deleted,title_key,id);
CREATE TABLE collection_properties (
 id TEXT PRIMARY KEY NOT NULL,
 collection_id TEXT NOT NULL REFERENCES collections(id),
 name TEXT NOT NULL,
 name_key TEXT NOT NULL,
 kind TEXT NOT NULL CHECK(kind IN ('text','number','checkbox','date','reference')),
 position INTEGER NOT NULL CHECK(position >= 0),
 deleted INTEGER NOT NULL DEFAULT 0 CHECK(deleted IN (0,1))
);
CREATE UNIQUE INDEX collection_property_name ON collection_properties(collection_id,name_key) WHERE deleted=0;
CREATE INDEX collection_property_order ON collection_properties(collection_id,deleted,position,id);
`

const maxCollectionProperties = 32

type Collection struct {
	Summary
	Properties []CollectionProperty `json:"properties"`
}

type CollectionProperty struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Position int    `json:"position"`
}

type CollectionSaveRequest struct {
	Ref
	Title string `json:"title"`
}

type PropertySaveRequest struct {
	Ref
	PropertyID string `json:"propertyId"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Create     bool   `json:"create"`
}

type PropertyDeleteRequest struct {
	Ref
	PropertyID string `json:"propertyId"`
}

func validPropertyKind(kind string) bool {
	switch kind {
	case "text", "number", "checkbox", "date", "reference":
		return true
	}
	return false
}

// SaveCollection uses the same create-only/revision compare-and-swap
// contract as Documents. Its revision includes every schema mutation.
func (s *Store) SaveCollection(ctx context.Context, req CollectionSaveRequest) error {
	title := strings.TrimSpace(req.Title)
	if !validSaveHeader(req.Ref, title) {
		return local.Invalid()
	}
	now := time.Now().UnixMilli()
	if req.Revision == 0 {
		return local.Changed(s.ExecContext(ctx, `INSERT INTO collections(id,title,title_key,revision,created,updated)
 VALUES(?,?,?,1,?,?) ON CONFLICT(id) DO NOTHING`, req.ID, title, strings.ToLower(title), now, now))
	}
	return local.Changed(s.ExecContext(ctx, `UPDATE collections SET title=?,title_key=?,revision=revision+1,updated=?
 WHERE id=? AND revision=? AND deleted=0`, title, strings.ToLower(title), now, req.ID, req.Revision))
}

func (s *Store) CollectionMetadata(ctx context.Context, id string) (*Summary, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var item Summary
	err := s.QueryRowContext(ctx, "SELECT "+columns+" FROM collections WHERE id=? AND deleted=0", id).Scan(summaryArgs(&item)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Collection reads the header and its schema in the same read transaction.
func (s *Store) Collection(ctx context.Context, id string) (*Collection, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var item Collection
	item.Properties = []CollectionProperty{}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, "SELECT "+columns+" FROM collections WHERE id=? AND deleted=0", id).Scan(summaryArgs(&item.Summary)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,name,kind,position FROM collection_properties
 WHERE collection_id=? AND deleted=0 ORDER BY position,id LIMIT ?`, id, maxCollectionProperties+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var property CollectionProperty
		if err := rows.Scan(&property.ID, &property.Name, &property.Kind, &property.Position); err != nil {
			return nil, err
		}
		item.Properties = append(item.Properties, property)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(item.Properties) > maxCollectionProperties {
		return nil, local.Invalid()
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *Store) ListCollections(ctx context.Context, req ListRequest) (Page, error) {
	if !local.TextOK(req.Search, 192) {
		return Page{}, local.Invalid()
	}
	cursor, err := local.DecodeCursor(req.After)
	if err != nil {
		return Page{}, err
	}
	rows, err := s.QueryContext(ctx, "SELECT "+columns+`,title_key FROM collections WHERE deleted=0
 AND instr(title_key,?)>0 AND (title_key>? OR (title_key=? AND id>?))
 ORDER BY title_key,id LIMIT `+strconv.Itoa(pageSize+1), strings.ToLower(strings.TrimSpace(req.Search)), cursor.Key, cursor.Key, cursor.ID)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()
	page := Page{Items: []Summary{}}
	var last local.Cursor
	for rows.Next() {
		var item Summary
		var key string
		if err := rows.Scan(append(summaryArgs(&item), &key)...); err != nil {
			return Page{}, err
		}
		if len(page.Items) == pageSize {
			page.Next = last.Encode()
			break
		}
		page.Items = append(page.Items, item)
		last = local.Cursor{Key: key, ID: item.ID}
	}
	return page, rows.Err()
}

func validCollectionRevision(ref Ref) bool {
	return local.ValidID(ref.ID) && ref.Revision > 0
}

func bumpCollection(ctx context.Context, tx *sql.Tx, ref Ref) error {
	return local.Changed(tx.ExecContext(ctx, `UPDATE collections SET revision=revision+1,updated=?
 WHERE id=? AND revision=? AND deleted=0`, time.Now().UnixMilli(), ref.ID, ref.Revision))
}

// Property kind is immutable until an explicit, validated cell migration
// exists. Renames preserve ID/position. Failed schema edits roll back the
// collection revision as well as the property mutation.
func (s *Store) SaveProperty(ctx context.Context, req PropertySaveRequest) error {
	name := strings.TrimSpace(req.Name)
	if !validCollectionRevision(req.Ref) || !local.ValidID(req.PropertyID) ||
		name == "" || !local.TextOK(name, 120) || strings.ContainsFunc(name, unicode.IsControl) ||
		!validPropertyKind(req.Kind) {
		return local.Invalid()
	}
	key := strings.ToLower(name)
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		var duplicate bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM collection_properties
 WHERE collection_id=? AND deleted=0 AND name_key=? AND id<>?)`, req.ID, key, req.PropertyID).Scan(&duplicate); err != nil {
			return err
		}
		if duplicate {
			return local.Invalid()
		}
		if req.Create {
			var count, position int
			if err := tx.QueryRowContext(ctx, `SELECT count(*),coalesce(max(position),-1)+1 FROM collection_properties
 WHERE collection_id=? AND deleted=0`, req.ID).Scan(&count, &position); err != nil {
				return err
			}
			if count >= maxCollectionProperties {
				return local.Invalid()
			}
			return local.Changed(tx.ExecContext(ctx, `INSERT INTO collection_properties(id,collection_id,name,name_key,kind,position)
 VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, req.PropertyID, req.ID, name, key, req.Kind, position))
		}
		return local.Changed(tx.ExecContext(ctx, `UPDATE collection_properties SET name=?,name_key=?
 WHERE id=? AND collection_id=? AND kind=? AND deleted=0`, name, key, req.PropertyID, req.ID, req.Kind))
	})
}

func (s *Store) DeleteProperty(ctx context.Context, req PropertyDeleteRequest) error {
	if !validCollectionRevision(req.Ref) || !local.ValidID(req.PropertyID) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		if err := local.Changed(tx.ExecContext(ctx, `UPDATE collection_properties SET deleted=1,name='',name_key=''
 WHERE id=? AND collection_id=? AND deleted=0`, req.PropertyID, req.ID)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM collection_cells WHERE collection_id=? AND property_id=?", req.ID, req.PropertyID)
		return err
	})
}

// Retain collection, property and record identity tombstones. Remove cells
// and block bindings in the same transaction.
func (s *Store) DeleteCollection(ctx context.Context, ref Ref) error {
	if !validCollectionRevision(ref) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := local.Changed(tx.ExecContext(ctx, `UPDATE collections SET deleted=1,title='',title_key='',revision=revision+1,updated=?
 WHERE id=? AND revision=? AND deleted=0`, time.Now().UnixMilli(), ref.ID, ref.Revision)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE collection_properties SET deleted=1,name='',name_key=''
 WHERE collection_id=? AND deleted=0`, ref.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE collection_records SET deleted=1,title='',title_key='',block_id=NULL,revision=revision+1,updated=?
 WHERE collection_id=? AND deleted=0`, time.Now().UnixMilli(), ref.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE collection_views SET title='',title_key='',config='{}',deleted=1,revision=revision+1,updated=?
 WHERE collection_id=? AND deleted=0`, time.Now().UnixMilli(), ref.ID); err != nil {
			return err
		}
		if err := removeCollectionLinks(ctx, tx, ref.ID); err != nil { return err }
		if _, err := tx.ExecContext(ctx, `UPDATE collection_rollups SET deleted=1,name='',name_key='',property_id=NULL,revision=revision+1 WHERE collection_id=? AND deleted=0`, ref.ID); err != nil { return err }
		_, err := tx.ExecContext(ctx, "DELETE FROM collection_cells WHERE collection_id=?", ref.ID)
		return err
	})
}
