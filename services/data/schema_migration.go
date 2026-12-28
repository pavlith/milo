package data

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

var errMigrationPreview = errors.New("rollback schema migration preview")

// convertFieldValue is deliberately narrow: conversions must be explicitly
// requested, are deterministic, and never evaluate expressions or SQL.
func convertFieldValue(raw json.RawMessage, target Field) (json.RawMessage, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return raw, nil
	}
	if _, err := EncodeValue(target, raw); err == nil {
		return raw, nil
	}
	var text string
	isText := json.Unmarshal(raw, &text) == nil
	switch target.Kind {
	case FieldText, FieldLongText:
		if !isText {
			text = string(raw)
		}
		return json.Marshal(text)
	case FieldNumber:
		if isText {
			n, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return nil, ErrValue
			}
			return json.Marshal(n)
		}
	case FieldCurrency, FieldInteger, FieldDuration:
		if isText {
			n, err := strconv.ParseInt(text, 10, 64)
			if err != nil {
				return nil, ErrValue
			}
			return json.Marshal(n)
		}
	case FieldCheckbox:
		if isText {
			if text == "true" {
				return json.RawMessage("true"), nil
			}
			if text == "false" {
				return json.RawMessage("false"), nil
			}
		}
	}
	return nil, ErrValue
}

