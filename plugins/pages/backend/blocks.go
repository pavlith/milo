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
CREATE TABLE document_blocks (
 id TEXT PRIMARY KEY NOT NULL,
 document_id TEXT NOT NULL REFERENCES documents(id),
 kind TEXT NOT NULL CHECK(kind IN ('paragraph','heading','codeBlock','collectionEmbed')),
 position INTEGER NOT NULL CHECK(position >= 0),
 active INTEGER NOT NULL CHECK(active IN (0,1)),
 collection_id TEXT NOT NULL DEFAULT '',
 view_id TEXT NOT NULL DEFAULT ''
);
CREATE INDEX document_blocks_owner ON document_blocks(document_id,active,position);
CREATE INDEX document_blocks_collection ON document_blocks(collection_id,id)
 WHERE active=1 AND kind='collectionEmbed';
`

// Keep the table and its record foreign keys in place when extending the
// projection. Go's addressableBlock allowlist owns the editor node types.
const blockKindSchema = `
DROP INDEX document_blocks_collection;
ALTER TABLE document_blocks RENAME COLUMN kind TO previous_kind;
ALTER TABLE document_blocks ADD COLUMN kind TEXT NOT NULL DEFAULT 'paragraph' CHECK(length(kind) BETWEEN 1 AND 96);
UPDATE document_blocks SET kind=previous_kind;
ALTER TABLE document_blocks DROP COLUMN previous_kind;
CREATE INDEX document_blocks_collection ON document_blocks(collection_id,id)
 WHERE active=1 AND kind='collectionEmbed';
`

type blockEntry struct {
	id, kind             string
	position             int
	collectionID, viewID string
}

func addressableBlock(kind string) bool {
	switch kind {
	case "paragraph", "heading", "codeBlock", "collectionEmbed", "horizontalRule", "callout", "taskList", "taskItem", "columnLayout", "column", "details", "resourceAttachment", "bookmark", "tableOfContents", "blockMath":
		return true
	default:
		return false
	}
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

// Saves can reactivate an ID reserved to the same document. Cross-document
// moves reassign existing reservations before replacing either projection.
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
