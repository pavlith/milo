package backend

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Metadata-only index; bodies, private fields and credentials remain in the
// domain store. Triggers participate in the originating transaction.
const indexChangesSchema = local.IndexJournalSchema + `CREATE TRIGGER contacts_knowledge_insert AFTER INSERT ON contacts BEGIN
 INSERT INTO knowledge_index_changes(resource_id) VALUES(new.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER contacts_knowledge_update AFTER UPDATE OF revision,name ON contacts BEGIN
 INSERT INTO knowledge_index_changes(resource_id) VALUES(new.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER contacts_knowledge_delete AFTER DELETE ON contacts BEGIN
 INSERT INTO knowledge_index_changes(resource_id) VALUES(old.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
INSERT INTO knowledge_index_changes(resource_id) SELECT id FROM contacts ORDER BY id;
INSERT INTO knowledge_index_changes(resource_id) SELECT old_id FROM contact_aliases WHERE true
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
`

func knowledgeIndexChanges(s *Store,ctx context.Context,input json.RawMessage)(protocol.IntegrationResult,error){
	return local.ReadIndexChanges(ctx,s.db,ID,"contact",input)
}