// MigrateSchema streams a record at a time into a replacement STRICT table.
// Preview runs the same DDL, data validation and index rebuild, then rolls back.
// A changed revision invalidates a preview; every apply revalidates the data.
func (s *Service) MigrateSchema(ctx context.Context, owner string, req dataapi.SchemaMigrationRequest) (dataapi.SchemaMigrationResult, error) {
	out := dataapi.SchemaMigrationResult{Revision: req.Revision, Issues: make([]dataapi.MigrationIssue, 0)}
	if req.Revision < 1 || len(req.Backfill) > MaxFields || len(req.ConvertFields) > MaxFields || len(req.DropFields) > MaxFields || (req.GroupID != "" && !local.ValidID(req.GroupID)) {
		return out, ErrInvalid
	}
	fields, err := validatedFields(req.Fields)
	if err != nil {
		return out, err
	}
	err = s.recordTransaction(ctx, owner, req.CollectionID, func(tx *sql.Tx, previous CollectionSchema, table string) error {
		if err := s.editableSchema(ctx, tx, owner, req.CollectionID); err != nil {
			return err
		}
		if previous.Collection.Revision != req.Revision {
			return ErrRevision
		}
		if req.GroupID != "" {
			var exists bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_groups WHERE owner=? AND id=?)", owner, req.GroupID).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				return ErrNotFound
			}
		}
		converting, dropping := map[string]bool{}, map[string]bool{}
		for _, id := range req.ConvertFields {
			before, ok := fieldByID(previous.Fields, id)
			after, exists := fieldByID(fields, id)
			if !ok || !exists || converting[id] || before.Kind == after.Kind {
				return ErrInvalid
			}
			converting[id] = true
		}
		for _, id := range req.DropFields {
			_, ok := fieldByID(previous.Fields, id)
			_, exists := fieldByID(fields, id)
			if !ok || exists || dropping[id] {
				return ErrInvalid
			}
			dropping[id] = true
		}
		for id, raw := range req.Backfill {
			f, ok := fieldByID(fields, id)
			if !ok {
				return ErrInvalid
			}
			if _, err := EncodeValue(f, raw); err != nil {
				return err
			}
		}
		for _, before := range previous.Fields {
			after, exists := fieldByID(fields, before.ID)
			if exists && before.Kind == FieldCurrency && (before.Config.Currency != after.Config.Currency || before.Config.Precision != after.Config.Precision) {
				return ErrUnsafeSchema
			}
		}
		out.Dependencies, err = dependenciesInTx(ctx, tx, owner, req.CollectionID)
		if err != nil {
			return err
		}
		indexes, err := indexesInTx(ctx, tx, req.CollectionID)
		if err != nil {
			return err
		}
		if err := validateIndexes(fields, indexes); err != nil {
			return ErrUnsafeSchema
		}
		temp := "rebuild_" + table
		if err := createRecordTable(ctx, tx, temp, fields); err != nil {
			return err
		}
		selectCols, err := recordSelect(previous.Fields)
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, "SELECT "+selectCols+" FROM "+table+" ORDER BY __id")
		if err != nil {
			return err
		}
		defer rows.Close()
		report := func(rid, fid, reason string) {
			out.Incompatible++
			if len(out.Issues) < 20 {
				out.Issues = append(out.Issues, dataapi.MigrationIssue{RecordID: rid, FieldID: fid, Reason: reason})
			}
		}
		for rows.Next() {
			if err := ctx.Err(); err != nil {
				return err
			}
			record, err := scanRecord(rows, previous.Fields)
			if err != nil {
				return err
			}
			out.Records++
			values := make(RecordValues, len(fields))
			bad := false
			changed := false
			for _, old := range previous.Fields {
				if _, exists := fieldByID(fields, old.ID); !exists && string(record.Values[old.ID]) != "null" {
					if !dropping[old.ID] {
						report(record.ID, old.ID, "drop_confirmation_required")
						bad = true
					}
					changed = true
				}
			}
			for _, f := range fields {
				raw, exists := record.Values[f.ID]
				old, was := fieldByID(previous.Fields, f.ID)
				if !exists || string(raw) == "null" {
					if fill, ok := req.Backfill[f.ID]; ok {
						raw = fill
					} else if !exists && len(f.Config.Default) > 0 {
						raw = f.Config.Default
					} else {
						raw = json.RawMessage("null")
					}
				}
				if was && old.Kind != f.Kind && string(raw) != "null" {
					if !converting[f.ID] {
						report(record.ID, f.ID, "conversion_required")
						bad = true
						continue
					}
					raw, err = convertFieldValue(raw, f)
					if err != nil {
						report(record.ID, f.ID, "conversion_failed")
						bad = true
						continue
					}
				}
				if _, err := EncodeValue(f, raw); err != nil {
					report(record.ID, f.ID, "invalid_value")
					bad = true
					continue
				}
				values[f.ID] = raw
				if !exists || !bytes.Equal(raw, record.Values[f.ID]) {
					changed = true
				}
			}
			if bad {
				continue
			}
			cols, args, err := encodeRecordValues(fields, values, true)
			if err != nil {
				return err
			}
			if changed {
				record.Revision++
				record.Updated = max(record.Updated, time.Now().UnixMilli())
			}
			cols = append([]string{"__id", "__revision", "__created", "__updated"}, cols...)
			args = append([]any{record.ID, record.Revision, record.Created, record.Updated}, args...)
			if _, err := tx.ExecContext(ctx, "INSERT INTO "+temp+"("+strings.Join(cols, ",")+") VALUES("+strings.TrimSuffix(strings.Repeat("?,", len(args)), ",")+")", args...); err != nil {
				return err
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if out.Incompatible > 0 {
			if req.Preview {
				return errMigrationPreview
			}
			return ErrUnsafeSchema
		}
		if err := dropFullText(ctx, tx, req.CollectionID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DROP TABLE "+table); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "ALTER TABLE "+temp+" RENAME TO "+table); err != nil {
			return err
		}
		if err := ensureIndexes(ctx, tx, req.CollectionID, indexes); err != nil {
			return err
		}
		if err := persistSchemaFields(ctx, tx, owner, req.CollectionID, req.GroupID, fields); err != nil {
			return err
		}
		// Rebuild only this collection's derived reference projection, inside the DDL transaction.
		if _, err := tx.ExecContext(ctx, "DELETE FROM data_relations WHERE owner=? AND collection_id=?", owner, req.CollectionID); err != nil {
			return err
		}
		for _, f := range fields {
			if f.Kind != FieldReference && f.Kind != FieldFile && f.Kind != FieldMultiFile && f.Kind != FieldMultiReference {
				continue
			}
			col, err := columnName(f.ID)
			if err != nil {
				return err
			}
			stmt := "INSERT INTO data_relations(owner,collection_id,record_id,field_id,position,target) SELECT ?,?,__id,?,0," + col + " FROM " + table + " WHERE " + col + " IS NOT NULL"
			if f.Kind == FieldMultiFile || f.Kind == FieldMultiReference {
				stmt = "INSERT INTO data_relations(owner,collection_id,record_id,field_id,position,target) SELECT ?,?,r.__id,?,j.key,j.value FROM " + table + " r JOIN json_each(r." + col + ") j"
			}
			if _, err := tx.ExecContext(ctx, stmt, owner, req.CollectionID, f.ID); err != nil {
				return err
			}
		}
		// Migrated references can only retain existing targets or be explicitly validated.
		rels, err := tx.QueryContext(ctx, "SELECT DISTINCT target FROM data_relations WHERE owner=? AND collection_id=? AND substr(target,1,17)='milo://milo.data/'", owner, req.CollectionID)
		if err != nil {
			return err
		}
		for rels.Next() {
			var uri string
			if err := rels.Scan(&uri); err != nil {
				rels.Close()
				return err
			}
			if err := validateInternalURI(ctx, tx, owner, uri); err != nil {
				rels.Close()
				return err
			}
		}
		err = rels.Err()
		rels.Close()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE data_collections SET revision=revision+1,updated=max(updated,?) WHERE id=? AND owner=?", time.Now().UnixMilli(), req.CollectionID, owner); err != nil {
			return err
		}
		if err := catalogChange(ctx, tx, owner, req.CollectionID, "collection.schema", req.Revision+1); err != nil {
			return err
		}
		if req.Preview {
			return errMigrationPreview
		}
		out.Revision++
		out.Applied = true
		return nil
	})
	if errors.Is(err, errMigrationPreview) {
		return out, nil
	}
	if err != nil {
		return dataapi.SchemaMigrationResult{}, err
	}
	return out, nil
}

func validateInternalURI(ctx context.Context, tx *sql.Tx, owner, uri string) error {
	ref, err := protocol.ParseResourceRef(uri)
	if err != nil {
		return ErrRelation
	}
	return validateInternalTargets(ctx, tx, owner, []protocol.ResourceRef{ref})
}
