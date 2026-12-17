package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const RecordResourceOwner = "milo.data"

type RecordRelation struct {
	CollectionID string               `json:"collectionId"`
	RecordID     string               `json:"recordId"`
	FieldID      string               `json:"fieldId"`
	Position     int                  `json:"position"`
	Target       protocol.ResourceRef `json:"target"`
}

type RelationPage struct {
	Items      []RecordRelation `json:"items"`
	NextOffset *int             `json:"nextOffset,omitempty"`
}

func RecordReference(collectionID, recordID string) (protocol.ResourceRef, error) {
	if !local.ValidID(collectionID) || !local.ValidID(recordID) {
		return protocol.ResourceRef{}, ErrInvalid
	}
	return protocol.ResourceRef{Owner: RecordResourceOwner, Type: "record", ID: collectionID + ":" + recordID}, nil
}

func parseInternalRef(ref protocol.ResourceRef) (string, string, error) {
	cid, rid, ok := strings.Cut(ref.ID, ":")
	if ref.Owner != RecordResourceOwner || ref.Type != "record" || !ok || !local.ValidID(cid) || !local.ValidID(rid) {
		return "", "", ErrRelation
	}
	return cid, rid, nil
}

func relationTargets(field Field, raw json.RawMessage) ([]string, error) {
	if string(raw) == "null" {
		return nil, nil
	}
	switch field.Kind {
	case FieldReference, FieldFile:
		var uri string
		if err := json.Unmarshal(raw, &uri); err != nil {
			return nil, err
		}
		return []string{uri}, nil
	case FieldMultiFile:
		var uris []string
		if err := json.Unmarshal(raw, &uris); err != nil {
			return nil, err
		}
		return uris, nil
	default:
		return nil, nil
	}
}

// syncRecordRelations is a derived projection, never a second record store.
// It runs inside the transaction that mutates the source.
func syncRecordRelations(ctx context.Context, tx *sql.Tx, owner, cid, rid string, fields []Field, record *Record) ([]protocol.ResourceRef, error) {
	if _, err := tx.ExecContext(ctx, "DELETE FROM data_relations WHERE owner=? AND collection_id=? AND record_id=?", owner, cid, rid); err != nil {
		return nil, err
	}
	if record == nil {
		return nil, nil
	}
	var internal []protocol.ResourceRef
	for _, field := range fields {
		uris, err := relationTargets(field, record.Values[field.ID])
		if err != nil {
			return nil, err
		}
		for pos, uri := range uris {
			ref, err := protocol.ParseResourceRef(uri)
			if err != nil {
				return nil, ErrRelation
			}
			if ref.Owner == RecordResourceOwner {
				if _, _, err := parseInternalRef(ref); err != nil {
					return nil, err
				}
				internal = append(internal, ref)
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO data_relations(owner,collection_id,record_id,field_id,position,target) VALUES(?,?,?,?,?,?)", owner, cid, rid, field.ID, pos, ref.URI()); err != nil {
				return nil, err
			}
		}
	}
	return internal, nil
}

// Validate against the final transaction state to support forward references
// and mutual references within a batch, and unlink+delete in either order.
func validateInternalTargets(ctx context.Context, tx *sql.Tx, owner string, refs []protocol.ResourceRef) error {
	seen := map[string]bool{}
	for _, ref := range refs {
		if seen[ref.URI()] {
			continue
		}
		seen[ref.URI()] = true
		cid, rid, err := parseInternalRef(ref)
		if err != nil {
			return err
		}
		if _, err := collectionInTx(ctx, tx, owner, cid); err != nil {
			if errors.Is(err, ErrNotFound) {
				return ErrRelation
			}
			return err
		}
		table, err := tableName(cid)
		if err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE __id=?)", rid).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrRelation
		}
	}
	return nil
}

func validateDeletedTargets(ctx context.Context, tx *sql.Tx, owner string, refs []protocol.ResourceRef) error {
	for _, ref := range refs {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_relations WHERE owner=? AND target=?)", owner, ref.URI()).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrRelation
		}
	}
	return nil
}

