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
CREATE TABLE knowledge_resource_changes (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,
 resource_type TEXT NOT NULL CHECK(resource_type IN ('document','block','collection','record','view')),
 resource_id TEXT NOT NULL,
 UNIQUE(resource_type,resource_id)
);
CREATE TRIGGER knowledge_document_insert AFTER INSERT ON documents BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('document',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_document_update AFTER UPDATE OF revision,deleted ON documents BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('document',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) SELECT 'block',id FROM document_blocks WHERE document_id=new.id AND active=1
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_document_delete AFTER DELETE ON documents BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('document',old.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_block_insert AFTER INSERT ON document_blocks BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('block',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_block_update AFTER UPDATE ON document_blocks BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('block',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_block_delete AFTER DELETE ON document_blocks BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('block',old.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_collection_insert AFTER INSERT ON collections BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('collection',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_collection_update AFTER UPDATE OF revision,deleted ON collections BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('collection',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) SELECT 'record',id FROM collection_records WHERE collection_id=new.id AND deleted=0
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) SELECT 'view',id FROM collection_views WHERE collection_id=new.id AND deleted=0
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) SELECT 'block',id FROM document_blocks WHERE collection_id=new.id AND active=1 AND old.deleted<>new.deleted
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_collection_delete AFTER DELETE ON collections BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('collection',old.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_record_insert AFTER INSERT ON collection_records BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('record',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_record_update AFTER UPDATE OF revision,deleted ON collection_records BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('record',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_record_delete AFTER DELETE ON collection_records BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('record',old.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_view_insert AFTER INSERT ON collection_views BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('view',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) SELECT 'block',id FROM document_blocks WHERE active=1 AND view_id=new.id AND collection_id=new.collection_id
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_view_update AFTER UPDATE OF revision,deleted ON collection_views BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('view',new.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) SELECT 'block',id FROM document_blocks WHERE view_id=new.id AND collection_id=new.collection_id AND active=1 AND old.deleted<>new.deleted
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER knowledge_view_delete AFTER DELETE ON collection_views BEGIN
 INSERT INTO knowledge_resource_changes(resource_type,resource_id) VALUES('view',old.id)
 ON CONFLICT(resource_type,resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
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
	rows, err := s.QueryContext(ctx, `SELECT sequence,resource_type,resource_id FROM knowledge_resource_changes
 WHERE sequence>? ORDER BY sequence LIMIT ?`, after, protocol.MaxIndexChanges)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	defer rows.Close()
	for rows.Next() {
		item := protocol.IndexChange{Ref: protocol.ResourceRef{Owner: ID}}
		if err := rows.Scan(&item.Sequence, &item.Ref.Type, &item.Ref.ID); err != nil {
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
