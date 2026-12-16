package backend

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
)

const collectionRollupSchema = `
CREATE TABLE collection_rollups (
 id TEXT PRIMARY KEY NOT NULL,
 collection_id TEXT NOT NULL REFERENCES collections(id),
 relation_id TEXT NOT NULL REFERENCES collection_relations(id),
 property_id TEXT REFERENCES collection_properties(id),
 name TEXT NOT NULL,
 name_key TEXT NOT NULL,
 operation TEXT NOT NULL CHECK(operation IN ('count','sum','avg','min','max','count_true','percent_true','count_unique')),
 revision INTEGER NOT NULL CHECK(revision>0),
 deleted INTEGER NOT NULL DEFAULT 0 CHECK(deleted IN (0,1))
);
CREATE UNIQUE INDEX collection_rollup_name ON collection_rollups(collection_id,name_key) WHERE deleted=0;
CREATE INDEX collection_rollup_order ON collection_rollups(collection_id,deleted,name_key,id);
`

const maxCollectionRollups = 16

type CollectionRollup struct {
	Ref
	Name       string `json:"name"`
	RelationID string `json:"relationId"`
	PropertyID string `json:"propertyId"`
	Operation  string `json:"operation"`
}
type RollupSaveRequest struct {
	Ref
	Rollup CollectionRollup `json:"rollup"`
}
type RollupDeleteRequest struct {
	Ref
	RollupID       string `json:"rollupId"`
	RollupRevision int    `json:"rollupRevision"`
}
type RollupDefinition struct {
	CollectionRollup
	Valid bool `json:"valid"`
}
type RollupValue struct {
	RecordID string   `json:"recordId"`
	RollupID string   `json:"rollupId"`
	Value    *float64 `json:"value"`
}
type RollupPage struct {
	Definitions []RollupDefinition `json:"definitions"`
	Values      []RollupValue      `json:"values"`
}

// Missing dependencies are retained as invalid definitions. No stored
// computed cells, recursive dependencies, or implicit fallback to zero.
func rollupValid(ctx context.Context, tx *sql.Tx, collection string, item CollectionRollup) (bool, error) {
	var target string
	err := tx.QueryRowContext(ctx, `SELECT r.target_collection_id FROM collection_relations r
 JOIN collections c ON c.id=r.target_collection_id AND c.deleted=0
 WHERE r.collection_id=? AND r.id=? AND r.deleted=0`, collection, item.RelationID).Scan(&target)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if item.Operation == "count" {
		return item.PropertyID == "", nil
	}
	if !local.ValidID(item.PropertyID) {
		return false, nil
	}
	var kind string
	err = tx.QueryRowContext(ctx, `SELECT kind FROM collection_properties WHERE collection_id=? AND id=? AND deleted=0`, target, item.PropertyID).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	switch item.Operation {
	case "sum", "avg", "min", "max":
		return kind == "number", nil
	case "count_true", "percent_true":
		return kind == "checkbox", nil
	case "count_unique":
		return validPropertyKind(kind), nil
	}
	return false, nil
}

func (s *Store) SaveRollup(ctx context.Context, req RollupSaveRequest) error {
	item := req.Rollup
	item.Name = strings.TrimSpace(item.Name)
	if !validCollectionRevision(req.Ref) || !local.ValidID(item.ID) || item.Revision < 0 ||
		!local.ValidID(item.RelationID) || item.Name == "" || !local.TextOK(item.Name, 120) || strings.ContainsFunc(item.Name, unicode.IsControl) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		valid, err := rollupValid(ctx, tx, req.ID, item)
		if err != nil {
			return err
		}
		if !valid {
			return local.Invalid()
		}
		var duplicate bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM collection_rollups
 WHERE collection_id=? AND name_key=? AND deleted=0 AND id<>?)`, req.ID, strings.ToLower(item.Name), item.ID).Scan(&duplicate); err != nil {
			return err
		}
		if duplicate {
			return local.Invalid()
		}
		if item.Revision == 0 {
			var count int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM collection_rollups WHERE collection_id=? AND deleted=0", req.ID).Scan(&count); err != nil {
				return err
			}
			if count >= maxCollectionRollups {
				return local.Invalid()
			}
			return local.Changed(tx.ExecContext(ctx, `INSERT INTO collection_rollups(id,collection_id,relation_id,property_id,name,name_key,operation,revision)
 VALUES(?,?,?,nullif(?,''),?,?,?,1) ON CONFLICT(id) DO NOTHING`, item.ID, req.ID, item.RelationID, item.PropertyID, item.Name, strings.ToLower(item.Name), item.Operation))
		}
		// Editing a definition preserves its ID, including explicit repair
		// after a dependency was deleted.
		return local.Changed(tx.ExecContext(ctx, `UPDATE collection_rollups SET relation_id=?,property_id=nullif(?,''),name=?,name_key=?,operation=?,revision=revision+1
 WHERE collection_id=? AND id=? AND revision=? AND deleted=0`, item.RelationID, item.PropertyID, item.Name, strings.ToLower(item.Name), item.Operation, req.ID, item.ID, item.Revision))
	})
}

func (s *Store) DeleteRollup(ctx context.Context, req RollupDeleteRequest) error {
	if !validCollectionRevision(req.Ref) || !local.ValidID(req.RollupID) || req.RollupRevision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, `UPDATE collection_rollups SET deleted=1,name='',name_key='',property_id=NULL,revision=revision+1
 WHERE collection_id=? AND id=? AND revision=? AND deleted=0`, req.ID, req.RollupID, req.RollupRevision))
	})
}

func listRollupDefinitions(ctx context.Context, tx *sql.Tx, collection string) ([]RollupDefinition, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id,revision,name,relation_id,coalesce(property_id,''),operation FROM collection_rollups
 WHERE collection_id=? AND deleted=0 ORDER BY name_key,id LIMIT ?`, collection, maxCollectionRollups+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RollupDefinition{}
	for rows.Next() {
		var item RollupDefinition
		if err := rows.Scan(&item.ID, &item.Revision, &item.Name, &item.RelationID, &item.PropertyID, &item.Operation); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(items) > maxCollectionRollups {
		return nil, local.Invalid()
	}
	return items, nil
}

