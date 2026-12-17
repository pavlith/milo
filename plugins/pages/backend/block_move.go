package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

type BlockMoveRequest struct {
	Source      Ref                 `json:"source"`
	Destination Ref                 `json:"destination"`
	BlockID     string              `json:"blockId"`
	Placement   *BlockMovePlacement `json:"placement,omitempty"`
}

type BlockMovePlacement struct {
	Index        int   `json:"index"`
	ReplaceEmpty bool  `json:"replaceEmpty"`
	Path         []int `json:"path,omitempty"`
}

func moveBody(ctx context.Context, tx *sql.Tx, ref Ref) (map[string]any, error) {
	var body string
	err := tx.QueryRowContext(ctx, `SELECT content FROM documents
 WHERE id=? AND revision=? AND deleted=0 AND blocks_indexed=1`, ref.ID, ref.Revision).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, local.Unavailable()
	}
	if err != nil {
		return nil, err
	}
	return validatedContent(json.RawMessage(body))
}

func moveDocumentContent(ctx context.Context, tx *sql.Tx, ref Ref, revision int, envelope map[string]any, updated int64) error {
	raw, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	body, entries, err := prepareBlocks(raw, true)
	if err != nil {
		return err
	}
	if err := local.Changed(tx.ExecContext(ctx, `UPDATE documents SET content=?,revision=?,updated=?
 WHERE id=? AND revision=? AND deleted=0`, string(body), revision, updated, ref.ID, ref.Revision)); err != nil {
		return err
	}
	return replaceBlocks(ctx, tx, ref.ID, entries)
}

// MoveBlock places one addressable block in an existing page, appending by default.
// An explicit placement supports revision-pinned undo. Its owner and
// position change atomically with both document bodies and index triggers.
func (s *Store) MoveBlock(ctx context.Context, req BlockMoveRequest) error {
	source, destination := req.Source, req.Destination
	if !local.ValidID(req.BlockID) || !local.ValidID(source.ID) || !local.ValidID(destination.ID) ||
		source.ID == destination.ID || source.Revision < 1 || destination.Revision < 1 {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		from, err := moveBody(ctx, tx, source)
		if err != nil {
			return err
		}
		into, err := moveBody(ctx, tx, destination)
		if err != nil {
			return err
		}
		root, index := moveBlockParent(from["content"].(map[string]any), req.BlockID)
		if root == nil {
			return local.Unavailable()
		}
		blocks, _ := root["content"].([]any)

		moved := blocks[index]
		kind, _ := moved.(map[string]any)["type"].(string)
		if !moveContainer(root) || !addressableBlock(kind) || kind == "column" || kind == "taskItem" {
			return local.Invalid()
		}
		movedEntries, _, err := collectBlocks(map[string]any{"content": map[string]any{"type": "doc", "content": []any{moved}}}, false)
		if err != nil {
			return err
		}
		for _, entry := range movedEntries {
			if err := local.Changed(tx.ExecContext(ctx, `UPDATE document_blocks SET document_id=?
 WHERE id=? AND document_id=? AND active=1`, destination.ID, entry.id, source.ID)); err != nil {
				return err
			}
		}
		remaining := slices.Delete(blocks, index, index+1)
		if moveNeedsBlank(root, index, len(blocks)) {
			remaining = slices.Insert(remaining, index, any(map[string]any{"type": "paragraph"}))
		}
		root["content"] = remaining
		target := into["content"].(map[string]any)
		if req.Placement != nil {
			if len(req.Placement.Path) > 32 {
				return local.Invalid()
			}
			for _, step := range req.Placement.Path {
				children, _ := target["content"].([]any)
				if step < 0 || step >= len(children) {
					return local.Invalid()
				}
				target = children[step].(map[string]any)
			}
		}
		if !moveContainer(target) {
			return local.Invalid()
		}
		targetBlocks, _ := target["content"].([]any)
		position := len(targetBlocks)
		if placement := req.Placement; placement != nil {
			if placement.ReplaceEmpty {
				// An emptied container or required list prefix leaves an
				// allocated blank. Undo can replace only this empty shape.
				if placement.Index < 0 || placement.Index >= len(targetBlocks) {
					return local.Unavailable()
				}
				blank := targetBlocks[placement.Index].(map[string]any)
				children, _ := blank["content"].([]any)
				if blank["type"] != "paragraph" || len(children) != 0 || len(blank) > 3 {
					return local.Unavailable()
				}
				for key := range blank {
					if key != "type" && key != "attrs" && key != "content" {
						return local.Unavailable()
					}
				}
				attrs, _ := attributes(blank)
				for key := range attrs {
					if key != "blockId" {
						return local.Unavailable()
					}
				}
				targetBlocks = slices.Delete(targetBlocks, placement.Index, placement.Index+1)
			}
			position = placement.Index
			if position < 0 || position > len(targetBlocks) {
				return local.Invalid()
			}
		}
		if position == 0 && (target["type"] == "listItem" || target["type"] == "taskItem") && kind != "paragraph" {
			return local.Invalid()
		}
		target["content"] = slices.Insert(targetBlocks, position, moved)
		now := time.Now().UnixMilli()
		if err := moveDocumentContent(ctx, tx, source, source.Revision+1, from, now); err != nil {
			return err
		}
		// Blocks inherit their document revision in the resource index. Keep
		// moved block revisions increasing even if the destination is older.
		return moveDocumentContent(ctx, tx, destination, max(source.Revision, destination.Revision)+1, into, now)
	})
}

// Paths are resolved only inside the revision-pinned document transaction.
func moveBlockParent(parent map[string]any, id string) (map[string]any, int) {
	children, _ := parent["content"].([]any)
	for index, value := range children {
		child := value.(map[string]any)
		attrs, _ := attributes(child)
		if attrs["blockId"] == id {
			return parent, index
		}
		if found, at := moveBlockParent(child, id); found != nil {
			return found, at
		}
	}
	return nil, 0
}

func moveNeedsBlank(parent map[string]any, index, count int) bool {
	return count == 1 || index == 0 && (parent["type"] == "listItem" || parent["type"] == "taskItem")
}

func moveContainer(node map[string]any) bool {
	switch node["type"] {
	case "doc", "blockquote", "callout", "column", "detailsContent", "tableCell", "tableHeader", "listItem", "taskItem":
		return true
	default:
		return false
	}
}
