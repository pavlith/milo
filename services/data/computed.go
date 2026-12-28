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
		if spec.Expression == nil || spec.Operation != "" || spec.SourceCollection != "" || spec.RelationField != "" || spec.ValueField != "" || spec.Direction != "" {
			return false, nil
		}
		_, err := expressionReferences(*spec.Expression)
		return err == nil, nil
	case "rollup":
		if spec.Expression != nil || !local.ValidID(spec.SourceCollection) || !local.ValidID(spec.RelationField) {
			return false, nil
		}
		source, err := schemaInTx(ctx, tx, owner, spec.SourceCollection)
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		relationSchema := source
		if spec.Direction == "outgoing" {
			relationSchema = schema
		} else if spec.Direction != "" && spec.Direction != "incoming" {
			return false, nil
		}
		f, ok := fieldByID(relationSchema.Fields, spec.RelationField)
		if !ok || (f.Kind != FieldReference && f.Kind != FieldMultiReference) {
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
		if err := s.editableSchema(ctx, tx, owner, cid); err != nil {
			return err
		}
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
		if err := validateComputedGraph(schema, specs); err != nil {
			return err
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
	if spec.Direction == "outgoing" {
		prefix := "milo://milo.data/record/" + spec.SourceCollection + ":"
		err = tx.QueryRowContext(ctx, "SELECT "+expr+" FROM data_relations l JOIN "+table+" r ON l.target=(?||r.__id) WHERE l.owner=? AND l.collection_id=? AND l.record_id=? AND l.field_id=?", prefix, owner, cid, rid, spec.RelationField).Scan(&n)
	} else {
		err = tx.QueryRowContext(ctx, "SELECT "+expr+" FROM data_relations l JOIN "+table+" r ON r.__id=l.record_id WHERE l.owner=? AND l.target=? AND l.collection_id=? AND l.field_id=?", owner, ref.URI(), spec.SourceCollection, spec.RelationField).Scan(&n)
	}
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
		cache := map[string]any{}
		visiting := map[string]bool{}
		var evaluate func(string) (any, error)
		evaluate = func(id string) (any, error) {
			if value, ok := cache[id]; ok {
				return value, nil
			}
			if visiting[id] {
				return nil, ErrInvalid
			}
			if field, ok := fieldByID(schema.Fields, id); ok {
				// Floating-point formula arithmetic must never interpret money.
				if field.Kind == FieldCurrency {
					return nil, ErrValue
				}
				var value any
				err := json.Unmarshal(record.Values[id], &value)
				return value, err
			}
			var spec *ComputedSpec
			for i := range specs {
				if specs[i].ID == id {
					spec = &specs[i]
					break
				}
			}
			if spec == nil {
				return nil, ErrNotFound
			}
			valid, err := computedValid(ctx, tx, owner, schema, *spec)
			if err != nil {
				return nil, err
			}
			if !valid {
				return nil, ErrValue
			}
			visiting[id] = true
			defer delete(visiting, id)
			var value any
			if spec.Expression != nil {
				value, err = evaluateExpression(*spec.Expression, evaluate, 1)
			} else {
				var number *float64
				number, err = rollupValue(ctx, tx, owner, cid, rid, *spec)
				if number != nil {
					value = *number
				}
			}
			if err == nil {
				cache[id] = value
			}
			return value, err
		}
		for _, spec := range specs {
			value, err := evaluate(spec.ID)
			item := ComputedValue{Definition: spec, Valid: err == nil, Value: json.RawMessage("null")}
			if err == nil {
				raw, marshalErr := json.Marshal(value)
				if marshalErr != nil || len(raw) > MaxValueBytes {
					item.Valid = false
				} else {
					item.Value = raw
				}
			}
			out = append(out, item)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// validateComputedGraph checks all dependencies, including inactive branches,
// before persisting a definition. A missing dependency after a schema edit is
// retained but reported invalid on read rather than silently removed.
func validateComputedGraph(schema CollectionSchema, specs []ComputedSpec) error {
	all := map[string]ComputedSpec{}
	for _, spec := range specs {
		all[spec.ID] = spec
	}
	state := map[string]int{}
	var visit func(string) error
	visit = func(id string) error {
		if f, ok := fieldByID(schema.Fields, id); ok {
			if f.Kind == FieldCurrency {
				return ErrInvalid
			}
			return nil
		}
		if state[id] == 1 {
			return ErrInvalid
		}
		if state[id] == 2 {
			return nil
		}
		spec, ok := all[id]
		if !ok {
			return ErrInvalid
		}
		state[id] = 1
		if spec.Expression != nil {
			refs, err := expressionReferences(*spec.Expression)
			if err != nil {
				return err
			}
			for _, ref := range refs {
				if err := visit(ref); err != nil {
					return err
				}
			}
		}
		state[id] = 2
		return nil
	}
	for id := range all {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}
