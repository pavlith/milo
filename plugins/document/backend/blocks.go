package backend

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/pavlith/milo/sdk/go/local"
)

// The JSON body remains authoritative. This catalog is a transactional
// projection of addressable nodes, not a second editable body store.
const blockSchema = `
ALTER TABLE documents ADD COLUMN blocks_indexed INTEGER NOT NULL DEFAULT 0 CHECK(blocks_indexed IN (0,1));
CREATE TABLE document_blocks (
 id TEXT PRIMARY KEY NOT NULL,
 document_id TEXT NOT NULL REFERENCES documents(id),
 kind TEXT NOT NULL CHECK(kind IN ('paragraph','heading','codeBlock')),
 position INTEGER NOT NULL CHECK(position >= 0),
 active INTEGER NOT NULL CHECK(active IN (0,1))
);
CREATE INDEX document_blocks_owner ON document_blocks(document_id,active,position);
`

// Migration 8 widens the original CHECK constraint. Temporarily detach
// record bindings inside the migration transaction, then restore them
// against the new table. Foreign keys remain enabled throughout; no
// document or record revision, title, timestamp or tombstone is rewritten.
const embeddedBlockSchema = `
CREATE TABLE document_blocks_next (
 id TEXT PRIMARY KEY NOT NULL,
 document_id TEXT NOT NULL REFERENCES documents(id),
 kind TEXT NOT NULL CHECK(kind IN ('paragraph','heading','codeBlock','collectionEmbed')),
 position INTEGER NOT NULL CHECK(position >= 0),
 active INTEGER NOT NULL CHECK(active IN (0,1))
);
INSERT INTO document_blocks_next(id,document_id,kind,position,active)
 SELECT id,document_id,kind,position,active FROM document_blocks;
CREATE TEMP TABLE block_bindings_backup AS SELECT id,block_id FROM collection_records WHERE block_id IS NOT NULL;
UPDATE collection_records SET block_id=NULL WHERE block_id IS NOT NULL;
DROP TABLE document_blocks;
ALTER TABLE document_blocks_next RENAME TO document_blocks;
CREATE INDEX document_blocks_owner ON document_blocks(document_id,active,position);
UPDATE collection_records SET block_id=(SELECT block_id FROM block_bindings_backup WHERE id=collection_records.id)
 WHERE id IN (SELECT id FROM block_bindings_backup);
DROP TABLE block_bindings_backup;
`

// Migration 9 adds a lookup projection, not another editable source.
// References deliberately allow missing/deleted targets.
const embedLocationSchema = `
ALTER TABLE document_blocks ADD COLUMN collection_id TEXT NOT NULL DEFAULT '';
ALTER TABLE document_blocks ADD COLUMN view_id TEXT NOT NULL DEFAULT '';
CREATE INDEX document_blocks_collection ON document_blocks(collection_id,id)
 WHERE active=1 AND kind='collectionEmbed';
UPDATE documents SET blocks_indexed=0 WHERE deleted=0;
`

type blockEntry struct {
	id, kind string
	position int
	collectionID, viewID string
}

func addressableBlock(kind string) bool {
	return kind == "paragraph" || kind == "heading" || kind == "codeBlock" || kind == "collectionEmbed"
}

// Walk only actual editor nodes, never arbitrary extension attributes.
func collectBlocks(envelope map[string]any, allocate bool) ([]blockEntry, bool, error) {
	var entries []blockEntry
	reserved := map[string]bool{}
	changed := false
	var walk func(map[string]any, func(map[string]any) error) error
	walk = func(node map[string]any, visit func(map[string]any) error) error {
		if err := visit(node); err != nil {
			return err
		}
		children, _ := node["content"].([]any)
		for _, child := range children {
			if err := walk(child.(map[string]any), visit); err != nil {
				return err
			}
		}
		return nil
	}
	root := envelope["content"].(map[string]any)
	if err := walk(root, func(node map[string]any) error {
		attrs, _ := attributes(node)
		if id, ok := attrs["blockId"].(string); ok {
			reserved[id] = true
		}
		return nil
	}); err != nil {
		return nil, false, err
	}
	position := 0
	err := walk(root, func(node map[string]any) error {
		kind := node["type"].(string)
		if !addressableBlock(kind) {
			return nil
		}
		defer func() { position++ }()
		attrs, _ := attributes(node)
		id, _ := attrs["blockId"].(string)
		if id == "" && allocate {
			var random [16]byte
			if _, err := rand.Read(random[:]); err != nil {
				return err
			}
			id = hex.EncodeToString(random[:])
			if reserved[id] {
				return local.Unavailable()
			}
			reserved[id] = true
			if attrs == nil {
				attrs = map[string]any{}
				node["attrs"] = attrs
			}
			attrs["blockId"] = id
			changed = true
		}
		if id != "" {
			entry := blockEntry{id: id, kind: kind, position: position}
			if kind == "collectionEmbed" {
				entry.collectionID, _ = attrs["collectionId"].(string)
				entry.viewID, _ = attrs["viewId"].(string)
			}
			entries = append(entries, entry)
		}
		return nil
	})
	return entries, changed, err
}

