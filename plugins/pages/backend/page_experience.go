package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Presentation is independent of the content revision. Drafts are never
// included in the live document catalog, relations or knowledge projections.
const pageExperienceSchema = `
CREATE TABLE page_options (
 id TEXT PRIMARY KEY REFERENCES documents(id),
 revision INTEGER NOT NULL DEFAULT 1,
 icon TEXT NOT NULL DEFAULT '',
 cover TEXT NOT NULL DEFAULT '',
 favorite INTEGER NOT NULL DEFAULT 0 CHECK(favorite IN (0,1)),
 wide INTEGER NOT NULL DEFAULT 0 CHECK(wide IN (0,1)),
 small INTEGER NOT NULL DEFAULT 0 CHECK(small IN (0,1)),
 locked INTEGER NOT NULL DEFAULT 0 CHECK(locked IN (0,1)),
 visited INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX page_options_recent ON page_options(visited DESC,id);
CREATE TABLE page_recovery (
 id TEXT PRIMARY KEY,
 token TEXT NOT NULL,
 base_revision INTEGER NOT NULL CHECK(base_revision>=0),
 title TEXT NOT NULL,
 content TEXT NOT NULL CHECK(json_valid(content)),
 updated INTEGER NOT NULL
);
CREATE TRIGGER page_content_locked BEFORE UPDATE OF content,title ON documents
 WHEN OLD.deleted=0 AND NEW.deleted=0 AND EXISTS(SELECT 1 FROM page_options WHERE id=OLD.id AND locked=1)
 BEGIN SELECT RAISE(ABORT,'page locked'); END;
CREATE TRIGGER page_experience_delete AFTER UPDATE OF deleted ON documents
 WHEN OLD.deleted=0 AND NEW.deleted=1
 BEGIN DELETE FROM page_options WHERE id=NEW.id; END;
`

type PageOptions struct {
	Revision int    `json:"revision"`
	Icon     string `json:"icon"`
	Cover    string `json:"cover"`
	Favorite bool   `json:"favorite"`
	Wide     bool   `json:"wide"`
	Small    bool   `json:"small"`
	Locked   bool   `json:"locked"`
}
type SetPageOptionsRequest struct {
	ID string `json:"id"`
	PageOptions
}
type PageCrumb struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
}
type PageExperience struct {
	Options          PageOptions           `json:"options"`
	Path             []PageCrumb           `json:"path"`
	TreeRevision     int                   `json:"treeRevision"`
	Parent           string                `json:"parent"`
	RecordID         string                `json:"recordId"`
	RecordNavigation *RecordPageNavigation `json:"recordNavigation,omitempty"`
}
type PageContextRequest struct {
	ID     string `json:"id"`
	ViewID string `json:"viewId,omitempty"`
}

