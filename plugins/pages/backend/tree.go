package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
)

// Hierarchy is independent of page content and its optimistic revision.
// Existing pages become root entries. Deleting a page promotes its children
// to the same parent rather than silently deleting their content.
const treeSchema = `
CREATE TABLE page_tree (
 id TEXT PRIMARY KEY NOT NULL,
 parent TEXT REFERENCES page_tree(id),
 kind TEXT NOT NULL CHECK(kind IN ('page','folder')),
 title TEXT NOT NULL DEFAULT '',
 revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>0),
 CHECK(parent IS NULL OR parent<>id)
);
CREATE INDEX page_tree_parent ON page_tree(parent,id);
INSERT INTO page_tree(id,kind) SELECT id,'page' FROM documents WHERE deleted=0;
CREATE TRIGGER page_tree_document_insert AFTER INSERT ON documents WHEN NEW.deleted=0
 BEGIN INSERT INTO page_tree(id,kind) VALUES(NEW.id,'page'); END;
CREATE TRIGGER page_tree_document_delete AFTER UPDATE OF deleted ON documents
 WHEN OLD.deleted=0 AND NEW.deleted=1
 BEGIN
  UPDATE page_tree SET parent=(SELECT parent FROM page_tree WHERE id=NEW.id),revision=revision+1 WHERE parent=NEW.id;
  DELETE FROM page_tree WHERE id=NEW.id AND kind='page';
 END;
`

const maxTreeDepth = 32

type TreeEntry struct {
	ID               string `json:"id"`
	Parent           string `json:"parent"`
	Kind             string `json:"kind"`
	Title            string `json:"title"`
	Revision         int    `json:"revision"`
	HasChildren      bool   `json:"hasChildren"`
	Icon             string `json:"icon"`
	DocumentRevision int    `json:"documentRevision"`
	Favorite         bool   `json:"favorite"`
	Locked           bool   `json:"locked"`
}

type TreeListRequest struct {
	Parent string `json:"parent"`
	After  string `json:"after"`
}

type TreePage struct {
	Items []TreeEntry `json:"items"`
	Next  string      `json:"next"`
}

type TreeCreateRequest struct {
	ID     string `json:"id"`
	Parent string `json:"parent"`
	Kind   string `json:"kind"`
	Title  string `json:"title"`
}

type TreeRenameRequest struct {
	Ref
	Title string `json:"title"`
}

type TreeMoveRequest struct {
	Ref
	Parent           string `json:"parent"`
	BeforeID         string `json:"beforeId"`
	AfterID          string `json:"afterId"`
	NeighborRevision int    `json:"neighborRevision"`
}

func validTreeTitle(title string) bool {
	return title != "" && local.TextOK(title, 220) && !strings.ContainsFunc(title, unicode.IsControl)
}

func treeParent(parent string) any {
	if parent == "" {
		return nil
	}
	return parent
}

// Validate ancestry inside the same transaction as the mutation, including
// the moving subtree height. A page may be a parent just like a folder.
func checkTreeParent(ctx context.Context, tx *sql.Tx, id, parent string, subtree bool) error {
	depth := 0
	for p := parent; p != ""; {
		if p == id || !local.ValidID(p) || depth >= maxTreeDepth {
			return local.Invalid()
		}
		var next string
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(parent,'') FROM page_tree WHERE id=? AND NOT EXISTS(SELECT 1 FROM record_pages WHERE document_id=page_tree.id)", p).Scan(&next); err != nil {
			return err
		}
		p = next
		depth++
	}
	if subtree {
		var height int
		if err := tx.QueryRowContext(ctx, `WITH RECURSIVE children(id,depth) AS (
 SELECT id,0 FROM page_tree WHERE id=?
 UNION ALL SELECT t.id,c.depth+1 FROM page_tree t JOIN children c ON t.parent=c.id WHERE c.depth<=?
 ) SELECT coalesce(max(depth),0) FROM children`, id, maxTreeDepth).Scan(&height); err != nil {
			return err
		}
		if depth+height > maxTreeDepth {
			return local.Invalid()
		}
	}
	return nil
}