func readRollupDefinitions(ctx context.Context, tx *sql.Tx, collection string) ([]RollupDefinition, error) {
	items, err := listRollupDefinitions(ctx, tx, collection)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Valid, err = rollupValid(ctx, tx, collection, items[i].CollectionRollup)
		if err != nil {
			return nil, err
		}
	}
	return items, nil
}

// All values and dependency validity in one request are computed from
// the same SQLite snapshot, including other collections' scalar values.
func (s *Store) ReadRollups(ctx context.Context, req RelationCountRequest) (RollupPage, error) {
	if !validCollectionRevision(req.Ref) || len(req.RecordIDs) > pageSize {
		return RollupPage{}, local.Invalid()
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return RollupPage{}, err
	}
	defer tx.Rollback()
	if err := checkCollectionRevision(ctx, tx, req.Ref); err != nil {
		return RollupPage{}, err
	}
	seen := map[string]bool{}
	for _, id := range req.RecordIDs {
		if !local.ValidID(id) || seen[id] {
			return RollupPage{}, local.Invalid()
		}
		seen[id] = true
		if err := liveRecord(ctx, tx, req.ID, id); err != nil {
			return RollupPage{}, err
		}
	}
	definitions, err := readRollupDefinitions(ctx, tx, req.ID)
	if err != nil {
		return RollupPage{}, err
	}
	page := RollupPage{Definitions: definitions, Values: []RollupValue{}}
	if len(req.RecordIDs) == 0 {
		return page, nil
	}
	for _, def := range definitions {
		if !def.Valid {
			continue
		}
		values, err := readRollupValues(ctx, tx, req.ID, req.RecordIDs, def)
		if err != nil {
			return RollupPage{}, err
		}
		page.Values = append(page.Values, values...)
	}
	return page, nil
}

func readRollupValues(ctx context.Context, tx *sql.Tx, collection string, records []string, def RollupDefinition) ([]RollupValue, error) {
	marks := strings.TrimSuffix(strings.Repeat("?,", len(records)), ",")
	var values []RollupValue
	// Fixed SQL allowlist; no user-controlled SQL expressions.
	expr := map[string]string{
		"count":        "count(l.target_record_id)",
		"sum":          "total(json_extract(v.value,'$'))",
		"avg":          "avg(json_extract(v.value,'$'))",
		"min":          "min(json_extract(v.value,'$'))",
		"max":          "max(json_extract(v.value,'$'))",
		"count_true":   "count(CASE WHEN json_type(v.value)='true' THEN 1 END)",
		"percent_true": "100.0*count(CASE WHEN json_type(v.value)='true' THEN 1 END)/nullif(count(l.target_record_id),0)",
		"count_unique": "count(DISTINCT json_extract(v.value,'$'))",
	}[def.Operation]
	if expr == "" {
		return nil, local.Invalid()
	}
	args := []any{def.RelationID, def.PropertyID, collection}
	for _, id := range records {
		args = append(args, id)
	}
	rows, err := tx.QueryContext(ctx, "SELECT r.id,"+expr+` FROM collection_records r
 LEFT JOIN collection_record_links l ON l.collection_id=r.collection_id AND l.record_id=r.id AND l.relation_id=?
 LEFT JOIN collection_cells v ON v.collection_id=l.target_collection_id AND v.record_id=l.target_record_id AND v.property_id=?
 WHERE r.collection_id=? AND r.deleted=0 AND r.id IN (`+marks+`) GROUP BY r.id ORDER BY r.id`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var value RollupValue
		var number sql.NullFloat64
		value.RollupID = def.ID
		if err := rows.Scan(&value.RecordID, &number); err != nil {
			rows.Close()
			return nil, err
		}
		if number.Valid {
			if math.IsNaN(number.Float64) || math.IsInf(number.Float64, 0) {
				rows.Close()
				return nil, local.Invalid()
			}
			n := number.Float64
			value.Value = &n
		}
		values = append(values, value)
	}
	err = rows.Err()
	closeErr := rows.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return values, nil
}
