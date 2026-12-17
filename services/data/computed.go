package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

const MaxComputed = 16

// ComputedSpec describes a nonrecursive numeric formula or an incoming
// relation aggregate. Computed IDs are separate from physical field IDs.
type ComputedSpec = dataapi.ComputedSpec

type ComputedValue = dataapi.ComputedValue

func computedSpecs(ctx context.Context, tx *sql.Tx, id string) ([]ComputedSpec, error) {
	rows, err := tx.QueryContext(ctx, "SELECT definition FROM data_computed WHERE collection_id=? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ComputedSpec, 0)
	for rows.Next() {
		var raw string
		var spec ComputedSpec
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &spec); err != nil {
			return nil, err
		}
		out = append(out, spec)
	}
	return out, rows.Err()
}

func fieldByID(fields []Field, id string) (Field, bool) {
	for _, f := range fields {
		if f.ID == id {
			return f, true
		}
	}
	return Field{}, false
}

// Missing dependencies remain visible as invalid definitions, like Pages.
// No computed-to-computed dependencies or arbitrary expressions are accepted.
func computedValid(ctx context.Context, tx *sql.Tx, owner string, schema CollectionSchema, spec ComputedSpec) (bool, error) {
	if !local.ValidID(spec.ID) {
		return false, nil
	}
	if _, ok := normalizedName(spec.Name); !ok {
		return false, nil
	}
	for _, f := range schema.Fields {
		if f.ID == spec.ID || strings.EqualFold(f.Name, spec.Name) {
			return false, nil
		}
	}
	switch spec.Kind {
	case "formula":
		if len(spec.Fields) != 2 || spec.SourceCollection != "" || spec.RelationField != "" || spec.ValueField != "" {
			return false, nil
		}
		switch spec.Operation {
		case "add", "subtract", "multiply", "divide":
		default:
			return false, nil
		}
		for _, id := range spec.Fields {
			f, ok := fieldByID(schema.Fields, id)
			if !ok || f.Kind != FieldNumber {
				return false, nil
			}
		}
		return true, nil
	case "rollup":
		if len(spec.Fields) != 0 || !local.ValidID(spec.SourceCollection) || !local.ValidID(spec.RelationField) {
			return false, nil
		}
		source, err := schemaInTx(ctx, tx, owner, spec.SourceCollection)
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		f, ok := fieldByID(source.Fields, spec.RelationField)
		if !ok || f.Kind != FieldReference {
			return false, nil
		}
		if spec.Operation == "count" {
			return spec.ValueField == "", nil
		}
		v, ok := fieldByID(source.Fields, spec.ValueField)
		if !ok {
			return false, nil
		}
		switch spec.Operation {
		case "sum", "avg", "min", "max":
			return v.Kind == FieldNumber, nil
		case "count_true", "percent_true":
			return v.Kind == FieldCheckbox, nil
		case "count_unique":
			return scalarFilter(v.Kind), nil
		}
	}
	return false, nil
}

func (s *Service) ReplaceComputed(ctx context.Context, owner, cid string, revision int64, specs []ComputedSpec) (int64, error) {
	if revision < 1 || len(specs) > MaxComputed {
		return 0, ErrInvalid
	}
	err := s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, schema CollectionSchema, _ string) error {
		if schema.Collection.Revision != revision {
			return ErrRevision
		}
		ids, names := map[string]bool{}, map[string]bool{}
		for _, spec := range specs {
			name, ok := normalizedName(spec.Name)
			if !ok || ids[spec.ID] || names[strings.ToLower(name)] {
				return ErrInvalid
			}
			spec.Name = name
			ids[spec.ID], names[strings.ToLower(name)] = true, true
			valid, err := computedValid(ctx, tx, owner, schema, spec)
			if err != nil {
				return err
			}
			if !valid {
				return ErrInvalid
			}
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM data_computed WHERE collection_id=?", cid); err != nil {
			return err
		}
		for _, spec := range specs {
			spec.Name = strings.TrimSpace(spec.Name)
			raw, err := json.Marshal(spec)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO data_computed(collection_id,id,definition) VALUES(?,?,?)", cid, spec.ID, string(raw)); err != nil {
				return err
			}
		}
		res, err := tx.ExecContext(ctx, "UPDATE data_collections SET revision=revision+1,updated=max(updated,?) WHERE owner=? AND id=? AND revision=?", time.Now().UnixMilli(), owner, cid, revision)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrRevision
		}
		return catalogChange(ctx, tx, owner, cid, "collection.computed", revision+1)
	})
	if err != nil {
		return 0, err
	}
	return revision + 1, nil
}

