package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

const (
	MaxBatchSize  = 100
	MaxBatchBytes = 4 << 20
)

type MutationKind = dataapi.MutationKind

const (
	InsertRecord = dataapi.InsertRecord
	PatchRecord  = dataapi.PatchRecord
	RemoveRecord = dataapi.RemoveRecord
)

type RecordMutation = dataapi.RecordMutation

type RecordMutationResult = dataapi.RecordMutationResult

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
			if op.Revision != 0 {
				return ErrInvalid
			}
		case PatchRecord:
			if op.Revision < 1 || len(op.Values) == 0 {
				return ErrInvalid
			}
		case RemoveRecord:
			if op.Revision < 1 || len(op.Values) != 0 {
				return ErrInvalid
			}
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
			raw = field.Config.Default
			if len(raw) == 0 {
				raw = json.RawMessage("null")
			}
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
		var deleted bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_record_tombstones WHERE collection_id=? AND record_id=?)", strings.TrimPrefix(table, "records_"), op.ID).Scan(&deleted); err != nil {
			return result, err
		}
		if deleted {
			return result, ErrConflict
		}
		cols, args, err := encodeRecordValues(fields, op.Values, true)
		if err != nil {
			return result, err
		}
		cols = append([]string{"__id", "__revision", "__created", "__updated"}, cols...)
		args = append([]any{op.ID, int64(1), now, now}, args...)
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(args)), ",")
		res, err := tx.ExecContext(ctx, "INSERT INTO "+table+" ("+strings.Join(cols, ",")+") VALUES ("+placeholders+") ON CONFLICT(__id) DO NOTHING", args...)
		if err != nil {
			return result, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return result, err
		}
		if n != 1 {
			return result, ErrConflict
		}
	} else {
		var revision int64
		err := tx.QueryRowContext(ctx, "SELECT __revision FROM "+table+" WHERE __id=?", op.ID).Scan(&revision)
		if errors.Is(err, sql.ErrNoRows) {
			return result, ErrNotFound
		}
		if err != nil {
			return result, err
		}
		if revision != op.Revision {
			return result, ErrRecordRevision
		}
		var res sql.Result
		if op.Kind == RemoveRecord {
			res, err = tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE __id=? AND __revision=?", op.ID, op.Revision)
		} else {
			cols, args, encodeErr := encodeRecordValues(fields, op.Values, false)
			if encodeErr != nil {
				return result, encodeErr
			}
			sets := []string{"__revision=__revision+1", "__updated=max(__updated,?)"}
			for _, col := range cols {
				sets = append(sets, col+"=?")
			}
			args = append([]any{now}, args...)
			args = append(args, op.ID, op.Revision)
			res, err = tx.ExecContext(ctx, "UPDATE "+table+" SET "+strings.Join(sets, ",")+" WHERE __id=? AND __revision=?", args...)
		}
		if err != nil {
			return result, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return result, err
		}
		if n != 1 {
			return result, ErrRecordRevision
		}
		if op.Kind == RemoveRecord {
			_, err := tx.ExecContext(ctx, "INSERT INTO data_record_tombstones(collection_id,record_id,revision,deleted) VALUES(?,?,?,?)", strings.TrimPrefix(table, "records_"), op.ID, op.Revision, now)
			return result, err
		}
	}
	r, err := getRecordInTx(ctx, tx, table, fields, op.ID)
	if err != nil {
		return result, err
	}
	result.Record = &r
	return result, nil
}

// MutateRecords performs a mixed, single-collection batch atomically. Every
// mutation must target a distinct record. Both schema and record revisions
// are checked; a failed operation returns no committed results.
func (s *Service) MutateRecords(ctx context.Context, owner, collectionID string, schemaRevision int64, ops []RecordMutation) ([]RecordMutationResult, error) {
	out, err := s.MutateCollections(ctx, owner, []CollectionMutation{{CollectionID: collectionID, SchemaRevision: schemaRevision, Operations: ops}})
	if err != nil {
		return nil, err
	}
	return out[0].Results, nil
}

func (s *Service) CreateRecord(ctx context.Context, owner, collectionID string, schemaRevision int64, id string, values RecordValues) (Record, error) {
	out, err := s.MutateRecords(ctx, owner, collectionID, schemaRevision, []RecordMutation{{Kind: InsertRecord, ID: id, Values: values}})
	if err != nil {
		return Record{}, err
	}
	return *out[0].Record, nil
}

func (s *Service) UpdateRecord(ctx context.Context, owner, collectionID string, schemaRevision int64, id string, revision int64, patch RecordValues) (Record, error) {
	out, err := s.MutateRecords(ctx, owner, collectionID, schemaRevision, []RecordMutation{{Kind: PatchRecord, ID: id, Revision: revision, Values: patch}})
	if err != nil {
		return Record{}, err
	}
	return *out[0].Record, nil
}

func (s *Service) DeleteRecord(ctx context.Context, owner, collectionID string, schemaRevision int64, id string, revision int64) error {
	_, err := s.MutateRecords(ctx, owner, collectionID, schemaRevision, []RecordMutation{{Kind: RemoveRecord, ID: id, Revision: revision}})
	return err
}
