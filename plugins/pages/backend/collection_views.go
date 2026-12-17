package backend

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const collectionViewSchema = `
CREATE TABLE collection_views (
 id TEXT PRIMARY KEY NOT NULL,
 collection_id TEXT NOT NULL REFERENCES collections(id),
 title TEXT NOT NULL,
 title_key TEXT NOT NULL,
 revision INTEGER NOT NULL CHECK(revision>0),
 created INTEGER NOT NULL,
 updated INTEGER NOT NULL,
 config TEXT NOT NULL CHECK(json_valid(config)),
 deleted INTEGER NOT NULL DEFAULT 0 CHECK(deleted IN (0,1))
);
CREATE UNIQUE INDEX collection_view_name ON collection_views(collection_id,title_key) WHERE deleted=0;
CREATE INDEX collection_view_order ON collection_views(collection_id,deleted,title_key,id);
`

const maxCollectionViews = 24
const maxViewConfigBytes = 6144

// A view contains presentation metadata only, never copies of records.
type CollectionViewConfig struct {
	Version int            `json:"version"`
	Layout  string         `json:"layout"`
	Query   RecordViewSpec `json:"query"`
	Columns []string       `json:"columns"`
	Hidden  []string       `json:"hidden"`
}
type CollectionView struct {
	Summary
	Config CollectionViewConfig `json:"config"`
	Valid  bool                 `json:"valid"`
}
type ViewReadRequest struct {
	Ref
	ViewID string `json:"viewId"`
}
type ViewSaveRequest struct {
	ViewReadRequest
	ViewRevision int                  `json:"viewRevision"`
	Title        string               `json:"title"`
	Config       CollectionViewConfig `json:"config"`
}
type ViewDeleteRequest struct {
	ViewReadRequest
	ViewRevision int `json:"viewRevision"`
}

// Validate against the same live schema and scalar rules used by record-view.
// Missing property IDs invalidate an existing view instead of broadening its query.
func validateViewConfig(props []CollectionProperty, config CollectionViewConfig) error {
	if config.Version != 1 || len(config.Query.Sort) > 3 || len(config.Columns) > maxCollectionProperties || len(config.Hidden) > maxCollectionProperties {
		return local.Invalid()
	}
	switch config.Layout {
	case "table", "board", "list", "grid":
	default:
		return local.Invalid()
	}
	kinds := map[string]string{"title": "text"}
	for _, p := range props {
		kinds[p.ID] = p.Kind
	}
	for _, ids := range [][]string{config.Columns, config.Hidden} {
		seen := map[string]bool{}
		for _, id := range ids {
			if id == "title" || kinds[id] == "" || seen[id] {
				return local.Invalid()
			}
			seen[id] = true
		}
	}
	if config.Query.Group != "" && kinds[config.Query.Group] == "" {
		return local.Invalid()
	}
	seen := map[string]bool{}
	for _, sort := range config.Query.Sort {
		if kinds[sort.Field] == "" || seen[sort.Field] || (sort.Direction != "ascending" && sort.Direction != "descending") {
			return local.Invalid()
		}
		seen[sort.Field] = true
	}
	if filter := config.Query.Filter; filter != nil {
		kind := kinds[filter.Field]
		if kind == "" {
			return local.Invalid()
		}
		switch filter.Operator {
		case "empty", "not-empty":
			if len(filter.Value) != 0 && !bytes.Equal(bytes.TrimSpace(filter.Value), []byte("null")) {
				return local.Invalid()
			}
		case "eq", "neq", "lt", "gt", "contains":
			value, err := NormalizeCellValue(kind, filter.Value)
			if err != nil || string(value) == "null" {
				return local.Invalid()
			}
			if filter.Operator == "contains" && kind != "text" {
				return local.Invalid()
			}
			if (filter.Operator == "lt" || filter.Operator == "gt") && kind != "number" && kind != "date" {
				return local.Invalid()
			}
		default:
			return local.Invalid()
		}
	}
	return nil
}

