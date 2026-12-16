package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func lookupBlock(t *testing.T, s *Store, id string) protocol.ResourceLookup {
	t.Helper()
	raw, err := json.Marshal(protocol.ResourceRef{Owner: ID, Type: "block", ID: id})
	must(t, err)
	reply, err := s.ResolveKnowledge(t.Context(), raw)
	must(t, err)
	var result protocol.ResourceLookup
	must(t, protocol.Decode(reply.Value, &result))
	if strings.Contains(string(reply.Value), "private block text") {
		t.Fatal("body leaked into metadata")
	}
	return result
}

func TestBlockAllocationAndIdentityLifecycle(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	must(t, err)
	a, b := strings.Repeat("a", 32), strings.Repeat("b", 32)
	raw := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"private block text"}]},{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph"}]}]}]}}`)
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: a}, Title: "Project", Content: raw}))
	stored, err := s.Get(ctx, a)
	must(t, err)
	_, entries, err := prepareBlocks(stored.Content, false)
	must(t, err)
	if len(entries) != 2 || entries[0].id == entries[1].id || !local.ValidID(entries[0].id) {
		t.Fatalf("allocated blocks: %+v", entries)
	}
	first, second := entries[0].id, entries[1].id
	if got := lookupBlock(t, s, first); got.Status != "found" || got.Resource.Revision != "1" {
		t.Fatalf("first: %+v", got)
	}
	// A second document cannot claim either ID. Its body insert rolls back.
	if err := s.Save(ctx, SaveRequest{Ref: Ref{ID: b}, Title: "Copy", Content: stored.Content}); err == nil {
		t.Fatal("foreign block identity accepted")
	}
	if copy, err := s.Get(ctx, b); err != nil || copy != nil {
		t.Fatalf("failed create persisted: %+v %v", copy, err)
	}
	reordered := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"heading","attrs":{"blockId":"`+second+`","level":2}}]}}`)
	must(t, s.Save(ctx, SaveRequest{Ref: stored.Ref, Title: "Renamed", Content: reordered}))
	if got := lookupBlock(t, s, first); got.Status != "missing" {
		t.Fatalf("removed block: %+v", got)
	}
	if got := lookupBlock(t, s, second); got.Status != "found" || got.Resource.Revision != "2" || got.Resource.Title != "Renamed · heading 1" {
		t.Fatalf("retained block: %+v", got)
	}
	if err := s.Save(ctx, SaveRequest{Ref: Ref{ID: b}, Title: "Copy", Content: stored.Content}); err == nil {
		t.Fatal("reserved inactive identity accepted")
	}
	// Explicit restoration in the same document is allowed, as for undo.
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: a, Revision: 2}, Title: "Restored", Content: stored.Content}))
	if err := s.Delete(ctx, Ref{ID: a, Revision: 2}); err == nil {
		t.Fatal("stale delete")
	}
	must(t, s.Close())
	s, err = Open(ctx, dir)
	must(t, err)
	defer s.Close()
	if got := lookupBlock(t, s, first); got.Status != "found" || got.Resource.Revision != "3" {
		t.Fatalf("reopened block: %+v", got)
	}
	must(t, s.Delete(ctx, Ref{ID: a, Revision: 3}))
	if got := lookupBlock(t, s, first); got.Status != "missing" {
		t.Fatalf("deleted document block: %+v", got)
	}
	if err := s.Save(ctx, SaveRequest{Ref: Ref{ID: b}, Title: "Copy", Content: stored.Content}); err == nil {
		t.Fatal("deleted document block reused")
	}
}

func TestBlockMigrationPreservesLegacyBodyAndRevision(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", []string{schema})
	must(t, err)
	id, block := strings.Repeat("a", 32), strings.Repeat("c", 32)
	body := `{"version":1,"content":{"type":"doc","content":[{"type":"heading","attrs":{"blockId":"`+block+`","level":2}},{"type":"paragraph"}]}}`
	_, err = db.ExecContext(ctx, "INSERT INTO documents(id,title,title_key,content,revision,created,updated) VALUES(?,?,?,?,7,1,2)", id, "Legacy", "legacy", body)
	must(t, err)
	must(t, db.Close())
	s, err := Open(ctx, dir)
	must(t, err)
	defer s.Close()
	stored, err := s.Get(ctx, id)
	must(t, err)
	if stored.Revision != 7 || stored.Updated != 2 || string(stored.Content) != body {
		t.Fatalf("migration rewrote body: %+v", stored)
	}
	if got := lookupBlock(t, s, block); got.Status != "found" || got.Resource.Revision != "7" {
		t.Fatalf("legacy block: %+v", got)
	}
	must(t, s.Save(ctx, SaveRequest{Ref: stored.Ref, Title: stored.Title, Content: stored.Content}))
	stored, err = s.Get(ctx, id)
	must(t, err)
	_, entries, err := prepareBlocks(stored.Content, false)
	must(t, err)
	if len(entries) != 2 || entries[0].id != block || stored.Revision != 8 {
		t.Fatalf("explicit upgrade: %+v", entries)
	}
}

func TestEmbeddedBlockMigrationPreservesBindingsAndTombstones(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", []string{schema, blockSchema, collectionSchema, recordSchema, collectionViewSchema, collectionLinkSchema, collectionRollupSchema})
	must(t, err)
	doc, block, tombstone, collection, record := strings.Repeat("a",32), strings.Repeat("b",32), strings.Repeat("c",32), strings.Repeat("d",32), strings.Repeat("e",32)
	body := `{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"`+block+`"}},{"type":"collectionEmbed","attrs":{"collectionId":"`+collection+`"}}]}}`
	_, err = db.ExecContext(ctx,"INSERT INTO documents(id,title,title_key,content,revision,created,updated,blocks_indexed) VALUES(?,?,?,?,7,1,2,1)",doc,"Project","project",body)
	must(t, err)
	_, err = db.ExecContext(ctx,"INSERT INTO document_blocks(id,document_id,kind,position,active) VALUES(?,?,'paragraph',0,1),(?,?,'heading',1,0)",block,doc,tombstone,doc)
	must(t, err)
	_, err = db.ExecContext(ctx,"INSERT INTO collections(id,title,title_key,revision,created,updated) VALUES(?,?,?,3,1,2)",collection,"Projects","projects")
	must(t, err)
	_, err = db.ExecContext(ctx,"INSERT INTO collection_records(id,collection_id,title,title_key,block_id,revision,created,updated) VALUES(?,?,?,?,?,4,1,2)",record,collection,"Milo","milo",block)
	must(t, err)
	must(t, db.Close())
	s, err := Open(ctx,dir)
	must(t, err)
	defer s.Close()
	stored, err := s.Get(ctx,doc)
	must(t, err)
	if string(stored.Content)!=body || stored.Revision!=7 || stored.Updated!=2 { t.Fatalf("migration rewrote document: %+v",stored) }
	bound, err := s.RecordMetadata(ctx,record)
	must(t, err)
	if bound.BlockID!=block || bound.Revision!=4 || bound.Updated!=2 || bound.CollectionRevision!=3 { t.Fatalf("binding changed: %+v",bound) }
	var active int
	must(t,s.QueryRowContext(ctx,"SELECT active FROM document_blocks WHERE id=?",tombstone).Scan(&active))
	if active!=0 { t.Fatal("tombstone lost") }
	must(t,s.Save(ctx,SaveRequest{Ref:stored.Ref,Title:stored.Title,Content:stored.Content}))
	stored,err=s.Get(ctx,doc)
	must(t,err)
	_,entries,err:=prepareBlocks(stored.Content,false)
	must(t,err)
	if len(entries)!=2 || entries[0].id!=block || entries[1].kind!="collectionEmbed" || !local.ValidID(entries[1].id) { t.Fatalf("embed allocation: %+v",entries) }
	if got:=lookupBlock(t,s,entries[1].id); got.Status!="found" { t.Fatalf("embed lookup: %+v",got) }
	if err:=s.Save(ctx,SaveRequest{Ref:Ref{ID:strings.Repeat("f",32)},Title:"Copy",Content:stored.Content}); err==nil { t.Fatal("foreign identities accepted") }
	var violations int
	must(t,s.QueryRowContext(ctx,"SELECT count(*) FROM pragma_foreign_key_check").Scan(&violations))
	if violations!=0 { t.Fatal("broken foreign keys") }
}
