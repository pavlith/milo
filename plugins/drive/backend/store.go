package backend

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
	_ "modernc.org/sqlite"
)

const ID = "pavlith.drive"

const (
	MaxFileBytes = 16 * 1024 * 1024
	ChunkBytes   = 4096
	pageSize     = 24
)

const schema = `
CREATE TABLE entries (
 id TEXT PRIMARY KEY, parent TEXT REFERENCES entries(id), kind TEXT NOT NULL CHECK(kind IN('file','folder')),
 name TEXT NOT NULL, name_key TEXT NOT NULL, revision INTEGER NOT NULL,
 updated INTEGER NOT NULL, trashed INTEGER NOT NULL DEFAULT 0, current_version INTEGER NOT NULL DEFAULT 0,
 created INTEGER NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX entries_name ON entries(coalesce(parent,''),name_key) WHERE trashed=0;
CREATE INDEX entries_parent ON entries(parent,name_key,id);
CREATE TABLE versions (
 entry TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE, version INTEGER NOT NULL,
 size INTEGER NOT NULL, mime TEXT NOT NULL, created INTEGER NOT NULL, PRIMARY KEY(entry,version)
);
CREATE TABLE contents (
 entry TEXT NOT NULL, version INTEGER NOT NULL, offset INTEGER NOT NULL, bytes BLOB NOT NULL,
 PRIMARY KEY(entry,version,offset), FOREIGN KEY(entry,version) REFERENCES versions(entry,version) ON DELETE CASCADE
);
CREATE TABLE uploads (
 id TEXT PRIMARY KEY, entry TEXT NOT NULL, parent TEXT, name TEXT NOT NULL, mime TEXT NOT NULL,
 size INTEGER NOT NULL, received INTEGER NOT NULL DEFAULT 0, revision INTEGER NOT NULL,
 started INTEGER NOT NULL
);
CREATE TABLE pending_chunks (
 upload TEXT NOT NULL REFERENCES uploads(id) ON DELETE CASCADE,
 offset INTEGER NOT NULL, bytes BLOB NOT NULL, PRIMARY KEY(upload,offset)
);
CREATE TRIGGER entries_created AFTER INSERT ON entries WHEN NEW.created=0
BEGIN UPDATE entries SET created=NEW.updated WHERE id=NEW.id; END;
CREATE TABLE desktop_preferences (id INTEGER PRIMARY KEY CHECK(id=1), value TEXT NOT NULL);
CREATE TABLE cloud_paths (id TEXT PRIMARY KEY, account TEXT NOT NULL, path TEXT NOT NULL, remote_id TEXT NOT NULL DEFAULT '');
CREATE UNIQUE INDEX cloud_paths_account_path ON cloud_paths(account,path);
CREATE UNIQUE INDEX cloud_paths_remote_id ON cloud_paths(account,remote_id) WHERE remote_id<>'';
`

type Store struct {
	*sql.DB
	desktop *desktopDrive
}

func Open(ctx context.Context, dir string) (*Store, error) {
	db, err := local.OpenSQLite(ctx, dir, "drive.sqlite", schema+indexChangesSchema)
	if err != nil {
		return nil, err
	}
	return &Store{DB: db}, nil
}

