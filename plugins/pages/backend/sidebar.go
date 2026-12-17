package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

// v10: preserve existing visible order, independent of subsequent title changes.
const sidebarSchema = `
ALTER TABLE page_tree ADD COLUMN position INTEGER NOT NULL DEFAULT 0;
WITH ordered AS (SELECT t.id,row_number() OVER(PARTITION BY t.parent ORDER BY t.kind='page',CASE WHEN t.kind='folder' THEN lower(t.title) ELSE d.title_key END,t.id) n FROM page_tree t LEFT JOIN documents d ON d.id=t.id)
UPDATE page_tree SET position=(SELECT n FROM ordered WHERE ordered.id=page_tree.id);
CREATE INDEX page_tree_order ON page_tree(parent,position,id);
ALTER TABLE page_options ADD COLUMN favorite_position INTEGER NOT NULL DEFAULT 0;
WITH ordered AS (SELECT o.id,row_number() OVER(ORDER BY d.title_key,d.id) n FROM page_options o JOIN documents d ON d.id=o.id WHERE favorite=1)
UPDATE page_options SET favorite_position=coalesce((SELECT n FROM ordered WHERE ordered.id=page_options.id),0);
CREATE INDEX page_favorites_order ON page_options(favorite,favorite_position,id);
CREATE TABLE favorite_epoch(revision INTEGER NOT NULL);
INSERT INTO favorite_epoch VALUES(1);
CREATE TRIGGER sidebar_options_insert AFTER INSERT ON page_options BEGIN UPDATE favorite_epoch SET revision=revision+1; END;
CREATE TRIGGER sidebar_options_update AFTER UPDATE ON page_options BEGIN UPDATE favorite_epoch SET revision=revision+1; END;
CREATE TRIGGER sidebar_options_delete AFTER DELETE ON page_options BEGIN UPDATE favorite_epoch SET revision=revision+1; END;
CREATE TABLE sidebar_epoch (revision INTEGER NOT NULL);
INSERT INTO sidebar_epoch VALUES(1);
CREATE TRIGGER sidebar_tree_insert AFTER INSERT ON page_tree BEGIN
 UPDATE page_tree SET position=coalesce((SELECT max(position) FROM page_tree WHERE parent IS NEW.parent AND id<>NEW.id),0)+1 WHERE id=NEW.id;
 UPDATE sidebar_epoch SET revision=revision+1;
END;
CREATE TRIGGER sidebar_tree_update AFTER UPDATE ON page_tree BEGIN UPDATE sidebar_epoch SET revision=revision+1; END;
CREATE TRIGGER sidebar_tree_delete AFTER DELETE ON page_tree BEGIN UPDATE sidebar_epoch SET revision=revision+1; END;
CREATE TRIGGER sidebar_favorite_insert AFTER INSERT ON page_options WHEN NEW.favorite=1 BEGIN
 UPDATE page_options SET favorite_position=(SELECT coalesce(max(favorite_position),0)+1 FROM page_options WHERE id<>NEW.id) WHERE id=NEW.id;
END;
CREATE TRIGGER sidebar_favorite_update AFTER UPDATE OF favorite ON page_options WHEN OLD.favorite=0 AND NEW.favorite=1 BEGIN
 UPDATE page_options SET favorite_position=(SELECT coalesce(max(favorite_position),0)+1 FROM page_options WHERE id<>NEW.id) WHERE id=NEW.id;
END;
DROP TRIGGER page_experience_delete;
CREATE TABLE sidebar_retired(id TEXT PRIMARY KEY);
CREATE TABLE sidebar_trash(id TEXT PRIMARY KEY,kind TEXT NOT NULL,title TEXT NOT NULL,parent TEXT,position INTEGER NOT NULL,revision INTEGER NOT NULL,children TEXT NOT NULL,deleted_at INTEGER NOT NULL);
`