func (s *Store) PageContext(ctx context.Context, req PageContextRequest) (*PageExperience, error) {
	if !local.ValidID(req.ID) || (req.ViewID != "" && !local.ValidID(req.ViewID)) {
		return nil, local.Invalid()
	}
	result := PageExperience{Path: []PageCrumb{}}
	o := &result.Options
	err := s.QueryRowContext(ctx, `SELECT coalesce(o.revision,0),coalesce(o.icon,''),coalesce(o.cover,''),coalesce(o.favorite,0),
 coalesce(o.wide,0),coalesce(o.small,0),coalesce(o.locked,0),t.revision,coalesce(t.parent,''),coalesce(p.record_id,'')
 FROM documents d JOIN page_tree t ON t.id=d.id LEFT JOIN page_options o ON o.id=d.id LEFT JOIN record_pages p ON p.document_id=d.id
 WHERE d.id=? AND d.deleted=0`, req.ID).Scan(&o.Revision, &o.Icon, &o.Cover, &o.Favorite, &o.Wide, &o.Small, &o.Locked, &result.TreeRevision, &result.Parent, &result.RecordID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.QueryContext(ctx, `WITH RECURSIVE ancestors(id,parent,depth) AS (
 SELECT id,parent,0 FROM page_tree WHERE id=?
 UNION ALL SELECT t.id,t.parent,a.depth+1 FROM page_tree t JOIN ancestors a ON t.id=a.parent WHERE a.depth<?
 ) SELECT t.id,t.kind,CASE WHEN t.kind='folder' THEN t.title ELSE d.title END
 FROM ancestors a JOIN page_tree t ON t.id=a.id LEFT JOIN documents d ON d.id=t.id ORDER BY a.depth DESC`, req.ID, maxTreeDepth)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var crumb PageCrumb
		if err := rows.Scan(&crumb.ID, &crumb.Kind, &crumb.Title); err != nil {
			return nil, err
		}
		result.Path = append(result.Path, crumb)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if result.RecordID != "" {
		result.RecordNavigation, err = s.RecordNavigation(ctx, result.RecordID, req.ViewID)
		if err != nil {
			return nil, err
		}
	}
	return &result, nil
}
func (s *Store) SetPageOptions(ctx context.Context, req SetPageOptionsRequest) error {
	if !local.ValidID(req.ID) || req.Revision < 0 || !local.TextOK(req.Icon, 32) || strings.ContainsFunc(req.Icon, unicode.IsControl) {
		return local.Invalid()
	}
	if req.Cover != "" {
		ref, err := protocol.ParseResourceRef(req.Cover)
		if err != nil || ref.Owner != "pavlith.drive" || ref.Type != "entry" {
			return local.Invalid()
		}
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if req.Revision == 0 {
			return local.Changed(tx.ExecContext(ctx, `INSERT INTO page_options(id,icon,cover,favorite,wide,small,locked)
 SELECT id,?,?,?,?,?,? FROM documents WHERE id=? AND deleted=0 ON CONFLICT(id) DO NOTHING`, req.Icon, req.Cover, req.Favorite, req.Wide, req.Small, req.Locked, req.ID))
		}
		return local.Changed(tx.ExecContext(ctx, `UPDATE page_options SET icon=?,cover=?,favorite=?,wide=?,small=?,locked=?,revision=revision+1
 WHERE id=? AND revision=? AND EXISTS(SELECT 1 FROM documents WHERE id=? AND deleted=0)`, req.Icon, req.Cover, req.Favorite, req.Wide, req.Small, req.Locked, req.ID, req.Revision, req.ID))
	})
}
func (s *Store) VisitPage(ctx context.Context, req documentID) error {
	if !local.ValidID(req.ID) {
		return local.Invalid()
	}
	_, err := s.ExecContext(ctx, `INSERT INTO page_options(id,visited) SELECT id,? FROM documents WHERE id=? AND deleted=0
 ON CONFLICT(id) DO UPDATE SET visited=excluded.visited`, time.Now().UnixMilli(), req.ID)
	return err
}

