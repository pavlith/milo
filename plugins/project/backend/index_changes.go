package backend

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Metadata-only indexing. No notes or linked-resource contents are copied.
// Physical deletion is captured transactionally before a row disappears.
const indexChangesSchema = `
CREATE TABLE knowledge_index_epoch(epoch TEXT NOT NULL);
INSERT INTO knowledge_index_epoch VALUES(lower(hex(randomblob(16))));
CREATE TABLE knowledge_index_changes(sequence INTEGER PRIMARY KEY AUTOINCREMENT, task_id TEXT NOT NULL UNIQUE);
CREATE TRIGGER task_index_insert AFTER INSERT ON tasks BEGIN
 INSERT OR REPLACE INTO knowledge_index_changes(task_id) VALUES(new.id);
END;
CREATE TRIGGER task_index_update AFTER UPDATE OF revision,title ON tasks BEGIN
 INSERT OR REPLACE INTO knowledge_index_changes(task_id) VALUES(new.id);
END;
CREATE TRIGGER task_index_delete AFTER DELETE ON tasks BEGIN
 INSERT OR REPLACE INTO knowledge_index_changes(task_id) VALUES(old.id);
END;
`

func knowledgeIndexChanges(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req protocol.IndexChangesRequest
	if protocol.Decode(input, &req) != nil || !req.Valid() {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	page := protocol.IndexChangesPage{Items: []protocol.IndexChange{}}
	if err := s.QueryRowContext(ctx, "SELECT epoch FROM knowledge_index_epoch").Scan(&page.Epoch); err != nil {
		return protocol.IntegrationResult{}, err
	}
	after := req.After
	if req.Epoch != page.Epoch {
		after = 0
	}
	rows, err := s.QueryContext(ctx, "SELECT sequence,task_id FROM knowledge_index_changes WHERE sequence>? ORDER BY sequence LIMIT ?", after, protocol.MaxIndexChanges)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	defer rows.Close()
	for rows.Next() {
		item := protocol.IndexChange{Ref: protocol.ResourceRef{Owner: ID, Type: "task"}}
		if err := rows.Scan(&item.Sequence, &item.Ref.ID); err != nil {
			return protocol.IntegrationResult{}, err
		}
		page.Items = append(page.Items, item)
	}
	if err := rows.Err(); err != nil {
		return protocol.IntegrationResult{}, err
	}
	value, err := json.Marshal(page)
	return protocol.IntegrationResult{Value: value}, err
}