func (s *Store) RenamePage(ctx context.Context, req TreeRenameRequest) error {
	title := strings.TrimSpace(req.Title)
	if !local.ValidID(req.ID) || req.Revision < 1 || !validTreeTitle(title) {
		return local.Invalid()
	}
	return local.Changed(s.ExecContext(ctx, `UPDATE documents SET title=?,title_key=?,revision=revision+1,updated=? WHERE id=? AND revision=? AND deleted=0 AND NOT EXISTS(SELECT 1 FROM record_pages WHERE document_id=documents.id)`, title, strings.ToLower(title), time.Now().UnixMilli(), req.ID, req.Revision))
}

type FavoriteMoveRequest struct {
	Ref
	BeforeID string `json:"beforeId"`
	AfterID  string `json:"afterId"`
}
type ShortcutPage struct {
	Items []PageShortcut `json:"items"`
	Next  string         `json:"next"`
}
type FavoriteListRequest struct {
	After string `json:"after"`
}

func (s *Store) FavoriteList(ctx context.Context, req FavoriteListRequest) (ShortcutPage, error) {
	cursor, err := local.DecodeCursor(req.After)
	if err != nil {
		return ShortcutPage{}, err
	}
	var epoch int64
	if err := s.QueryRowContext(ctx, "SELECT revision FROM favorite_epoch").Scan(&epoch); err != nil {
		return ShortcutPage{}, err
	}
	if req.After != "" && !strings.HasPrefix(cursor.Key, fmt.Sprintf("%020d:", epoch)) {
		return ShortcutPage{}, local.Unavailable()
	}
	position, err := sidebarCursorPosition(cursor.Key, req.After != "")
	if err != nil {
		return ShortcutPage{}, err
	}
	rows, err := s.QueryContext(ctx, `SELECT d.id,d.title,o.icon,o.revision,coalesce(r.record_id,''),printf('%020d:%020d',?,o.favorite_position) FROM page_options o JOIN documents d ON d.id=o.id LEFT JOIN record_pages r ON r.document_id=d.id WHERE d.deleted=0 AND o.favorite=1 AND (o.favorite_position,o.id)>(?,?) ORDER BY o.favorite_position,o.id LIMIT 25`, epoch, position, cursor.ID)

	if err != nil {
		return ShortcutPage{}, err
	}
	defer rows.Close()
	page := ShortcutPage{Items: []PageShortcut{}}
	var last local.Cursor
	for rows.Next() {
		var item PageShortcut
		var key string
		if err := rows.Scan(&item.ID, &item.Title, &item.Icon, &item.Revision, &item.RecordID, &key); err != nil {
			return page, err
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
func (s *Store) MoveFavorite(ctx context.Context, req FavoriteMoveRequest) error {
	if !local.ValidID(req.ID) || req.Revision < 1 || req.BeforeID != "" && req.AfterID != "" {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var revision int
		if err := tx.QueryRowContext(ctx, "SELECT revision FROM page_options WHERE id=? AND favorite=1 AND EXISTS(SELECT 1 FROM documents WHERE id=? AND deleted=0)", req.ID, req.ID).Scan(&revision); err != nil {
			return err
		}
		if revision != req.Revision {
			return local.Unavailable()
		}
		rows, err := tx.QueryContext(ctx, "SELECT o.id FROM page_options o JOIN documents d ON d.id=o.id WHERE favorite=1 AND d.deleted=0 AND o.id<>? ORDER BY favorite_position,o.id", req.ID)
		if err != nil {
			return err
		}
		ids := []string{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		at := len(ids)
		anchor := req.BeforeID
		if anchor == "" {
			anchor = req.AfterID
		}
		if anchor != "" {
			at = slices.Index(ids, anchor)
			if at < 0 {
				return local.Unavailable()
			}
			if req.AfterID != "" {
				at++
			}
		}
		ids = slices.Insert(ids, at, req.ID)
		for i, id := range ids {
			if _, err := tx.ExecContext(ctx, "UPDATE page_options SET favorite_position=?,revision=revision+1 WHERE id=? AND (favorite_position<>? OR id=?)", i+1, id, i+1, req.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

// Reorder against a stable neighbor, never an index in a partially loaded UI.
func orderTree(ctx context.Context, tx *sql.Tx, req TreeMoveRequest) error {
	if req.BeforeID != "" && req.AfterID != "" {
		return local.Invalid()
	}
	anchor := req.BeforeID
	if anchor == "" {
		anchor = req.AfterID
	}
	if anchor != "" {
		var parent string
		var revision int
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(parent,''),revision FROM page_tree WHERE id=?", anchor).Scan(&parent, &revision); err != nil {
			return err
		}
		if anchor == req.ID || parent != req.Parent || revision != req.NeighborRevision {
			return local.Unavailable()
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT id FROM page_tree WHERE parent IS ? AND id<>? ORDER BY position,id", treeParent(req.Parent), req.ID)
	if err != nil {
		return err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	at := len(ids)
	if anchor != "" {
		at = slices.Index(ids, anchor)
		if at < 0 {
			return local.Unavailable()
		}
		if req.AfterID != "" {
			at++
		}
	}
	ids = slices.Insert(ids, at, req.ID)
	if err := local.Changed(tx.ExecContext(ctx, "UPDATE page_tree SET parent=?,position=?,revision=revision+1 WHERE id=? AND revision=? AND NOT EXISTS(SELECT 1 FROM record_pages WHERE document_id=page_tree.id)", treeParent(req.Parent), at+1, req.ID, req.Revision)); err != nil {
		return err
	}
	return setTreePositions(ctx, tx, ids)
}

type trashSnapshot struct {
	Children []Ref  `json:"children"`
	BeforeID string `json:"beforeId"`
	AfterID  string `json:"afterId"`
}

type TrashRequest struct {
	Ref
	Kind string `json:"kind"`
}
type TrashEntry struct {
	Ref
	Kind  string `json:"kind"`
	Title string `json:"title"`
}
type TrashPage struct {
	Items []TrashEntry `json:"items"`
	Next  string       `json:"next"`
}

func (s *Store) TrashList(ctx context.Context, req FavoriteListRequest) (TrashPage, error) {
	c, err := local.DecodeCursor(req.After)
	if err != nil {
		return TrashPage{}, err
	}
	rows, err := s.QueryContext(ctx, "SELECT id,kind,title,revision FROM sidebar_trash WHERE id>? ORDER BY id LIMIT 25", c.ID)
	if err != nil {
		return TrashPage{}, err
	}
	defer rows.Close()
	p := TrashPage{Items: []TrashEntry{}}
	var last local.Cursor
	for rows.Next() {
		var e TrashEntry
		if err := rows.Scan(&e.ID, &e.Kind, &e.Title, &e.Revision); err != nil {
			return p, err
		}
		if len(p.Items) == pageSize {
			p.Next = last.Encode()
			break
		}
		p.Items = append(p.Items, e)
		last = local.Cursor{ID: e.ID}
	}
	return p, rows.Err()
}
func (s *Store) TrashEntry(ctx context.Context, req TrashRequest) error {
	if !local.ValidID(req.ID) || req.Revision < 1 || (req.Kind != "page" && req.Kind != "folder") {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var parent, title string
		var position, revision int
		if err := tx.QueryRowContext(ctx, `SELECT coalesce(t.parent,''),CASE WHEN t.kind='page' THEN d.title ELSE t.title END,t.position,CASE WHEN t.kind='page' THEN d.revision ELSE t.revision END FROM page_tree t LEFT JOIN documents d ON d.id=t.id WHERE t.id=? AND t.kind=? AND NOT EXISTS(SELECT 1 FROM record_pages WHERE document_id=t.id)`, req.ID, req.Kind).Scan(&parent, &title, &position, &revision); err != nil {
			return err
		}
		if revision != req.Revision {
			return local.Unavailable()
		}
		children := []Ref{}
		rows, err := tx.QueryContext(ctx, "SELECT id,revision+1 FROM page_tree WHERE parent=? ORDER BY position,id", req.ID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var r Ref
			if err := rows.Scan(&r.ID, &r.Revision); err != nil {
				rows.Close()
				return err
			}
			children = append(children, r)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		siblings, err := orderedTreeIDs(ctx, tx, parent, "")
		if err != nil {
			return err
		}
		at := slices.Index(siblings, req.ID)
		if at < 0 {
			return local.Unavailable()
		}
		snapshot := trashSnapshot{Children: children}
		if at > 0 {
			snapshot.BeforeID = siblings[at-1]
		}
		if at+1 < len(siblings) {
			snapshot.AfterID = siblings[at+1]
		}
		if req.Kind == "page" {
			if err := local.Changed(tx.ExecContext(ctx, `UPDATE documents SET deleted=1,revision=revision+1,updated=? WHERE id=? AND revision=? AND deleted=0 AND NOT EXISTS(SELECT 1 FROM page_options WHERE id=? AND locked=1)`, time.Now().UnixMilli(), req.ID, revision, req.ID)); err != nil {
				return err
			}
			if err := replaceBlocks(ctx, tx, req.ID, nil); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, "UPDATE page_tree SET parent=?,revision=revision+1 WHERE parent=?", treeParent(parent), req.ID); err != nil {
				return err
			}
			if err := local.Changed(tx.ExecContext(ctx, "DELETE FROM page_tree WHERE id=? AND revision=?", req.ID, revision)); err != nil {
				return err
			}
		}
		promoted := make([]string, 0, len(siblings)-1+len(children))
		promoted = append(promoted, siblings[:at]...)
		for _, child := range children {
			promoted = append(promoted, child.ID)
		}
		promoted = append(promoted, siblings[at+1:]...)
		if err := setTreePositions(ctx, tx, promoted); err != nil {
			return err
		}
		for i := range snapshot.Children {
			if err := tx.QueryRowContext(ctx, "SELECT revision FROM page_tree WHERE id=?", snapshot.Children[i].ID).Scan(&snapshot.Children[i].Revision); err != nil {
				return err
			}
		}
		raw, err := json.Marshal(snapshot)
		if err != nil {
			return err
		}
		position = at + 1
		if _, err := tx.ExecContext(ctx, "INSERT INTO sidebar_retired(id) VALUES(?) ON CONFLICT DO NOTHING", req.ID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO sidebar_trash(id,kind,title,parent,position,revision,children,deleted_at) VALUES(?,?,?,?,?,?,?,?)", req.ID, req.Kind, title, treeParent(parent), position, revision+1, string(raw), time.Now().UnixMilli())
		return err
	})
}
func (s *Store) RestoreTrash(ctx context.Context, ref Ref) error {
	if !local.ValidID(ref.ID) || ref.Revision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var kind, title, parent, children string
		var position int
		if err := tx.QueryRowContext(ctx, "SELECT kind,title,coalesce(parent,''),position,children FROM sidebar_trash WHERE id=? AND revision=?", ref.ID, ref.Revision).Scan(&kind, &title, &parent, &position, &children); err != nil {
			return err
		}
		if parent != "" {
			var exists bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM page_tree WHERE id=?)", parent).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				parent = ""
			}
		}
		if err := checkTreeParent(ctx, tx, ref.ID, parent, false); err != nil {
			return err
		}
		if kind == "page" {
			var raw string
			if err := tx.QueryRowContext(ctx, "SELECT content FROM documents WHERE id=? AND deleted=1 AND revision=?", ref.ID, ref.Revision).Scan(&raw); err != nil {
				return err
			}
			_, entries, err := prepareBlocks(json.RawMessage(raw), false)
			if err != nil {
				return err
			}
			if err := local.Changed(tx.ExecContext(ctx, "UPDATE documents SET deleted=0,revision=revision+1,updated=? WHERE id=? AND deleted=1 AND revision=?", time.Now().UnixMilli(), ref.ID, ref.Revision)); err != nil {
				return err
			}
			if err := replaceBlocks(ctx, tx, ref.ID, entries); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO page_tree(id,parent,kind,title,revision,position) VALUES(?,?,?,?,?,?)", ref.ID, treeParent(parent), kind, title, ref.Revision+1, position); err != nil {
			return err
		}
		// Reattach only children that have not been independently moved/changed.
		var snapshot trashSnapshot
		if err := json.Unmarshal([]byte(children), &snapshot); err != nil {
			return err
		}
		for _, child := range snapshot.Children {
			var actual string
			var revision int
			err := tx.QueryRowContext(ctx, "SELECT coalesce(parent,''),revision FROM page_tree WHERE id=?", child.ID).Scan(&actual, &revision)
			if err == sql.ErrNoRows {
				continue
			}
			if err != nil {
				return err
			}
			if actual != parent || revision != child.Revision {
				continue
			}
			if err := checkTreeParent(ctx, tx, child.ID, ref.ID, true); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE page_tree SET parent=?,revision=revision+1 WHERE id=? AND revision=?", ref.ID, child.ID, revision); err != nil {
				return err
			}
		}
		siblings, err := orderedTreeIDs(ctx, tx, parent, ref.ID)
		if err != nil {
			return err
		}
		at := min(max(position-1, 0), len(siblings))
		if before := slices.Index(siblings, snapshot.BeforeID); before >= 0 {
			at = before + 1
		} else if after := slices.Index(siblings, snapshot.AfterID); after >= 0 {
			at = after
		}
		if err := setTreePositions(ctx, tx, slices.Insert(siblings, at, ref.ID)); err != nil {
			return err
		}

		return local.Changed(tx.ExecContext(ctx, "DELETE FROM sidebar_trash WHERE id=? AND revision=?", ref.ID, ref.Revision))
	})
}
func (s *Store) PurgeTrash(ctx context.Context, ref Ref) error {
	if !local.ValidID(ref.ID) || ref.Revision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := local.Changed(tx.ExecContext(ctx, "DELETE FROM sidebar_trash WHERE id=? AND revision=?", ref.ID, ref.Revision)); err != nil {
			return err
		}
		// Keep identity tombstones and block reservations: old URIs cannot be reused.
		if _, err := tx.ExecContext(ctx, "UPDATE documents SET content='{}',title='',title_key='',revision=revision+1 WHERE id=? AND deleted=1", ref.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM page_options WHERE id=?", ref.ID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM page_recovery WHERE id=?", ref.ID)
		return err
	})
}

func treeCursorKey(epoch int64, position int64) string {
	return fmt.Sprintf("%020d:%020d", epoch, position)
}

func sidebarCursorPosition(key string, present bool) (int64, error) {
	if !present {
		return -1, nil
	}
	if len(key) != 41 || key[20] != ':' {
		return 0, local.Invalid()
	}
	n, err := strconv.ParseInt(key[21:], 10, 64)
	if err != nil || n < 0 {
		return 0, local.Invalid()
	}
	return n, nil
}

func orderedTreeIDs(ctx context.Context, tx *sql.Tx, parent, exclude string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id FROM page_tree WHERE parent IS ? AND id<>? ORDER BY position,id", treeParent(parent), exclude)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
func setTreePositions(ctx context.Context, tx *sql.Tx, ids []string) error {
	for i, id := range ids {
		if _, err := tx.ExecContext(ctx, "UPDATE page_tree SET position=?,revision=revision+1 WHERE id=? AND position<>?", i+1, id, i+1); err != nil {
			return err
		}
	}
	return nil
}

func checkSidebarID(ctx context.Context, tx *sql.Tx, id string) error {
	var retired bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sidebar_retired WHERE id=?)", id).Scan(&retired); err != nil {
		return err
	}
	if retired {
		return local.Unavailable()
	}
	return nil
}
