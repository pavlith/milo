package backend

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// One latest sequence per document, including tombstones. Replacement
// allocates a new monotonic sequence in the same transaction as the save.
// No network notification, payload copy or unbounded event history.
const indexChangesSchema = `
CREATE TABLE knowledge_index_epoch (epoch TEXT NOT NULL);
INSERT INTO knowledge_index_epoch VALUES(lower(hex(randomblob(16))));
CREATE TABLE knowledge_index_changes (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,
 document_id TEXT NOT NULL UNIQUE
);
CREATE TRIGGER document_index_insert AFTER INSERT ON documents BEGIN
 INSERT OR REPLACE INTO knowledge_index_changes(document_id) VALUES(new.id);
END;
CREATE TRIGGER document_index_update AFTER UPDATE OF revision,deleted ON documents
 WHEN old.revision<>new.revision OR old.deleted<>new.deleted BEGIN
 INSERT OR REPLACE INTO knowledge_index_changes(document_id) VALUES(new.id);
END;
INSERT INTO knowledge_index_changes(document_id) SELECT id FROM documents ORDER BY id;
`

func (s *Store) KnowledgeIndexChanges(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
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
	rows, err := s.QueryContext(ctx, `SELECT sequence,document_id FROM knowledge_index_changes
 WHERE sequence>? ORDER BY sequence LIMIT ?`, after, protocol.MaxIndexChanges)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	defer rows.Close()
	for rows.Next() {
		item := protocol.IndexChange{Ref: protocol.ResourceRef{Owner: ID, Type: "document"}}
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