func (s *Store) SaveView(ctx context.Context, req ViewSaveRequest) error {
	title := strings.TrimSpace(req.Title)
	if !validCollectionRevision(req.Ref) || !validSaveHeader(Ref{ID: req.ViewID, Revision: req.ViewRevision}, title) {
		return local.Invalid()
	}
	// Normalize optional slices to arrays for a stable frontend contract.
	if req.Config.Columns == nil {
		req.Config.Columns = []string{}
	}
	if req.Config.Hidden == nil {
		req.Config.Hidden = []string{}
	}
	if req.Config.Query.Sort == nil {
		req.Config.Query.Sort = []ViewSort{}
	}
	if filter := req.Config.Query.Filter; filter != nil && len(filter.Value) == 0 && (filter.Operator == "empty" || filter.Operator == "not-empty") {
		filter.Value = json.RawMessage("null")
	}
	raw, err := json.Marshal(req.Config)
	if err != nil || len(raw) > maxViewConfigBytes {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		props, err := readProperties(ctx, tx, req.ID)
		if err != nil {
			return err
		}
		if err := validateViewConfig(props, req.Config); err != nil {
			return err
		}
		var duplicate bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM collection_views
 WHERE collection_id=? AND title_key=? AND deleted=0 AND id<>?)`, req.ID, strings.ToLower(title), req.ViewID).Scan(&duplicate); err != nil {
			return err
		}
		if duplicate {
			return local.Invalid()
		}
		now := time.Now().UnixMilli()
		if req.ViewRevision == 0 {
			var count int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM collection_views WHERE collection_id=? AND deleted=0", req.ID).Scan(&count); err != nil {
				return err
			}
			if count >= maxCollectionViews {
				return local.Invalid()
			}
			return local.Changed(tx.ExecContext(ctx, `INSERT INTO collection_views(id,collection_id,title,title_key,revision,created,updated,config)
 VALUES(?,?,?,?,1,?,?,?) ON CONFLICT(id) DO NOTHING`, req.ViewID, req.ID, title, strings.ToLower(title), now, now, string(raw)))
		}
		return local.Changed(tx.ExecContext(ctx, `UPDATE collection_views SET title=?,title_key=?,revision=revision+1,updated=?,config=?
 WHERE id=? AND collection_id=? AND revision=? AND deleted=0`, title, strings.ToLower(title), now, string(raw), req.ViewID, req.ID, req.ViewRevision))
	})
}

func (s *Store) ListViews(ctx context.Context, ref Ref) ([]Summary, error) {
	if !validCollectionRevision(ref) {
		return nil, local.Invalid()
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := checkCollectionRevision(ctx, tx, ref); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+columns+" FROM collection_views WHERE collection_id=? AND deleted=0 ORDER BY title_key,id LIMIT ?", ref.ID, maxCollectionViews+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Summary{}
	for rows.Next() {
		var item Summary
		if err := rows.Scan(summaryArgs(&item)...); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(items) > maxCollectionViews {
		return nil, local.Invalid()
	}
	return items, rows.Close()
}

func (s *Store) GetView(ctx context.Context, req ViewReadRequest) (*CollectionView, error) {
	if !validCollectionRevision(req.Ref) || !local.ValidID(req.ViewID) {
		return nil, local.Invalid()
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := checkCollectionRevision(ctx, tx, req.Ref); err != nil {
		return nil, err
	}
	return readCollectionView(ctx, tx, req.ID, req.ViewID)
}

func readCollectionView(ctx context.Context, tx *sql.Tx, collectionID, viewID string) (*CollectionView, error) {
	var item CollectionView
	var raw string
	err := tx.QueryRowContext(ctx, "SELECT "+columns+",config FROM collection_views WHERE id=? AND collection_id=? AND deleted=0", viewID, collectionID).Scan(append(summaryArgs(&item.Summary), &raw)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) > maxViewConfigBytes || protocol.Decode([]byte(raw), &item.Config) != nil {
		return nil, local.Invalid()
	}
	props, err := readProperties(ctx, tx, collectionID)
	if err != nil {
		return nil, err
	}
	item.Valid = validateViewConfig(props, item.Config) == nil
	return &item, nil
}

func (s *Store) DeleteView(ctx context.Context, req ViewDeleteRequest) error {
	if !validCollectionRevision(req.Ref) || !local.ValidID(req.ViewID) || req.ViewRevision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := bumpCollection(ctx, tx, req.Ref); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, `UPDATE collection_views SET title='',title_key='',config='{}',deleted=1,revision=revision+1,updated=?
 WHERE id=? AND collection_id=? AND revision=? AND deleted=0`, time.Now().UnixMilli(), req.ViewID, req.ID, req.ViewRevision))
	})
}