// backfillRelations projects historical references, including unresolved ones.
// It does not silently delete existing references. The marker is atomic.
func backfillRelations(ctx context.Context, db *sql.DB) error {
	return local.Transaction(ctx, db, func(tx *sql.Tx) error {
		var done bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_relation_state WHERE id=1)").Scan(&done); err != nil {
			return err
		}
		if done {
			return nil
		}
		rows, err := tx.QueryContext(ctx, "SELECT c.owner,c.id,f.id,f.kind FROM data_collections c JOIN data_fields f ON f.collection_id=c.id WHERE f.kind IN ('reference','file','multifile') ORDER BY c.id,f.position")
		if err != nil {
			return err
		}
		type entry struct{ owner, cid, fid, kind string }
		var entries []entry
		for rows.Next() {
			var e entry
			if err := rows.Scan(&e.owner, &e.cid, &e.fid, &e.kind); err != nil {
				rows.Close()
				return err
			}
			entries = append(entries, e)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for _, e := range entries {
			table, err := tableName(e.cid)
			if err != nil {
				return err
			}
			col, err := columnName(e.fid)
			if err != nil {
				return err
			}
			stmt := "INSERT INTO data_relations(owner,collection_id,record_id,field_id,position,target) SELECT ?,?,__id,?,0," + col + " FROM " + table + " WHERE " + col + " IS NOT NULL"
			if e.kind == "multifile" {
				stmt = "INSERT INTO data_relations(owner,collection_id,record_id,field_id,position,target) SELECT ?,?,r.__id,?,j.key,j.value FROM " + table + " r JOIN json_each(r." + col + ") j"
			}
			if _, err := tx.ExecContext(ctx, stmt, e.owner, e.cid, e.fid); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO data_relation_state(id) VALUES(1)")
		return err
	})
}

func readRelations(ctx context.Context, tx *sql.Tx, where string, args []any, offset, limit int) (RelationPage, error) {
	args = append(args, limit+1, offset)
	rows, err := tx.QueryContext(ctx, "SELECT collection_id,record_id,field_id,position,target FROM data_relations WHERE "+where+" ORDER BY collection_id,record_id,field_id,position LIMIT ? OFFSET ?", args...)
	if err != nil {
		return RelationPage{}, err
	}
	defer rows.Close()
	page := RelationPage{Items: make([]RecordRelation, 0, limit)}
	for rows.Next() {
		if len(page.Items) == limit {
			next := offset + limit
			page.NextOffset = &next
			break
		}
		var rel RecordRelation
		var uri string
		if err := rows.Scan(&rel.CollectionID, &rel.RecordID, &rel.FieldID, &rel.Position, &uri); err != nil {
			return RelationPage{}, err
		}
		rel.Target, err = protocol.ParseResourceRef(uri)
		if err != nil {
			return RelationPage{}, err
		}
		page.Items = append(page.Items, rel)
	}
	return page, rows.Err()
}

func validRelationPage(offset, limit int) bool {
	return offset >= 0 && offset <= 1000000 && limit > 0 && limit <= MaxPageSize
}

func (s *Service) ListRecordRelations(ctx context.Context, owner, cid, rid string, offset, limit int) (RelationPage, error) {
	if !local.ValidID(rid) || !validRelationPage(offset, limit) {
		return RelationPage{}, ErrInvalid
	}
	var out RelationPage
	err := s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, schema CollectionSchema, table string) error {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE __id=?)", rid).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		var err error
		out, err = readRelations(ctx, tx, "owner=? AND collection_id=? AND record_id=?", []any{owner, cid, rid}, offset, limit)
		return err
	})
	if err != nil {
		return RelationPage{}, err
	}
	return out, nil
}

// ListBacklinks lists references made by this owner only. External targets
// are not resolved or authorized here; the host must do that before exposing
// this API to plugins or the UI.
func (s *Service) ListBacklinks(ctx context.Context, owner string, target protocol.ResourceRef, offset, limit int) (RelationPage, error) {
	if !validOwner(owner) || !target.Valid() || !validRelationPage(offset, limit) {
		return RelationPage{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return RelationPage{}, ErrUnavailable
	}
	var out RelationPage
	err := local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		if target.Owner == RecordResourceOwner {
			if err := validateInternalTargets(ctx, tx, owner, []protocol.ResourceRef{target}); err != nil {
				return err
			}
		}
		var err error
		out, err = readRelations(ctx, tx, "owner=? AND target=?", []any{owner, target.URI()}, offset, limit)
		return err
	})
	if err != nil {
		return RelationPage{}, err
	}
	return out, nil
}
