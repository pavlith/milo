package backend

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Metadata-only index; bodies, private fields and credentials remain in the
// domain store. Triggers participate in the originating transaction.
const indexChangesSchema = local.IndexJournalSchema + `CREATE TRIGGER messages_knowledge_insert AFTER INSERT ON messages BEGIN
 INSERT INTO knowledge_index_changes(resource_id) VALUES(new.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER messages_knowledge_update AFTER UPDATE OF subject ON messages BEGIN
 INSERT INTO knowledge_index_changes(resource_id) VALUES(new.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER messages_knowledge_delete AFTER DELETE ON messages BEGIN
 INSERT INTO knowledge_index_changes(resource_id) VALUES(old.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
INSERT INTO knowledge_index_changes(resource_id) SELECT id FROM messages ORDER BY id;
`

func knowledgeIndexChanges(current func() (*Store,error)) func(context.Context,json.RawMessage)(protocol.IntegrationResult,error) {
	return func(ctx context.Context,input json.RawMessage)(protocol.IntegrationResult,error){
		s,err:=current()
		if err!=nil{return protocol.IntegrationResult{},err}
		return local.ReadIndexChanges(ctx,s.db,ID,"message",input)
	}
}
