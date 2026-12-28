package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"slices"

	"github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

// Mirror is a one-time migration capability supplied by the Data host.
type Mirror interface {
	Schema(context.Context, string) (data.CollectionSchema, error)
	Records(context.Context, string, string) (data.RecordPage, error)
	Retire(context.Context, string, int64) error
}

type binding struct {
	collection, title string
	published         int64
}

// VerifyMirrors checks the previously acknowledged values against the native
// source. Pending generations are authoritative in Pages. The pre-upgrade
// catalog snapshot preserves the last published value of each pending row.
func VerifyMirrors(ctx context.Context, tx *sql.Tx, version int, mirror Mirror, missing error) error {
	var missingBlocks bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM documents WHERE deleted=0 AND blocks_indexed=0)").Scan(&missingBlocks); err != nil {
		return err
	}
	if missingBlocks {
		return local.Invalid()
	}
	if version < 11 || version > 12 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, "SELECT collection_id,title_id,schema_revision FROM data_bindings ORDER BY collection_id")
	if err != nil {
		return err
	}
	var bindings []binding
	for rows.Next() {
		var b binding
		if err := rows.Scan(&b.collection, &b.title, &b.published); err != nil {
			rows.Close()
			return err
		}
		bindings = append(bindings, b)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, b := range bindings {
		schema, err := mirror.Schema(ctx, b.collection)
		if errors.Is(err, missing) {
			continue
		}
		if err != nil {
			return err
		}
		if !local.ValidID(b.collection) || !local.ValidID(b.title) || len(schema.Fields) == 0 || schema.Fields[0].ID != b.title || schema.Fields[0].Kind != data.FieldText || schema.Collection.Owner != ID || schema.Collection.Revision < b.published {
			return local.Invalid()
		}
		if err := verifyCollection(ctx, tx, mirror, b, schema); err != nil {
			return err
		}
		if err := mirror.Retire(ctx, b.collection, schema.Collection.Revision); err != nil {
			return err
		}
	}
	return nil
}

func verifyCollection(ctx context.Context, tx *sql.Tx, mirror Mirror, b binding, schema data.CollectionSchema) error {
	var pending, deleted bool
	var title string
	if err := tx.QueryRowContext(ctx, `SELECT title,deleted,EXISTS(SELECT 1 FROM data_pending WHERE collection_id=collections.id AND record_id='') FROM collections WHERE id=?`, b.collection).Scan(&title, &deleted, &pending); err != nil {
		return err
	}
	if !pending && (!deleted && schema.Collection.Name != title+" · "+b.collection[:12] || schema.Collection.Archived != deleted) {
		return local.Invalid()
	}
	properties, err := readProperties(ctx, tx, b.collection)
	if err != nil {
		return err
	}
	if !pending && !deleted && !slices.EqualFunc(properties, schema.Fields[1:], func(p CollectionProperty, f data.Field) bool {
		return p.ID == f.ID && p.Name == f.Name && p.Kind == string(f.Kind)
	}) {
		return local.Invalid()
	}
	if deleted {
		return nil
	}
	var expected int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM collection_records r WHERE r.collection_id=? AND r.deleted=0 AND NOT EXISTS(SELECT 1 FROM data_pending p WHERE p.collection_id=r.collection_id AND p.record_id=r.id)`, b.collection).Scan(&expected); err != nil {
		return err
	}
	count := 0
	for after := ""; ; {
		page, err := mirror.Records(ctx, b.collection, after)
		if err != nil {
			return err
		}
		for _, row := range page.Items {
			var dirty, removed bool
			var name string
			if err := tx.QueryRowContext(ctx, `SELECT title,deleted,EXISTS(SELECT 1 FROM data_pending p WHERE p.collection_id=r.collection_id AND p.record_id=r.id) FROM collection_records r WHERE r.collection_id=? AND r.id=?`, b.collection, row.ID).Scan(&name, &removed, &dirty); err != nil {
				return err
			}
			if dirty {
				continue
			}
			if removed {
				return local.Invalid()
			}
			count++
			if !sameJSON(row.Values[b.title], name) {
				return local.Invalid()
			}
			for _, p := range properties {
				if pending && !slices.ContainsFunc(schema.Fields, func(f data.Field) bool { return f.ID == p.ID }) {
					continue
				}
				var raw string
				err := tx.QueryRowContext(ctx, "SELECT value FROM collection_cells WHERE collection_id=? AND record_id=? AND property_id=?", b.collection, row.ID, p.ID).Scan(&raw)
				if errors.Is(err, sql.ErrNoRows) {
					raw = "null"
				} else if err != nil {
					return err
				}
				var value any
				if json.Unmarshal([]byte(raw), &value) != nil || !sameJSON(row.Values[p.ID], value) {
					return local.Invalid()
				}
			}
		}
		if page.Next == "" {
			break
		}
		after = page.Next
	}
	if count != expected {
		return local.Invalid()
	}
	return nil
}

func sameJSON(raw json.RawMessage, want any) bool {
	var got any
	return json.Unmarshal(raw, &got) == nil && reflect.DeepEqual(got, want)
}