func prepareBlocks(raw json.RawMessage, allocate bool) (json.RawMessage, []blockEntry, error) {
	envelope, err := validatedContent(raw)
	if err != nil {
		return nil, nil, err
	}
	entries, changed, err := collectBlocks(envelope, allocate)
	if err != nil {
		return nil, nil, err
	}
	if changed {
		raw, err = json.Marshal(envelope)
		if err != nil {
			return nil, nil, err
		}
		// Adding identities also counts toward size/depth/value limits.
		if err := ValidateContent(raw); err != nil {
			return nil, nil, err
		}
	}
	return raw, entries, nil
}

// IDs never move between documents. Removed IDs remain reserved to the
// original document; an explicit undo restoring the same ID there can
// reactivate it. This is not a cross-document move/alias protocol.
func replaceBlocks(ctx context.Context, tx *sql.Tx, document string, entries []blockEntry) error {
	if _, err := tx.ExecContext(ctx, "UPDATE document_blocks SET active=0,collection_id='',view_id='' WHERE document_id=? AND active=1", document); err != nil {
		return err
	}
	for _, entry := range entries {
		if err := local.Changed(tx.ExecContext(ctx, `INSERT INTO document_blocks(id,document_id,kind,position,active,collection_id,view_id)
 VALUES(?,?,?,?,1,?,?) ON CONFLICT(id) DO UPDATE SET kind=excluded.kind,position=excluded.position,active=1,collection_id=excluded.collection_id,view_id=excluded.view_id
 WHERE document_blocks.document_id=excluded.document_id`, entry.id, document, entry.kind, entry.position, entry.collectionID, entry.viewID)); err != nil {
			return err
		}
	}
	return nil
}

// Resume-safe backfill indexes only IDs already present in legacy bodies.
// Do not modify those bodies, revisions or timestamps during activation.
func (s *Store) backfillBlocks(ctx context.Context) error {
	for {
		var done bool
		err := local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
			var id, content string
			err := tx.QueryRowContext(ctx, "SELECT id,content FROM documents WHERE deleted=0 AND blocks_indexed=0 ORDER BY id LIMIT 1").Scan(&id, &content)
			if errors.Is(err, sql.ErrNoRows) {
				done = true
				return nil
			}
			if err != nil {
				return err
			}
			_, entries, err := prepareBlocks(json.RawMessage(content), false)
			if err != nil {
				return err
			}
			if err := replaceBlocks(ctx, tx, id, entries); err != nil {
				return err
			}
			return local.Changed(tx.ExecContext(ctx, "UPDATE documents SET blocks_indexed=1 WHERE id=?", id))
		})
		if err != nil || done {
			return err
		}
	}
}

// Only matching live views can be graph targets for an embed. Keep this join
// identical in block resolution and relation snapshots.
const blockLiveViewJoin = ` LEFT JOIN collection_views v ON v.id=b.view_id AND v.collection_id=b.collection_id AND v.deleted=0
 LEFT JOIN collections c ON c.id=v.collection_id AND c.deleted=0 `
const blockLiveViewID = "CASE WHEN c.id IS NULL THEN '' ELSE v.id END"

type BlockMetadata struct {
	liveViewID string
	ID         string `json:"id"`
	DocumentID string `json:"documentId"`
	Kind       string `json:"kind"`
	Position   int    `json:"position"`
	Title      string `json:"title"`
	Revision   int    `json:"revision"`
}

// Only the owning document title and ordinal are used in a block label.
// No block text or reference display label is exported to Knowledge.
func (s *Store) BlockMetadata(ctx context.Context, id string) (*BlockMetadata, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var b BlockMetadata
	var title string
	err := s.QueryRowContext(ctx, `SELECT b.id,b.document_id,b.kind,b.position,d.title,d.revision,`+blockLiveViewID+`
 FROM document_blocks b JOIN documents d ON d.id=b.document_id`+blockLiveViewJoin+`
 WHERE b.id=? AND b.active=1 AND d.deleted=0 AND d.blocks_indexed=1`, id).
		Scan(&b.ID, &b.DocumentID, &b.Kind, &b.Position, &title, &b.Revision, &b.liveViewID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	b.Title = fmt.Sprintf("%s · %s %d", title, b.Kind, b.Position+1)
	return &b, nil
}
