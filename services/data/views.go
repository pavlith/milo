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
	MaxViews     = 32
	MaxViewBytes = 65536
)

type SavedQuery = dataapi.SavedQuery

type ViewSpec = dataapi.ViewSpec

type SavedView = dataapi.SavedView

type ViewCatalog = dataapi.ViewCatalog

func viewQuery(v ViewSpec, revision int64, after string, limit int) RecordQuery {
	return RecordQuery{SchemaRevision: revision, Filter: v.Query.Filter, Sort: v.Query.Sort, Fields: v.Query.Fields, Text: v.Query.Text, Count: v.Query.Count, After: after, Limit: limit}
}

func viewValid(ctx context.Context, tx *sql.Tx, schema CollectionSchema, v ViewSpec) (bool, error) {
	if !local.ValidID(v.ID) {
		return false, nil
	}
	if _, ok := normalizedName(v.Name); !ok {
		return false, nil
	}
	if len(v.Query.Sort) > MaxSortFields || len(v.Query.Fields) > MaxFields {
		return false, nil
	}
	switch v.Kind {
	case "table", "list", "gallery":
		if v.GroupField != "" || v.DateField != "" {
			return false, nil
		}
	case "board":
		f, ok := fieldByID(schema.Fields, v.GroupField)
		if !ok || f.Kind != FieldSelect || v.DateField != "" {
			return false, nil
		}
	case "calendar":
		f, ok := fieldByID(schema.Fields, v.DateField)
		if !ok || (f.Kind != FieldDate && f.Kind != FieldDateTime) || v.GroupField != "" {
			return false, nil
		}
	default:
		return false, nil
	}
	_, _, all, err := compileQueryFields(schema, viewQuery(v, schema.Collection.Revision, "", 1))
	if err != nil {
		return false, nil
	}
	if v.Query.Filter != nil {
		c := filterCompiler{fields: all}
		if _, err := c.compile(*v.Query.Filter, 1); err != nil {
			return false, nil
		}
	}
	if v.Query.Text != "" {
		term := strings.TrimSpace(v.Query.Text)
		if term == "" || !local.TextOK(term, 256) || strings.ContainsRune(term, 0) {
			return false, nil
		}
		indexes, err := indexesInTx(ctx, tx, schema.Collection.ID)
		if err != nil {
			return false, err
		}
		found := false
		for _, i := range indexes {
			if i.Kind == "fts" {
				found = true
				break
			}
		}
		if !found {
			return false, nil
		}
	}
	return true, nil
}

func readViews(ctx context.Context, tx *sql.Tx, cid string) ([]ViewSpec, error) {
	rows, err := tx.QueryContext(ctx, "SELECT definition FROM data_views WHERE collection_id=? ORDER BY position", cid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ViewSpec, 0)
	for rows.Next() {
		var raw string
		var v ViewSpec
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func viewsInTx(ctx context.Context, tx *sql.Tx, schema CollectionSchema) (ViewCatalog, error) {
	specs, err := readViews(ctx, tx, schema.Collection.ID)
	if err != nil {
		return ViewCatalog{}, err
	}
	out := ViewCatalog{SchemaRevision: schema.Collection.Revision, Views: make([]SavedView, 0, len(specs))}
	for _, v := range specs {
		valid, err := viewValid(ctx, tx, schema, v)
		if err != nil {
			return ViewCatalog{}, err
		}
		out.Views = append(out.Views, SavedView{Definition: v, Valid: valid})
	}
	return out, nil
}

func (s *Service) ListViews(ctx context.Context, owner, cid string) (ViewCatalog, error) {
	var out ViewCatalog
	err := s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, schema CollectionSchema, _ string) error {
		var err error
		out, err = viewsInTx(ctx, tx, schema)
		return err
	})
	if err != nil {
		return ViewCatalog{}, err
	}
	return out, nil
}

// ReplaceViews is an ordered, revision-checked replacement of view metadata.
// Invalid dependencies from later schema edits are retained on read.
func (s *Service) ReplaceViews(ctx context.Context, owner, cid string, revision int64, specs []ViewSpec) (ViewCatalog, error) {
	if revision < 1 || len(specs) > MaxViews {
		return ViewCatalog{}, ErrInvalid
	}
	var out ViewCatalog
	err := s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, schema CollectionSchema, _ string) error {
		if err := s.editableSchema(ctx, tx, owner, cid); err != nil {
			return err
		}
		if schema.Collection.Revision != revision {
			return ErrRevision
		}
		ids, names := map[string]bool{}, map[string]bool{}
		raws := make([]string, 0, len(specs))
		for _, v := range specs {
			name, ok := normalizedName(v.Name)
			if !ok || ids[v.ID] || names[strings.ToLower(name)] {
				return ErrInvalid
			}
			ids[v.ID], names[strings.ToLower(name)] = true, true
			v.Name = name
			valid, err := viewValid(ctx, tx, schema, v)
			if err != nil {
				return err
			}
			if !valid {
				return ErrInvalid
			}
			raw, err := json.Marshal(v)
			if err != nil {
				return err
			}
			if len(raw) > MaxViewBytes {
				return ErrInvalid
			}
			raws = append(raws, string(raw))
		}
		if err := queueCollectionResources(ctx, tx, owner, cid); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM data_views WHERE collection_id=?", cid); err != nil {
			return err
		}
		for i, v := range specs {
			if _, err := tx.ExecContext(ctx, "INSERT INTO data_views(collection_id,id,position,definition) VALUES(?,?,?,?)", cid, v.ID, i, raws[i]); err != nil {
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
		if err := catalogChange(ctx, tx, owner, cid, "collection.views", revision+1); err != nil {
			return err
		}
		schema.Collection.Revision = revision + 1
		out, err = viewsInTx(ctx, tx, schema)
		return err
	})
	if err != nil {
		return ViewCatalog{}, err
	}
	return out, nil
}

// QueryView reuses QueryRecords. All view writes and schema changes bump
// the collection revision, so a change between lookup and query is rejected.
func (s *Service) QueryView(ctx context.Context, owner, cid, viewID string, revision int64, after string, limit int) (QueryResult, error) {
	if !local.ValidID(viewID) || revision < 1 {
		return QueryResult{}, ErrInvalid
	}
	var q RecordQuery
	err := s.recordTransaction(ctx, owner, cid, func(tx *sql.Tx, schema CollectionSchema, _ string) error {
		if schema.Collection.Revision != revision {
			return ErrRevision
		}
		var raw string
		err := tx.QueryRowContext(ctx, "SELECT definition FROM data_views WHERE collection_id=? AND id=?", cid, viewID).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var v ViewSpec
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return err
		}
		valid, err := viewValid(ctx, tx, schema, v)
		if err != nil {
			return err
		}
		if !valid {
			return ErrInvalid
		}
		q = viewQuery(v, revision, after, limit)
		return nil
	})
	if err != nil {
		return QueryResult{}, err
	}
	return s.QueryRecords(ctx, owner, cid, q)
}
