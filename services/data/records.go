package data

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

const MaxRecordBytes = 1 << 20

type RecordValues = dataapi.RecordValues

type Record = dataapi.Record

type RecordPage = dataapi.RecordPage

// recordTransaction loads the owner-authorized schema inside the same
// transaction used to access physical records. Only trusted host callers
// may supply owner; no plugin RPC is exposed by this package.
func (s *Service) recordTransaction(ctx context.Context, owner, collectionID string, run func(*sql.Tx, CollectionSchema, string) error) error {
	if !validOwner(owner) || !local.ValidID(collectionID) {
		return ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return ErrUnavailable
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		schema, err := schemaInTx(ctx, tx, owner, collectionID)
		if err != nil {
			return err
		}
		table, err := tableName(collectionID)
		if err != nil {
			return err
		}
		return run(tx, schema, table)
	})
}

func recordSelect(fields []Field) (string, error) {
	cols := []string{recordColumns}
	for _, f := range fields {
		col, err := columnName(f.ID)
		if err != nil {
			return "", err
		}
		cols = append(cols, col)
	}
	return strings.Join(cols, ","), nil
}

func scanRecord(row scanner, fields []Field) (Record, error) {
	var r Record
	stored := make([]any, len(fields))
	dest := []any{&r.ID, &r.Revision, &r.Created, &r.Updated}
	for i := range stored {
		dest = append(dest, &stored[i])
	}
	if err := row.Scan(dest...); err != nil {
		return Record{}, err
	}
	r.Values = make(RecordValues, len(fields))
	size := 0
	for i, field := range fields {
		raw, err := DecodeValue(field, stored[i])
		if err != nil {
			return Record{}, err
		}
		size += len(field.ID) + len(raw)
		if size > MaxRecordBytes {
			return Record{}, ErrRecordSize
		}
		r.Values[field.ID] = raw
	}
	return r, nil
}

func getRecordInTx(ctx context.Context, tx *sql.Tx, table string, fields []Field, id string) (Record, error) {
	cols, err := recordSelect(fields)
	if err != nil {
		return Record{}, err
	}
	r, err := scanRecord(tx.QueryRowContext(ctx, "SELECT "+cols+" FROM "+table+" WHERE __id=?", id), fields)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNotFound
	}
	return r, err
}

func (s *Service) GetRecord(ctx context.Context, owner, collectionID, id string) (Record, error) {
	if !local.ValidID(id) {
		return Record{}, ErrInvalid
	}
	var out Record
	err := s.recordTransaction(ctx, owner, collectionID, func(tx *sql.Tx, schema CollectionSchema, table string) error {
		var err error
		out, err = getRecordInTx(ctx, tx, table, schema.Fields, id)
		return err
	})
	if err != nil {
		return Record{}, err
	}
	return out, nil
}

// ListRecords returns a stable ID-ordered keyset page. A response is bounded
// by both row count and decoded value bytes; callers resume with Next.
func (s *Service) ListRecords(ctx context.Context, owner, collectionID, after string, limit int) (RecordPage, error) {
	if (after != "" && !local.ValidID(after)) || limit < 1 || limit > MaxPageSize {
		return RecordPage{}, ErrInvalid
	}
	var page RecordPage
	err := s.recordTransaction(ctx, owner, collectionID, func(tx *sql.Tx, schema CollectionSchema, table string) error {
		cols, err := recordSelect(schema.Fields)
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, "SELECT "+cols+" FROM "+table+" WHERE __id>? ORDER BY __id LIMIT ?", after, limit+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		page = RecordPage{SchemaRevision: schema.Collection.Revision, Items: make([]Record, 0, limit)}
		size := 0
		for rows.Next() {
			if len(page.Items) == limit {
				page.Next = page.Items[len(page.Items)-1].ID
				break
			}
			r, err := scanRecord(rows, schema.Fields)
			if err != nil {
				return err
			}
			for id, value := range r.Values {
				size += len(id) + len(value)
			}
			if len(page.Items) > 0 && size > MaxBatchBytes {
				page.Next = page.Items[len(page.Items)-1].ID
				break
			}
			page.Items = append(page.Items, r)
		}
		return rows.Err()
	})
	if err != nil {
		return RecordPage{}, err
	}
	return page, nil
}

// FindRecord never returns a row before validating collection ownership.
// Callers can request a subset small enough for a bounded plugin response.
func (s *Service) FindRecord(ctx context.Context, owner, cid, rid string, ids []string) (*Record, error) {
	if !local.ValidID(rid) || ids == nil || len(ids) > MaxFields {
		return nil, ErrInvalid
	}
	var out *Record
	err := s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, schema CollectionSchema, table string) error {
		fields, _, _, err := compileQueryFields(schema, RecordQuery{Fields: ids})
		if err != nil {
			return err
		}
		record, err := getRecordInTx(ctx, tx, table, fields, rid)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err == nil {
			out = &record
		}
		return err
	})
	return out, err
}
