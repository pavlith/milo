package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
	_ "modernc.org/sqlite"
)

const ID = "pavlith.document"
const pageSize = 24

const schema = `
CREATE TABLE documents (
 id TEXT PRIMARY KEY NOT NULL,
 title TEXT NOT NULL,
 title_key TEXT NOT NULL,
 content TEXT NOT NULL CHECK(json_valid(content)),
 revision INTEGER NOT NULL CHECK(revision > 0),
 created INTEGER NOT NULL,
 updated INTEGER NOT NULL,
 deleted INTEGER NOT NULL DEFAULT 0 CHECK(deleted IN (0,1)),
 blocks_indexed INTEGER NOT NULL DEFAULT 0 CHECK(blocks_indexed IN (0,1))
);
CREATE INDEX documents_title ON documents(deleted,title_key,id);
`

type Store struct {
	*sql.DB
	mu     sync.Mutex
	drafts map[string]*draft
	closed bool
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	clear(s.drafts)
	return s.DB.Close()
}

func Open(ctx context.Context, dir string) (*Store, error) {
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", schema+blockSchema+collectionSchema+recordSchema+collectionViewSchema+collectionLinkSchema+collectionRollupSchema+indexChangesSchema, treeSchema, blockKindSchema, pageExperienceSchema, recordPageSchema, recordKnowledgeSchema, templateSchema, recordProjectionSchema, canonicalRecordIndexSchema)
	if err != nil {
		return nil, err
	}
	var missingBlocks bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM documents WHERE deleted=0 AND blocks_indexed=0)").Scan(&missingBlocks); err != nil {
		_ = db.Close()
		return nil, err
	}
	if missingBlocks {
		_ = db.Close()
		return nil, &protocol.Error{Code: protocol.Incompatible, Message: "unsupported document profile with unindexed blocks"}
	}
	return &Store{DB: db, drafts: make(map[string]*draft)}, nil
}

type Ref struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
}

type Summary struct {
	Ref
	Title   string `json:"title"`
	Created int64  `json:"created"`
	Updated int64  `json:"updated"`
}

type Document struct {
	Summary
	Content json.RawMessage `json:"content"`
}

type SaveRequest struct {
	Ref
	Title   string          `json:"title"`
	Content json.RawMessage `json:"content"`
}

const columns = "id,revision,title,created,updated"

// Record bodies belong to the record projection and are omitted from page discovery.
const standaloneDocument = "NOT EXISTS (SELECT 1 FROM record_pages WHERE document_id=documents.id)"

func summaryArgs(s *Summary) []any {
	return []any{&s.ID, &s.Revision, &s.Title, &s.Created, &s.Updated}
}

func (s *Store) Get(ctx context.Context, id string) (*Document, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var d Document
	var content string
	err := s.QueryRowContext(ctx, "SELECT "+columns+",content FROM documents WHERE id=? AND deleted=0", id).
		Scan(append(summaryArgs(&d.Summary), &content)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.Content = json.RawMessage(content)
	return &d, nil
}

// Metadata deliberately avoids reading the document body.
func (s *Store) Metadata(ctx context.Context, id string) (*Summary, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var item Summary
	err := s.QueryRowContext(ctx, "SELECT "+columns+" FROM documents WHERE id=? AND deleted=0", id).Scan(summaryArgs(&item)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func validSaveHeader(ref Ref, title string) bool {
	return local.ValidID(ref.ID) && ref.Revision >= 0 && title != "" &&
		local.TextOK(title, 220) && !strings.ContainsFunc(title, unicode.IsControl)
}

func insertDocument(ctx context.Context, tx *sql.Tx, id, title string, body json.RawMessage) error {
	now := time.Now().UnixMilli()
	return local.Changed(tx.ExecContext(ctx, `INSERT INTO documents(id,title,title_key,content,revision,created,updated,blocks_indexed)
 VALUES(?,?,?,?,1,?,?,1) ON CONFLICT(id) DO NOTHING`, id, title, strings.ToLower(title), string(body), now, now))
}

// Save is an atomic compare-and-swap. Revision zero means create only;
// existing IDs (including deleted ones) can never be reused.
func (s *Store) Save(ctx context.Context, request SaveRequest) error {
	title := strings.TrimSpace(request.Title)
	if !validSaveHeader(request.Ref, title) {
		return local.Invalid()
	}
	body, entries, err := prepareBlocks(request.Content, true)
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var err error
		if request.Revision == 0 {
			err = insertDocument(ctx, tx, request.ID, title, body)
		} else {
			err = local.Changed(tx.ExecContext(ctx, `UPDATE documents SET title=?,title_key=?,content=?,revision=revision+1,updated=?,blocks_indexed=1
 WHERE id=? AND revision=? AND deleted=0`, title, strings.ToLower(title), string(body), now, request.ID, request.Revision))
		}
		if err != nil {
			return err
		}
		if request.Revision > 0 {
			if err := syncRecordPageTitle(ctx, tx, request.ID, title, now); err != nil {
				return err
			}
		}
		return replaceBlocks(ctx, tx, request.ID, entries)
	})
}

// Delete retains a small identity tombstone but removes the body and title
// from active storage. This is not a secure physical erasure guarantee.
func (s *Store) Delete(ctx context.Context, ref Ref) error {
	if !local.ValidID(ref.ID) || ref.Revision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := local.Changed(tx.ExecContext(ctx, `UPDATE documents SET deleted=1,title='',title_key='',content='{}',
 revision=revision+1,updated=?,blocks_indexed=1 WHERE id=? AND revision=? AND deleted=0`, time.Now().UnixMilli(), ref.ID, ref.Revision)); err != nil {
			return err
		}
		return replaceBlocks(ctx, tx, ref.ID, nil)
	})
}

type ListRequest struct {
	Search string `json:"search"`
	After  string `json:"after"`
}

type Page struct {
	Items []Summary `json:"items"`
	Next  string    `json:"next"`
}

// List returns bounded metadata-only pages ordered by title and ID.
func (s *Store) List(ctx context.Context, req ListRequest) (Page, error) {
	return s.listPages(ctx, req, false)
}

func (s *Store) listPages(ctx context.Context, req ListRequest, standaloneOnly bool) (Page, error) {
	if !local.TextOK(req.Search, 192) {
		return Page{}, local.Invalid()
	}
	cursor, err := local.DecodeCursor(req.After)
	if err != nil {
		return Page{}, err
	}
	where := " WHERE deleted=0"
	if standaloneOnly {
		where += " AND " + standaloneDocument
	}
	rows, err := s.QueryContext(ctx, "SELECT "+columns+`,title_key FROM documents`+where+`
 AND instr(title_key,?)>0 AND (title_key>? OR (title_key=? AND id>?))
 ORDER BY title_key,id LIMIT `+strconv.Itoa(pageSize+1), strings.ToLower(strings.TrimSpace(req.Search)), cursor.Key, cursor.Key, cursor.ID)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()
	page := Page{Items: []Summary{}}
	var last local.Cursor
	for rows.Next() {
		var item Summary
		var key string
		if err := rows.Scan(append(summaryArgs(&item), &key)...); err != nil {
			return Page{}, err
		}
		if len(page.Items) == pageSize {
			page.Next = last.Encode()
			break
		}
		page.Items = append(page.Items, item)
		last = local.Cursor{Key: key, ID: item.ID}
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	return page, nil
}
