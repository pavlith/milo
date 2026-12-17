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
	Index        int  `json:"index"`
	ReplaceEmpty bool `json:"replaceEmpty"`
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

// MoveBlock places one top-level block in an existing page, appending by default.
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
		root := from["content"].(map[string]any)
		blocks, _ := root["content"].([]any)
		index := slices.IndexFunc(blocks, func(block any) bool {
			attrs, _ := attributes(block.(map[string]any))
			return attrs["blockId"] == req.BlockID
		})
		if index < 0 {
			return local.Unavailable()
		}
		moved := blocks[index]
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
		if len(remaining) == 0 {
			remaining = []any{map[string]any{"type": "paragraph"}}
		}
		root["content"] = remaining
		target := into["content"].(map[string]any)
		targetBlocks, _ := target["content"].([]any)
		position := len(targetBlocks)
		if placement := req.Placement; placement != nil {
			if placement.ReplaceEmpty {
				// A move of the sole source block leaves one allocated blank
				// paragraph. Only this empty shape can be replaced on undo.
				if len(targetBlocks) != 1 {
					return local.Unavailable()
				}
				blank := targetBlocks[0].(map[string]any)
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
				targetBlocks = nil
			}
			position = placement.Index
			if position < 0 || position > len(targetBlocks) {
				return local.Invalid()
			}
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