func (s *Service) ListComputed(ctx context.Context, owner, cid string) ([]ComputedSpec, error) {
	var out []ComputedSpec
	err := s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, _ CollectionSchema, _ string) error {
		var err error
		out, err = computedSpecs(ctx, tx, cid)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func finiteComputed(n float64) *float64 {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return nil
	}
	return &n
}

func formulaValue(spec ComputedSpec, r Record) (*float64, error) {
	var values [2]*float64
	for i, id := range spec.Fields {
		if err := json.Unmarshal(r.Values[id], &values[i]); err != nil {
			return nil, err
		}
		if values[i] == nil {
			return nil, nil
		}
	}
	a, b := *values[0], *values[1]
	switch spec.Operation {
	case "add":
		return finiteComputed(a + b), nil
	case "subtract":
		return finiteComputed(a - b), nil
	case "multiply":
		return finiteComputed(a * b), nil
	case "divide":
		if b == 0 {
			return nil, nil
		}
		return finiteComputed(a / b), nil
	}
	return nil, ErrInvalid
}

func rollupValue(ctx context.Context, tx *sql.Tx, owner, cid, rid string, spec ComputedSpec) (*float64, error) {
	ref, err := RecordReference(cid, rid)
	if err != nil {
		return nil, err
	}
	table, err := tableName(spec.SourceCollection)
	if err != nil {
		return nil, err
	}
	expr := "count(*)"
	if spec.Operation != "count" {
		col, err := columnName(spec.ValueField)
		if err != nil {
			return nil, err
		}
		col = "r." + col
		switch spec.Operation {
		case "sum":
			expr = "total(" + col + ")"
		case "avg", "min", "max":
			expr = spec.Operation + "(" + col + ")"
		case "count_true":
			expr = "count(CASE WHEN " + col + "=1 THEN 1 END)"
		case "percent_true":
			expr = "100.0*count(CASE WHEN " + col + "=1 THEN 1 END)/nullif(count(*),0)"
		case "count_unique":
			expr = "count(DISTINCT " + col + ")"
		default:
			return nil, ErrInvalid
		}
	}
	var n sql.NullFloat64
	err = tx.QueryRowContext(ctx, "SELECT "+expr+" FROM data_relations l JOIN "+table+" r ON r.__id=l.record_id WHERE l.owner=? AND l.target=? AND l.collection_id=? AND l.field_id=?", owner, ref.URI(), spec.SourceCollection, spec.RelationField).Scan(&n)
	if err != nil {
		return nil, err
	}
	if !n.Valid {
		return nil, nil
	}
	return finiteComputed(n.Float64), nil
}

// ReadComputed evaluates from a single live SQLite snapshot. Null results
// denote missing numeric operands, undefined arithmetic or empty aggregates.
func (s *Service) ReadComputed(ctx context.Context, owner, cid, rid string, revision int64) ([]ComputedValue, error) {
	if !local.ValidID(rid) || revision < 1 {
		return nil, ErrInvalid
	}
	out := make([]ComputedValue, 0)
	err := s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, schema CollectionSchema, table string) error {
		if schema.Collection.Revision != revision {
			return ErrRevision
		}
		record, err := getRecordInTx(ctx, tx, table, schema.Fields, rid)
		if err != nil {
			return err
		}
		specs, err := computedSpecs(ctx, tx, cid)
		if err != nil {
			return err
		}
		for _, spec := range specs {
			valid, err := computedValid(ctx, tx, owner, schema, spec)
			if err != nil {
				return err
			}
			value := ComputedValue{Definition: spec, Valid: valid}
			if valid {
				if spec.Kind == "formula" {
					value.Value, err = formulaValue(spec, record)
				} else {
					value.Value, err = rollupValue(ctx, tx, owner, cid, rid, spec)
				}
				if err != nil {
					return err
				}
			}
			out = append(out, value)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
