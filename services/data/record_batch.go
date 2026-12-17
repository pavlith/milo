package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

const (
	MaxBatchSize  = 100
	MaxBatchBytes = 4 << 20
)

type MutationKind string

const (
	InsertRecord MutationKind = "create"
	PatchRecord  MutationKind = "update"
	RemoveRecord MutationKind = "delete"
)

type RecordMutation struct {
	Kind     MutationKind `json:"kind"`
	ID       string       `json:"id"`
	Revision int64        `json:"revision,omitempty"`
	Values   RecordValues `json:"values,omitempty"`
}

type RecordMutationResult struct {
	ID     string `json:"id"`
	Record *Record `json:"record,omitempty"`
}

func validateBatch(ops []RecordMutation) error {
	if len(ops) == 0 || len(ops) > MaxBatchSize {
		return ErrInvalid
	}
	seen := make(map[string]bool, len(ops))
	total := 0
	for _, op := range ops {
		if !local.ValidID(op.ID) || seen[op.ID] || len(op.Values) > MaxFields {
			return ErrInvalid
		}
		seen[op.ID] = true
		switch op.Kind {
		case InsertRecord:
			if op.Revision != 0 { return ErrInvalid }
		case PatchRecord:
			if op.Revision < 1 || len(op.Values) == 0 { return ErrInvalid }
		case RemoveRecord:
			if op.Revision < 1 || len(op.Values) != 0 { return ErrInvalid }
		default:
			return ErrInvalid
		}
		size := 0
		for id, raw := range op.Values {
			if !local.ValidID(id) || len(raw) > MaxValueBytes {
				return ErrValue
			}
			size += len(id) + len(raw)
		}
		total += size
		if size > MaxRecordBytes || total > MaxBatchBytes {
			return ErrRecordSize
		}
	}
	return nil
}

// encodeRecordValues derives SQL columns only from the authorized schema.
// Missing fields on insert are null (unless required); on update they are
// untouched. Explicit JSON null clears an optional field.
func encodeRecordValues(fields []Field, values RecordValues, create bool) ([]string, []any, error) {
	cols := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields))
	matched := 0
	for _, field := range fields {
		raw, exists := values[field.ID]
		if exists {
			matched++
		} else if !create {
			continue
		} else {
			raw = json.RawMessage("null")
		}
		col, err := columnName(field.ID)
		if err != nil {
			return nil, nil, err
		}
		value, err := EncodeValue(field, raw)
		if err != nil {
			return nil, nil, err
		}
		cols = append(cols, col)
		args = append(args, value)
	}
	if matched != len(values) {
		return nil, nil, ErrInvalid
	}
	return cols, args, nil
}

func applyRecordMutation(ctx context.Context, tx *sql.Tx, table string, fields []Field, op RecordMutation) (RecordMutationResult, error) {
	result := RecordMutationResult{ID: op.ID}
	now := time.Now().UnixMilli()
	if op.Kind == InsertRecord {
		cols, args, err := encodeRecordValues(fields, op.Values, true)
		if err != nil { return result, err }
		cols = append([]string{"__id", "__revision", "__created", "__updated"}, cols...)
		args = append([]any{op.ID, int64(1), now, now}, args...)
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(args)), ",")
		res, err := tx.ExecContext(ctx, "INSERT INTO "+table+" ("+strings.Join(cols,",")+") VALUES ("+placeholders+") ON CONFLICT(__id) DO NOTHING", args...)
		if err != nil { return result, err }
		n, err := res.RowsAffected()
		if err != nil { return result, err }
		if n != 1 { return result, ErrConflict }
	} else {
		var revision int64
		err := tx.QueryRowContext(ctx, "SELECT __revision FROM "+table+" WHERE __id=?", op.ID).Scan(&revision)
		if errors.Is(err, sql.ErrNoRows) { return result, ErrNotFound }
		if err != nil { return result, err }
		if revision != op.Revision { return result, ErrRecordRevision }
		var res sql.Result
		if op.Kind == RemoveRecord {
			res, err = tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE __id=? AND __revision=?", op.ID, op.Revision)
		} else {
			cols, args, encodeErr := encodeRecordValues(fields, op.Values, false)
			if encodeErr != nil { return result, encodeErr }
			sets := []string{"__revision=__revision+1", "__updated=max(__updated,?)"}
			for _, col := range cols { sets = append(sets, col+"=?") }
			args = append([]any{now}, args...)
			args = append(args, op.ID, op.Revision)
			res, err = tx.ExecContext(ctx, "UPDATE "+table+" SET "+strings.Join(sets,",")+" WHERE __id=? AND __revision=?", args...)
		}
		if err != nil { return result, err }
		n, err := res.RowsAffected()
		if err != nil { return result, err }
		if n != 1 { return result, ErrRecordRevision }
		if op.Kind == RemoveRecord { return result, nil }
	}
	r, err := getRecordInTx(ctx, tx, table, fields, op.ID)
	if err != nil { return result, err }
	result.Record = &r
	return result, nil
}

// MutateRecords performs a mixed, single-collection batch atomically. Every
// mutation must target a distinct record. Both schema and record revisions
// are checked; a failed operation returns no committed results.
func (s *Service) MutateRecords(ctx context.Context, owner, collectionID string, schemaRevision int64, ops []RecordMutation) ([]RecordMutationResult, error) {
	if schemaRevision < 1 { return nil, ErrInvalid }
	if err := validateBatch(ops); err != nil { return nil, err }
	out := make([]RecordMutationResult, 0, len(ops))
	err := s.recordTransaction(ctx, owner, collectionID, func(tx *sql.Tx, schema CollectionSchema, table string) error {
		if schema.Collection.Revision != schemaRevision { return ErrRevision }
		size := 0
		for i, op := range ops {
			result, err := applyRecordMutation(ctx, tx, table, schema.Fields, op)
			if err != nil { return fmt.Errorf("mutation %d: %w", i, err) }
			if result.Record != nil {
				for id, value := range result.Record.Values { size += len(id) + len(value) }
				if size > MaxBatchBytes { return ErrRecordSize }
			}
			out = append(out, result)
		}
		return nil
	})
	if err != nil { return nil, err }
	return out, nil
}

func (s *Service) CreateRecord(ctx context.Context, owner, collectionID string, schemaRevision int64, id string, values RecordValues) (Record, error) {
	out, err := s.MutateRecords(ctx, owner, collectionID, schemaRevision, []RecordMutation{{Kind: InsertRecord, ID: id, Values: values}})
	if err != nil { return Record{}, err }
	return *out[0].Record, nil
}

func (s *Service) UpdateRecord(ctx context.Context, owner, collectionID string, schemaRevision int64, id string, revision int64, patch RecordValues) (Record, error) {
	out, err := s.MutateRecords(ctx, owner, collectionID, schemaRevision, []RecordMutation{{Kind: PatchRecord, ID: id, Revision: revision, Values: patch}})
	if err != nil { return Record{}, err }
	return *out[0].Record, nil
}

func (s *Service) DeleteRecord(ctx context.Context, owner, collectionID string, schemaRevision int64, id string, revision int64) error {
	_, err := s.MutateRecords(ctx, owner, collectionID, schemaRevision, []RecordMutation{{Kind: RemoveRecord, ID: id, Revision: revision}})
	return err
}