type Entry struct {
	ID        string `json:"id"`
	Parent    string `json:"parent"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Revision  int    `json:"revision"`
	Updated   int64  `json:"updated"`
	Trashed   bool   `json:"trashed"`
	Version   int    `json:"version"`
	Size      int    `json:"size"`
	MIME      string `json:"mime"`
	Created   int64  `json:"created,omitempty"`
	Path      string `json:"path,omitempty"`
	PublicURL string `json:"publicURL,omitempty"`
}

type PathItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Directory struct {
	Items []Entry    `json:"items"`
	Path  []PathItem `json:"path"`
	Next  string     `json:"next"`
}

type ListRequest struct {
	Parent  string `json:"parent"`
	Search  string `json:"search"`
	After   string `json:"after"`
	Trash   bool   `json:"trash,omitempty"`
	Global  bool   `json:"global,omitempty"`
	Desktop bool
	Sort    string
	Folders bool
	Mixed   bool
	fileFilter string // internal reference search only
}

const live = `WITH RECURSIVE live(id) AS (
 SELECT id FROM entries WHERE parent IS NULL AND trashed=0
 UNION ALL SELECT e.id FROM entries e JOIN live ON e.parent=live.id WHERE e.trashed=0
)`

// Known entries need only an ancestor walk. A whole-tree traversal is
// reserved for discovery across folders.
const ancestry = `WITH RECURSIVE ancestors(parent,trashed) AS (
 SELECT parent,trashed FROM entries WHERE id=?
 UNION ALL SELECT e.parent,e.trashed FROM entries e JOIN ancestors a ON e.id=a.parent
)`

const visibleEntry = `EXISTS(SELECT 1 FROM ancestors WHERE parent IS NULL)
 AND NOT EXISTS(SELECT 1 FROM ancestors WHERE trashed=1)`

const entryCols = `e.id,coalesce(e.parent,''),e.kind,e.name,e.revision,e.updated,e.trashed,e.current_version,
 coalesce(v.size,0),coalesce(v.mime,''),e.created`
const entryJoin = ` FROM entries e LEFT JOIN versions v ON v.entry=e.id AND v.version=e.current_version `

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type scanner interface{ Scan(...any) error }

func scanEntry(row scanner, entry *Entry, extra ...any) error {
	return row.Scan(append([]any{&entry.ID, &entry.Parent, &entry.Kind, &entry.Name, &entry.Revision, &entry.Updated,
		&entry.Trashed, &entry.Version, &entry.Size, &entry.MIME, &entry.Created}, extra...)...)
}

func exists(ctx context.Context, db queryer, query string, args ...any) error {
	var marker int
	err := db.QueryRowContext(ctx, query, args...).Scan(&marker)
	if errors.Is(err, sql.ErrNoRows) {
		return local.Unavailable()
	}
	return err
}

func checkParent(ctx context.Context, db queryer, parent string) error {
	if parent == "" {
		return nil
	}
	if !local.ValidID(parent) {
		return local.Invalid()
	}
	return exists(ctx, db, ancestry+" SELECT 1 FROM entries WHERE id=? AND kind='folder' AND "+visibleEntry, parent, parent)
}

func entryByID(ctx context.Context, db queryer, id string) (Entry, error) {
	var entry Entry
	if !local.ValidID(id) {
		return entry, local.Invalid()
	}
	err := scanEntry(db.QueryRowContext(ctx, ancestry+" SELECT "+entryCols+entryJoin+" WHERE e.id=? AND "+visibleEntry, id, id), &entry)
	if errors.Is(err, sql.ErrNoRows) {
		err = local.Unavailable()
	}
	return entry, err
}

func (s *Store) Get(ctx context.Context, id string) (Entry, error) {
	return entryByID(ctx, s.DB, id)
}

func (s *Store) List(ctx context.Context, input ListRequest) (Directory, error) {
	result := Directory{Items: []Entry{}, Path: []PathItem{}}
	if !local.TextOK(input.Search, 192) {
		return result, local.Invalid()
	}
	var offset int
	var cursor local.Cursor
	var err error
	if input.Desktop {
		offset, err = pageOffset(input.After)
	} else {
		cursor, err = local.DecodeCursor(input.After)
	}
	if err != nil {
		return result, err
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	if !input.Trash {
		if err := checkParent(ctx, tx, input.Parent); err != nil {
			return result, err
		}
		if input.Parent != "" {
			result.Path, err = folderPath(ctx, tx, input.Parent)
			if err != nil {
				return result, err
			}
		}
	}
	var prefix string
	var conditions []string
	var args []any
	switch {
	case input.Trash:
		conditions = []string{"e.trashed=1"}
	case input.Global:
		prefix = live
		conditions = []string{"e.id IN live"}
	default:
		conditions = []string{"e.trashed=0", "e.parent IS nullif(?,'')"}
		args = append(args, input.Parent)
	}

	for _, term := range strings.Fields(strings.ToLower(input.Search)) {
		conditions = append(conditions, "instr(e.name_key,?)>0")
		args = append(args, term)
	}
	// The type prefix puts folders before files while keeping both branches
	// addressable through the same keyset cursor.
	key := "CASE e.kind WHEN 'folder' THEN '0' ELSE '1' END || e.name_key"
	if input.Folders {
		conditions = append(conditions, "e.kind='folder'")
	}
	if input.fileFilter != "" {
		conditions = append(conditions, "e.kind='file'")
		if input.fileFilter == "image" {
			conditions = append(conditions, "lower(trim(substr(v.mime,1,instr(v.mime||';',';')-1))) IN ('image/png','image/jpeg','image/gif','image/webp','image/bmp')",
				"v.size>0", "v.size<=?")
			args = append(args, protocol.MaxResourceMediaBytes)
		}
	}
	order := key + ",e.id"
	if input.Desktop {
		order, err = localSort(input.Sort, input.Mixed)
		if err != nil {
			return result, err
		}
	}
	if cursor.ID != "" {
		conditions = append(conditions, "("+key+",e.id)>(?,?)")
		args = append(args, cursor.Key, cursor.ID)
	}
	rows, err := tx.QueryContext(ctx, prefix+" SELECT "+entryCols+","+key+entryJoin+" WHERE "+
		strings.Join(conditions, " AND ")+" ORDER BY "+order+" LIMIT ? OFFSET ?", append(args, pageSize+1, offset)...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(result.Items) == pageSize {
			if input.Desktop {
				result.Next = strconv.Itoa(offset + pageSize)
			} else {
				result.Next = cursor.Encode()
			}
			break
		}
		var item Entry
		if err := scanEntry(rows, &item, &cursor.Key); err != nil {
			return result, err
		}
		cursor.ID = item.ID
		result.Items = append(result.Items, item)
	}
	return result, rows.Err()
}

func folderPath(ctx context.Context, db queryer, parent string) ([]PathItem, error) {
	rows, err := db.QueryContext(ctx, `WITH RECURSIVE path(id,parent,name,depth) AS (
 SELECT id,parent,name,0 FROM entries WHERE id=?
 UNION ALL SELECT e.id,e.parent,e.name,path.depth+1 FROM entries e JOIN path ON path.parent=e.id
 ) SELECT id,name FROM path ORDER BY depth DESC`, parent)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PathItem{}
	for rows.Next() {
		var item PathItem
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type Ref struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
}

type Location struct {
	Ref
	Parent string `json:"parent"`
	Name   string `json:"name"`
}

func nameOK(name string) bool {
	return name != "" && name != "." && name != ".." && local.TextOK(name, 240) &&
		!strings.ContainsAny(name, "/\\:") && strings.IndexFunc(name, unicode.IsControl) < 0
}

func (s *Store) Folder(ctx context.Context, input Location) error {
	input.Name = strings.TrimSpace(input.Name)
	if !local.ValidID(input.ID) || input.Revision != 0 || !nameOK(input.Name) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := checkParent(ctx, tx, input.Parent); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, `INSERT INTO entries(id,parent,kind,name,name_key,revision,updated)
 VALUES(?,nullif(?,''),'folder',?,?,1,?) ON CONFLICT DO NOTHING`, input.ID, input.Parent, input.Name,
			strings.ToLower(input.Name), time.Now().UnixMilli()))
	})
}

func (s *Store) Move(ctx context.Context, input Location) error {
	input.Name = strings.TrimSpace(input.Name)
	if !local.ValidID(input.ID) || input.Revision < 1 || !nameOK(input.Name) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := checkParent(ctx, tx, input.Parent); err != nil {
			return err
		}
		if err := exists(ctx, tx, ancestry+" SELECT 1 WHERE "+visibleEntry, input.ID); err != nil {
			return err
		}
		cycle := `WITH RECURSIVE chain(id,parent) AS (
 SELECT id,parent FROM entries WHERE id=?
 UNION ALL SELECT e.id,e.parent FROM entries e JOIN chain ON e.id=chain.parent
 ) SELECT EXISTS(SELECT 1 FROM chain WHERE id=?)`
		var blocked bool
		if err := tx.QueryRowContext(ctx, cycle, input.Parent, input.ID).Scan(&blocked); err != nil {
			return err
		}
		if blocked {
			return local.Invalid()
		}
		return local.Changed(tx.ExecContext(ctx, `UPDATE OR IGNORE entries SET parent=nullif(?,''),name=?,name_key=?,revision=revision+1,updated=?
 WHERE id=? AND revision=?`, input.Parent, input.Name, strings.ToLower(input.Name), time.Now().UnixMilli(), input.ID, input.Revision))
	})
}

type TrashRequest struct {
	Ref
	Restore bool `json:"restore"`
}

func (s *Store) Trash(ctx context.Context, input TrashRequest) error {
	if !local.ValidID(input.ID) || input.Revision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var parent string
		var trashed bool
		err := tx.QueryRowContext(ctx, "SELECT coalesce(parent,''),trashed FROM entries WHERE id=? AND revision=?", input.ID, input.Revision).Scan(&parent, &trashed)
		if errors.Is(err, sql.ErrNoRows) {
			return local.Unavailable()
		}
		if err != nil {
			return err
		}
		if trashed != input.Restore {
			return local.Unavailable()
		}
		if err := checkParent(ctx, tx, parent); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, `UPDATE OR IGNORE entries SET trashed=?,revision=revision+1,updated=? WHERE id=?`,
			!input.Restore, time.Now().UnixMilli(), input.ID))
	})
}

type ReadRequest struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Offset  int    `json:"offset"`
}

type Block struct {
	Data string `json:"data"`
	Next int    `json:"next"`
}

func (s *Store) Read(ctx context.Context, input ReadRequest) (Block, error) {
	result := Block{}
	if !local.ValidID(input.ID) || input.Version < 1 || input.Offset < 0 || input.Offset%ChunkBytes != 0 || input.Offset > MaxFileBytes {
		return result, local.Invalid()
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var size int
	err = tx.QueryRowContext(ctx, ancestry+" SELECT size FROM versions WHERE entry=? AND version=? AND "+visibleEntry,
		input.ID, input.ID, input.Version).Scan(&size)
	if errors.Is(err, sql.ErrNoRows) {
		return result, local.Unavailable()
	}
	if err != nil {
		return result, err
	}
	if input.Offset > size {
		return result, local.Invalid()
	}
	rows, err := tx.QueryContext(ctx, `SELECT bytes FROM contents WHERE entry=? AND version=? AND offset>=? ORDER BY offset LIMIT 10`,
		input.ID, input.Version, input.Offset)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	var bytes []byte
	for rows.Next() {
		var block []byte
		if err := rows.Scan(&block); err != nil {
			return result, err
		}
		bytes = append(bytes, block...)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	if len(bytes) != min(size-input.Offset, 10*ChunkBytes) {
		return result, local.Unavailable()
	}
	return Block{Data: base64.StdEncoding.EncodeToString(bytes), Next: input.Offset + len(bytes)}, nil
}
