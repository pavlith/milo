package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

const MaxIndexes = 16

type IndexSpec = dataapi.IndexSpec

type IndexCatalog = dataapi.IndexCatalog

func indexName(collection, id string) (string, error) {
	if !local.ValidID(collection) || !local.ValidID(id) {
		return "", ErrInvalid
	}
	return "idx_" + collection + "_" + id, nil
}

func ftsName(collection string) (string, error) {
	if !local.ValidID(collection) {
		return "", ErrInvalid
	}
	return "fts_" + collection, nil
}

func validateIndexes(fields []Field, specs []IndexSpec) error {
	if len(specs) > MaxIndexes {
		return ErrInvalid
	}
	all := map[string]Field{}
	for _, f := range fields {
		all[f.ID] = f
	}
	ids := map[string]bool{}
	fullText := false
	for _, spec := range specs {
		if !local.ValidID(spec.ID) || ids[spec.ID] || len(spec.Fields) == 0 {
			return ErrInvalid
		}
		ids[spec.ID] = true
		switch spec.Kind {
		case "normal", "unique":
			if len(spec.Fields) > 4 {
				return ErrInvalid
			}
		case "fts":
			if fullText || len(spec.Fields) > 8 {
				return ErrInvalid
			}
			fullText = true
		default:
			return ErrInvalid
		}
		seen := map[string]bool{}
		for _, id := range spec.Fields {
			f, ok := all[id]
			if !ok || seen[id] {
				return ErrInvalid
			}
			seen[id] = true
			if spec.Kind == "fts" {
				switch f.Kind {
				case FieldText, FieldLongText, FieldEmail, FieldPhone:
				default:
					return ErrInvalid
				}
			} else if !scalarFilter(f.Kind) {
				return ErrInvalid
			}
		}
	}
	return nil
}

func indexesInTx(ctx context.Context, tx *sql.Tx, id string) ([]IndexSpec, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id,kind,fields FROM data_indexes WHERE collection_id=? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]IndexSpec, 0)
	for rows.Next() {
		var spec IndexSpec
		var raw string
		if err := rows.Scan(&spec.ID, &spec.Kind, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &spec.Fields); err != nil {
			return nil, err
		}
		out = append(out, spec)
	}
	return out, rows.Err()
}

func indexColumns(spec IndexSpec) ([]string, error) {
	cols := make([]string, 0, len(spec.Fields))
	for _, id := range spec.Fields {
		col, err := columnName(id)
		if err != nil {
			return nil, err
		}
		cols = append(cols, col)
	}
	return cols, nil
}

// dropFullText must run before replacing a physical records table.
func dropFullText(ctx context.Context, tx *sql.Tx, id string) error {
	fts, err := ftsName(id)
	if err != nil {
		return err
	}
	for _, suffix := range []string{"_ai", "_au", "_ad"} {
		if _, err := tx.ExecContext(ctx, "DROP TRIGGER IF EXISTS "+fts+suffix); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, "DROP TABLE IF EXISTS "+fts)
	return err
}

