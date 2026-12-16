package backend

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestIndexTriggerUpgradePreservesCheckpoint(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := Open(ctx, dir)
	must(t, err)
	id, block := strings.Repeat("a", 32), strings.Repeat("b", 32)
	doc := SaveRequest{Ref: Ref{ID: id}, Title: "Before", Content: json.RawMessage(fmt.Sprintf(
		`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":%q}}]}}`, block))}
	must(t, store.Save(ctx, doc))
	// Restore the old trigger policy while keeping the entries and checkpoint.
	_, err = store.ExecContext(ctx, `
DROP TRIGGER knowledge_block_update;
CREATE TRIGGER knowledge_block_update AFTER UPDATE ON document_blocks BEGIN
 INSERT OR REPLACE INTO knowledge_resource_changes(resource_type,resource_id) VALUES('block',new.id);
END;
PRAGMA user_version=11;`)
	must(t, err)
	read := func() (string, int64, int) {
		t.Helper()
		var epoch string
		var sequence int64
		var count int
		err := store.QueryRowContext(ctx, `SELECT epoch,max(sequence),count(*) FROM knowledge_index_epoch,knowledge_resource_changes`).Scan(&epoch, &sequence, &count)
		must(t, err)
		return epoch, sequence, count
	}
	epoch, after, count := read()
	must(t, store.Close())
	store, err = Open(ctx, dir)
	must(t, err)
	defer store.Close()
	if e, seq, n := read(); e != epoch || seq != after || n != count {
		t.Fatalf("migration changed existing feed: epoch %s, sequence %d, entries %d", e, seq, n)
	}
	doc.Revision, doc.Title = 1, "After"
	must(t, store.Save(ctx, doc))
	if e, seq, n := read(); e != epoch || seq <= after || n != count {
		t.Fatalf("upsert did not coalesce feed: epoch %s, sequence %d, entries %d", e, seq, n)
	}
}
