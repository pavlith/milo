package backend

import (
	"context"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Metadata-only index; bodies, private fields and credentials remain in the
// domain store. Triggers participate in the originating transaction.
const indexChangesSchema = local.IndexJournalSchema + `CREATE TRIGGER entries_knowledge_insert AFTER INSERT ON entries BEGIN
 INSERT INTO knowledge_index_changes(resource_id) VALUES(new.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER entries_knowledge_update AFTER UPDATE OF name,revision,parent,trashed ON entries BEGIN
 INSERT INTO knowledge_index_changes(resource_id) VALUES(new.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
CREATE TRIGGER entries_knowledge_delete AFTER DELETE ON entries BEGIN
 INSERT INTO knowledge_index_changes(resource_id) VALUES(old.id)
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
INSERT INTO knowledge_index_changes(resource_id) SELECT id FROM entries ORDER BY id;
CREATE TRIGGER entries_knowledge_visibility AFTER UPDATE OF parent,trashed ON entries
 WHEN old.parent IS NOT new.parent OR old.trashed<>new.trashed BEGIN
 INSERT INTO knowledge_index_changes(resource_id)
 SELECT id FROM (
 WITH RECURSIVE descendants(id) AS (
  SELECT id FROM entries WHERE parent=new.id
  UNION SELECT e.id FROM entries e JOIN descendants d ON e.parent=d.id
 ) SELECT id FROM descendants
 ) WHERE true
 ON CONFLICT(resource_id) DO UPDATE SET sequence=excluded.sequence;
END;
`

func knowledgeIndexChanges(s *Store,ctx context.Context,input json.RawMessage)(protocol.IntegrationResult,error){
	return local.ReadIndexChanges(ctx,s.DB,ID,"entry",input)
}