func ensureFullText(ctx context.Context, tx *sql.Tx, id string, spec IndexSpec) error {
	fts, err := ftsName(id)
	if err != nil {
		return err
	}
	table, err := tableName(id)
	if err != nil {
		return err
	}
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name=?)", fts).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	cols, err := indexColumns(spec)
	if err != nil {
		return err
	}
	list := strings.Join(cols, ",")
	newCols := make([]string, len(cols))
	for i, col := range cols {
		newCols[i] = "new." + col
	}
	insert := "INSERT INTO " + fts + "(rowid," + list + ") VALUES(new.rowid," + strings.Join(newCols, ",") + ");"
	del := "DELETE FROM " + fts + " WHERE rowid=old.rowid;"
	statements := []string{
		"CREATE VIRTUAL TABLE " + fts + " USING fts5(" + list + ",tokenize='unicode61')",
		"INSERT INTO " + fts + "(rowid," + list + ") SELECT rowid," + list + " FROM " + table,
		"CREATE TRIGGER " + fts + "_ai AFTER INSERT ON " + table + " BEGIN " + insert + " END",
		"CREATE TRIGGER " + fts + "_au AFTER UPDATE ON " + table + " BEGIN " + del + insert + " END",
		"CREATE TRIGGER " + fts + "_ad AFTER DELETE ON " + table + " BEGIN " + del + " END",
	}
	for _, stmt := range statements {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func ensureIndexes(ctx context.Context, tx *sql.Tx, id string, specs []IndexSpec) error {
	table, err := tableName(id)
	if err != nil {
		return err
	}
	for _, spec := range specs {
		if spec.Kind == "fts" {
			if err := ensureFullText(ctx, tx, id, spec); err != nil {
				return err
			}
			continue
		}
		name, err := indexName(id, spec.ID)
		if err != nil {
			return err
		}
		cols, err := indexColumns(spec)
		if err != nil {
			return err
		}
		kind := "INDEX"
		if spec.Kind == "unique" {
			kind = "UNIQUE INDEX"
		}
		if _, err := tx.ExecContext(ctx, "CREATE "+kind+" IF NOT EXISTS "+name+" ON "+table+"("+strings.Join(cols, ",")+")"); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) GetIndexes(ctx context.Context, owner, id string) (IndexCatalog, error) {
	var out IndexCatalog
	err := s.recordTransaction(ctx, owner, id, func(tx *sql.Tx, schema CollectionSchema, _ string) error {
		specs, err := indexesInTx(ctx, tx, id)
		if err != nil {
			return err
		}
		out = IndexCatalog{SchemaRevision: schema.Collection.Revision, Indexes: specs}
		return nil
	})
	if err != nil {
		return IndexCatalog{}, err
	}
	return out, nil
}

// ReplaceIndexes changes metadata, indexes and full-text triggers atomically.
func (s *Service) ReplaceIndexes(ctx context.Context, owner, id string, revision int64, specs []IndexSpec) (IndexCatalog, error) {
	if revision < 1 || len(specs) > MaxIndexes {
		return IndexCatalog{}, ErrInvalid
	}
	var out IndexCatalog
	err := s.recordTransaction(ctx, owner, id, func(tx *sql.Tx, schema CollectionSchema, _ string) error {
		if err := s.editableSchema(ctx, tx, owner, id); err != nil {
			return err
		}
		if schema.Collection.Revision != revision {
			return ErrRevision
		}
		if err := validateIndexes(schema.Fields, specs); err != nil {
			return err
		}
		old, err := indexesInTx(ctx, tx, id)
		if err != nil {
			return err
		}
		for _, spec := range old {
			if spec.Kind == "fts" {
				if err := dropFullText(ctx, tx, id); err != nil {
					return err
				}
				continue
			}
			name, err := indexName(id, spec.ID)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "DROP INDEX "+name); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM data_indexes WHERE collection_id=?", id); err != nil {
			return err
		}
		for _, spec := range specs {
			raw, err := json.Marshal(spec.Fields)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO data_indexes(collection_id,id,kind,fields) VALUES(?,?,?,?)", id, spec.ID, spec.Kind, string(raw)); err != nil {
				return err
			}
		}
		if err := ensureIndexes(ctx, tx, id, specs); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, "UPDATE data_collections SET revision=revision+1,updated=max(updated,?) WHERE owner=? AND id=? AND revision=?", time.Now().UnixMilli(), owner, id, revision)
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
		current, err := indexesInTx(ctx, tx, id)
		if err != nil {
			return err
		}
		out = IndexCatalog{SchemaRevision: revision + 1, Indexes: current}
		return catalogChange(ctx, tx, owner, id, "collection.indexes", revision+1)
	})
	if err != nil {
		return IndexCatalog{}, err
	}
	return out, nil
}