func (s *Store) CreateTreeEntry(ctx context.Context, req TreeCreateRequest) error {
	title := strings.TrimSpace(req.Title)
	if !local.ValidID(req.ID) || !validTreeTitle(title) || (req.Kind != "page" && req.Kind != "folder") {
		return local.Invalid()
	}
	if req.Kind == "page" {
		body, blocks, err := prepareBlocks(json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph"}]}}`), true)
		if err != nil {
			return err
		}
		return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
			if err := checkSidebarID(ctx, tx, req.ID); err != nil {
				return err
			}
			if err := checkTreeParent(ctx, tx, req.ID, req.Parent, false); err != nil {
				return err
			}
			if err := insertDocument(ctx, tx, req.ID, title, body); err != nil {
				return err
			}
			if err := replaceBlocks(ctx, tx, req.ID, blocks); err != nil {
				return err
			}
			return local.Changed(tx.ExecContext(ctx, "UPDATE page_tree SET parent=?,position=coalesce((SELECT max(position)+1 FROM page_tree WHERE parent IS ? AND id<>?),1) WHERE id=?", treeParent(req.Parent), treeParent(req.Parent), req.ID, req.ID))
		})
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := checkTreeParent(ctx, tx, req.ID, req.Parent, false); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, `INSERT INTO page_tree(id,parent,kind,title)
 SELECT ?,?,'folder',? WHERE NOT EXISTS(SELECT 1 FROM documents WHERE id=?) AND NOT EXISTS(SELECT 1 FROM sidebar_retired WHERE id=?)
 ON CONFLICT(id) DO NOTHING`, req.ID, treeParent(req.Parent), title, req.ID, req.ID))
	})
}

func (s *Store) RenameFolder(ctx context.Context, req TreeRenameRequest) error {
	title := strings.TrimSpace(req.Title)
	if !local.ValidID(req.ID) || req.Revision < 1 || !validTreeTitle(title) {
		return local.Invalid()
	}
	return local.Changed(s.ExecContext(ctx, "UPDATE page_tree SET title=?,revision=revision+1 WHERE id=? AND kind='folder' AND revision=?", title, req.ID, req.Revision))
}

func (s *Store) MoveTreeEntry(ctx context.Context, req TreeMoveRequest) error {
	if !local.ValidID(req.ID) || req.Revision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := checkTreeParent(ctx, tx, req.ID, req.Parent, true); err != nil {
			return err
		}
		return orderTree(ctx, tx, req)
	})
}

func (s *Store) ListTree(ctx context.Context, req TreeListRequest) (TreePage, error) {
	if req.Parent != "" && !local.ValidID(req.Parent) {
		return TreePage{}, local.Invalid()
	}
	cursor, err := local.DecodeCursor(req.After)
	if err != nil {
		return TreePage{}, err
	}
	var epoch int64
	if err := s.QueryRowContext(ctx, "SELECT revision FROM sidebar_epoch").Scan(&epoch); err != nil {
		return TreePage{}, err
	}
	if req.After != "" && !strings.HasPrefix(cursor.Key, fmt.Sprintf("%020d:", epoch)) {
		return TreePage{}, local.Unavailable()
	}
	position, err := sidebarCursorPosition(cursor.Key, req.After != "")
	if err != nil {
		return TreePage{}, err
	}
	rows, err := s.QueryContext(ctx, `WITH entries AS (
 SELECT t.id,coalesce(t.parent,'') parent,t.kind,CASE WHEN t.kind='folder' THEN t.title ELSE d.title END title,
 t.revision,EXISTS(SELECT 1 FROM page_tree child WHERE child.parent=t.id) children,coalesce(o.icon,'') icon,
 printf('%020d:%020d',?,t.position) sort_key,coalesce(d.revision,0) document_revision,coalesce(o.favorite,0) favorite,coalesce(o.locked,0) locked,t.position position
 FROM page_tree t LEFT JOIN documents d ON d.id=t.id AND t.kind='page' LEFT JOIN page_options o ON o.id=d.id
 WHERE t.parent IS ? AND NOT EXISTS(SELECT 1 FROM record_pages p WHERE p.document_id=t.id))
 SELECT id,parent,kind,title,revision,children,icon,sort_key,document_revision,favorite,locked FROM entries
 WHERE (position,id)>(?,?) ORDER BY position,id LIMIT `+strconv.Itoa(pageSize+1), epoch, treeParent(req.Parent), position, cursor.ID)
	if err != nil {
		return TreePage{}, err
	}
	defer rows.Close()
	page := TreePage{Items: []TreeEntry{}}
	var last local.Cursor
	for rows.Next() {
		var item TreeEntry
		var key string
		if err := rows.Scan(&item.ID, &item.Parent, &item.Kind, &item.Title, &item.Revision, &item.HasChildren, &item.Icon, &key, &item.DocumentRevision, &item.Favorite, &item.Locked); err != nil {
			return TreePage{}, err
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

func (s *Store) TreePath(ctx context.Context, req documentID) ([]string, error) {
	if !local.ValidID(req.ID) {
		return nil, local.Invalid()
	}
	rows, err := s.QueryContext(ctx, `WITH RECURSIVE ancestors(id,parent,depth) AS (
 SELECT id,parent,0 FROM page_tree WHERE id=?
 UNION ALL SELECT t.id,t.parent,a.depth+1 FROM page_tree t JOIN ancestors a ON t.id=a.parent WHERE a.depth<?
 ) SELECT id FROM ancestors ORDER BY depth DESC`, req.ID, maxTreeDepth)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	path := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		path = append(path, id)
	}
	return path, rows.Err()
}
