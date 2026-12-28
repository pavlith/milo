package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

const MaxFields = 128

type FieldKind = dataapi.FieldKind

const (
	FieldInteger        = dataapi.FieldInteger
	FieldURL            = dataapi.FieldURL
	FieldDuration       = dataapi.FieldDuration
	FieldMultiReference = dataapi.FieldMultiReference
	FieldText           = dataapi.FieldText
	FieldNumber         = dataapi.FieldNumber
	FieldCheckbox       = dataapi.FieldCheckbox
	FieldDate           = dataapi.FieldDate
	FieldReference      = dataapi.FieldReference
	FieldLongText       = dataapi.FieldLongText
	FieldDateTime       = dataapi.FieldDateTime
	FieldEmail          = dataapi.FieldEmail
	FieldPhone          = dataapi.FieldPhone
	FieldSelect         = dataapi.FieldSelect
	FieldMultiSelect    = dataapi.FieldMultiSelect
	FieldCurrency       = dataapi.FieldCurrency
	FieldJSON           = dataapi.FieldJSON
	FieldColor          = dataapi.FieldColor
	FieldLocation       = dataapi.FieldLocation
	FieldFile           = dataapi.FieldFile
	FieldMultiFile      = dataapi.FieldMultiFile
)

type Field = dataapi.Field

type CollectionSchema = dataapi.CollectionSchema

func normalizedName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	return name, name != "" && local.TextOK(name, 240) && !strings.ContainsFunc(name, unicode.IsControl)
}

func validKind(kind FieldKind) bool {
	_, ok := fieldType(kind)
	return ok
}

// validatedFields returns a normalized copy; the caller's slice is unchanged.
func validatedFields(fields []Field) ([]Field, error) {
	if len(fields) > MaxFields {
		return nil, ErrInvalid
	}
	result := make([]Field, len(fields))
	ids, names := make(map[string]bool), make(map[string]bool)
	for i, field := range fields {
		name, ok := normalizedName(field.Name)
		key := strings.ToLower(name)
		if !ok || !local.ValidID(field.ID) || !validKind(field.Kind) || ids[field.ID] || names[key] {
			return nil, ErrInvalid
		}
		ids[field.ID], names[key] = true, true
		field.Name = name
		options, err := normalizeOptions(field)
		if err != nil {
			return nil, err
		}
		field.Options = options
		if err := validateFieldConfig(field); err != nil {
			return nil, err
		}
		result[i] = field
	}
	return result, nil
}

func collectionInTx(ctx context.Context, tx *sql.Tx, owner, id string) (Collection, error) {
	c, err := readCollection(tx.QueryRowContext(ctx, "SELECT "+collectionColumns+" FROM data_collections WHERE owner=? AND id=?", owner, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Collection{}, ErrNotFound
	}
	return c, err
}

func schemaInTx(ctx context.Context, tx *sql.Tx, owner, id string) (CollectionSchema, error) {
	c, err := collectionInTx(ctx, tx, owner, id)
	if err != nil {
		return CollectionSchema{}, err
	}
	out := CollectionSchema{Collection: c, Fields: make([]Field, 0)}
	out.GroupID = c.GroupID
	rows, err := tx.QueryContext(ctx, "SELECT id,name,kind,required,options,configuration FROM data_fields WHERE collection_id=? ORDER BY position", id)
	if err != nil {
		return CollectionSchema{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var field Field
		var options, configuration string
		if err := rows.Scan(&field.ID, &field.Name, &field.Kind, &field.Required, &options, &configuration); err != nil {
			return CollectionSchema{}, err
		}
		if err := json.Unmarshal([]byte(options), &field.Options); err != nil {
			return CollectionSchema{}, err
		}
		if err := json.Unmarshal([]byte(configuration), &field.Config); err != nil {
			return CollectionSchema{}, err
		}
		out.Fields = append(out.Fields, field)
	}
	return out, rows.Err()
}

// GetSchema returns metadata and fields from one consistent transaction.
func (s *Service) GetSchema(ctx context.Context, owner, id string) (CollectionSchema, error) {
	if !validOwner(owner) || !local.ValidID(id) {
		return CollectionSchema{}, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return CollectionSchema{}, ErrUnavailable
	}
	var out CollectionSchema
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var err error
		out, err = schemaInTx(ctx, tx, owner, id)
		return err
	})
	if err != nil {
		return CollectionSchema{}, err
	}
	return out, nil
}

// ReplaceSchema changes metadata and physical storage in one transaction
// using the expected revision. Destructive implicit conversions are rejected.
func (s *Service) ReplaceSchema(ctx context.Context, owner, id string, revision int64, groupID string, fields []Field) (CollectionSchema, error) {
	if !validOwner(owner) || !local.ValidID(id) || revision < 1 || (groupID != "" && !local.ValidID(groupID)) {
		return CollectionSchema{}, ErrInvalid
	}
	normalized, err := validatedFields(fields)
	if err != nil {
		return CollectionSchema{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return CollectionSchema{}, ErrUnavailable
	}
	var out CollectionSchema
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		if err := s.editableSchema(ctx, tx, owner, id); err != nil {
			return err
		}
		previous, err := schemaInTx(ctx, tx, owner, id)
		if err != nil {
			return err
		}
		if previous.Collection.Revision != revision {
			return ErrRevision
		}
		if groupID != "" {
			var exists bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_groups WHERE owner=? AND id=?)", owner, groupID).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				return ErrNotFound
			}
		}
		indexes, err := indexesInTx(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := validateIndexes(normalized, indexes); err != nil {
			return ErrUnsafeSchema
		}
		if err := reconcileTable(ctx, tx, id, previous.Fields, normalized); err != nil {
			return err
		}
		if err := ensureIndexes(ctx, tx, id, indexes); err != nil {
			return err
		}
		if err := persistSchemaFields(ctx, tx, owner, id, groupID, normalized); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, "UPDATE data_collections SET revision=revision+1,updated=? WHERE owner=? AND id=? AND revision=?", time.Now().UnixMilli(), owner, id, revision)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrRevision
		}
		if err := catalogChange(ctx, tx, owner, id, "collection.schema", revision+1); err != nil {
			return err
		}
		out, err = schemaInTx(ctx, tx, owner, id)
		return err
	})
	if err != nil {
		return CollectionSchema{}, err
	}
	return out, nil
}

func persistSchemaFields(ctx context.Context, tx *sql.Tx, owner, id, groupID string, normalized []Field) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM data_fields WHERE collection_id=?", id); err != nil {
		return err
	}
	for position, field := range normalized {
		options, err := json.Marshal(field.Options)
		if err != nil {
			return err
		}
		configuration, err := json.Marshal(field.Config)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO data_fields(collection_id,id,name,name_key,kind,required,position,options,configuration)
 VALUES(?,?,?,?,?,?,?,?,?)`, id, field.ID, field.Name, strings.ToLower(field.Name), field.Kind, field.Required, position, string(options), string(configuration)); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM data_collection_groups WHERE owner=? AND collection_id=?", owner, id); err != nil {
		return err
	}
	if groupID != "" {
		if _, err := tx.ExecContext(ctx, "INSERT INTO data_collection_groups(owner,collection_id,group_id) VALUES(?,?,?)", owner, id, groupID); err != nil {
			return err
		}
	}
	return nil
}