type ShortcutRequest struct {
	Kind string `json:"kind"`
}
type PageShortcut struct {
	RecordID string `json:"recordId,omitempty"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Icon     string `json:"icon"`
	Revision int    `json:"revision"`
}

func (s *Store) PageShortcuts(ctx context.Context, req ShortcutRequest) ([]PageShortcut, error) {
	var query string
	switch req.Kind {
	case "recent":
		query = "SELECT d.id,d.title,o.icon FROM page_options o JOIN documents d ON d.id=o.id WHERE d.deleted=0 AND o.visited>0 ORDER BY o.visited DESC,d.id LIMIT 24"
	case "draft":
		query = "SELECT id,title,'' FROM page_recovery WHERE id NOT LIKE 'template:%' AND NOT EXISTS(SELECT 1 FROM documents d WHERE d.id=page_recovery.id AND d.deleted=1) ORDER BY updated DESC,id LIMIT 32"
	default:
		return nil, local.Invalid()
	}
	rows, err := s.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PageShortcut{}
	for rows.Next() {
		var item PageShortcut
		if err := rows.Scan(&item.ID, &item.Title, &item.Icon); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type DuplicatePageRequest struct {
	Ref
	NewID string `json:"newId"`
	Title string `json:"title"`
}

func (s *Store) DuplicatePage(ctx context.Context, req DuplicatePageRequest) error {
	title := strings.TrimSpace(req.Title)
	if !local.ValidID(req.ID) || !local.ValidID(req.NewID) || req.ID == req.NewID || req.Revision < 1 || !validTreeTitle(title) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := checkSidebarID(ctx, tx, req.NewID); err != nil {
			return err
		}
		var raw string
		var parent sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT d.content,t.parent FROM documents d JOIN page_tree t ON t.id=d.id
 WHERE d.id=? AND d.revision=? AND d.deleted=0 AND NOT EXISTS(SELECT 1 FROM record_pages p WHERE p.document_id=d.id)`, req.ID, req.Revision).Scan(&raw, &parent); err != nil {
			return err
		}
		refs := copyReferences{document: req.ID, newDocument: req.NewID}
		body, entries, err := clonePageBody(json.RawMessage(raw), &refs)
		if err != nil {
			return err
		}
		if err := insertDocument(ctx, tx, req.NewID, title, body); err != nil {
			return err
		}
		if err := replaceBlocks(ctx, tx, req.NewID, entries); err != nil {
			return err
		}
		if err := local.Changed(tx.ExecContext(ctx, "UPDATE page_tree SET parent=?,position=coalesce((SELECT max(position)+1 FROM page_tree WHERE parent IS ? AND id<>?),1) WHERE id=?", treeParent(parent.String), treeParent(parent.String), req.NewID, req.NewID)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO page_options(id,icon,cover,wide,small) SELECT ?,icon,cover,wide,small FROM page_options WHERE id=?`, req.NewID, req.ID)
		return err
	})
}

type PageParentRequest struct {
	ID     string `json:"id"`
	Search string `json:"search"`
	After  string `json:"after"`
}
type PageParentPage struct {
	Items []PageCrumb `json:"items"`
	Next  string      `json:"next"`
}

// Exclude the moving subtree from the candidate list. MoveTreeEntry still
// validates ancestry, depth and optimistic revision at commit time.
func (s *Store) PageParents(ctx context.Context, req PageParentRequest) (PageParentPage, error) {
	if !local.ValidID(req.ID) || !local.TextOK(req.Search, 192) {
		return PageParentPage{}, local.Invalid()
	}
	cursor, err := local.DecodeCursor(req.After)
	if err != nil {
		return PageParentPage{}, err
	}
	rows, err := s.QueryContext(ctx, `WITH RECURSIVE descendants(id) AS (
 SELECT id FROM page_tree WHERE id=?
 UNION SELECT t.id FROM page_tree t JOIN descendants c ON t.parent=c.id
 ), entries AS (
 SELECT t.id,t.kind,CASE WHEN t.kind='folder' THEN t.title ELSE d.title END title,
 CASE WHEN t.kind='folder' THEN '0:'||lower(t.title) ELSE '1:'||d.title_key END sort_key
 FROM page_tree t LEFT JOIN documents d ON d.id=t.id AND t.kind='page'
 WHERE NOT EXISTS(SELECT 1 FROM descendants c WHERE c.id=t.id) AND NOT EXISTS(SELECT 1 FROM record_pages p WHERE p.document_id=t.id)
 )
 SELECT id,kind,title,sort_key FROM entries WHERE instr(lower(title),?)>0
 AND (sort_key>? OR (sort_key=? AND id>?)) ORDER BY sort_key,id LIMIT `+strconv.Itoa(pageSize+1), req.ID, strings.ToLower(strings.TrimSpace(req.Search)), cursor.Key, cursor.Key, cursor.ID)
	if err != nil {
		return PageParentPage{}, err
	}
	defer rows.Close()
	page := PageParentPage{Items: []PageCrumb{}}
	var last local.Cursor
	for rows.Next() {
		var item PageCrumb
		var key string
		if err := rows.Scan(&item.ID, &item.Kind, &item.Title, &key); err != nil {
			return PageParentPage{}, err
		}
		if len(page.Items) == pageSize {
			page.Next = last.Encode()
			break
		}
		page.Items = append(page.Items, item)
		last = local.Cursor{Key: key, ID: item.ID}
	}
	return page, rows.Err()
}
