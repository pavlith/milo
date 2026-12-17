package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestRecordKnowledgeBodyRevision(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	must(t, err)
	c, r, d := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Collection"}))
	must(t, s.SaveRecord(ctx, RecordSaveRequest{TemplateID: new(string), Ref: Ref{ID: c, Revision: 1}, RecordID: r, Title: "Record"}))
	must(t, s.EnsureRecordPage(ctx, EnsureRecordPageRequest{Ref: Ref{ID: c, Revision: 2}, RecordID: r, RecordRevision: 1, DocumentID: d}))
	before, err := recordKnowledgeToken(ctx, s, r)
	must(t, err)
	var sequence int
	must(t, s.QueryRowContext(ctx, "SELECT sequence FROM knowledge_resource_changes WHERE resource_type='record' AND resource_id=?", r).Scan(&sequence))
	body := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Unique body content"}]}]}}`)
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: d, Revision: 1}, Title: "Record", Content: body}))
	after, err := recordKnowledgeToken(ctx, s, r)
	must(t, err)
	if before == after {
		t.Fatal("body did not change knowledge revision")
	}
	metadata, err := s.RecordMetadata(ctx, r)
	must(t, err)
	if metadata.CollectionRevision != 3 || metadata.Revision != 1 {
		t.Fatal("body edit churned collection or record revision")
	}
	var next int
	must(t, s.QueryRowContext(ctx, "SELECT sequence FROM knowledge_resource_changes WHERE resource_type='record' AND resource_id=?", r).Scan(&next))
	if next <= sequence {
		t.Fatal("record index not invalidated")
	}
	ref := protocol.ResourceRef{Owner: ID, Type: "record", ID: r}
	input, err := json.Marshal(ref)
	must(t, err)
	resolved, err := s.ResolveKnowledge(ctx, input)
	must(t, err)
	var lookup protocol.ResourceLookup
	must(t, json.Unmarshal(resolved.Value, &lookup))
	if lookup.Resource == nil || lookup.Resource.Revision != after {
		t.Fatal("resolver revision differs")
	}
	if _, _, _, err = s.ownedRecordContent(ctx, protocol.ResourceContentRequest{Ref: ref, Revision: before, MaxBytes: 4096}); err == nil {
		t.Fatal("stale retrieval accepted")
	}
	if _, _, err = s.searchRecordText(ctx, protocol.ResourceSearchContentRequest{Ref: ref, Revision: before}); err == nil {
		t.Fatal("stale search accepted")
	}
	text, _, err := s.searchRecordText(ctx, protocol.ResourceSearchContentRequest{Ref: ref, Revision: after})
	must(t, err)
	if !strings.Contains(text, "Unique body content") {
		t.Fatalf("missing body: %s", text)
	}
	text, _, _, err = s.ownedRecordContent(ctx, protocol.ResourceContentRequest{Ref: ref, Revision: after, MaxBytes: 4096})
	must(t, err)
	if !strings.Contains(text, "Unique body content") {
		t.Fatalf("missing retrieval body: %s", text)
	}
	_, token, err := s.relationSnapshot(ctx, ref, 64)
	must(t, err)
	if token != after {
		t.Fatal("relation revision differs")
	}
	var integrity string
	must(t, s.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity))
	if integrity != "ok" {
		t.Fatal(integrity)
	}
	rows, err := s.QueryContext(ctx, "PRAGMA foreign_key_check")
	must(t, err)
	if rows.Next() {
		t.Fatal("foreign key violation")
	}
	must(t, rows.Close())
	must(t, s.Close())
	s, err = Open(ctx, dir)
	must(t, err)
	defer s.Close()
	token, err = recordKnowledgeToken(ctx, s, r)
	must(t, err)
	if token != after {
		t.Fatal("revision lost after restart")
	}
}

func TestRecordKnowledgeMigration(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", schema+blockSchema+collectionSchema+recordSchema+collectionViewSchema+collectionLinkSchema+collectionRollupSchema+indexChangesSchema, treeSchema, blockKindSchema, pageExperienceSchema, recordPageSchema)
	must(t, err)
	s := &Store{DB: db, drafts: make(map[string]*draft)}
	c, r, d := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Collection"}))
	must(t, s.SaveRecord(ctx, RecordSaveRequest{TemplateID: new(string), Ref: Ref{ID: c, Revision: 1}, RecordID: r, Title: "Record"}))
	must(t, s.EnsureRecordPage(ctx, EnsureRecordPageRequest{Ref: Ref{ID: c, Revision: 2}, RecordID: r, RecordRevision: 1, DocumentID: d}))
	var before int
	must(t, s.QueryRowContext(ctx, "SELECT sequence FROM knowledge_resource_changes WHERE resource_type='record' AND resource_id=?", r).Scan(&before))
	must(t, s.Close())
	s, err = Open(ctx, dir)
	must(t, err)
	defer s.Close()
	var after int
	must(t, s.QueryRowContext(ctx, "SELECT sequence FROM knowledge_resource_changes WHERE resource_type='record' AND resource_id=?", r).Scan(&after))
	if after <= before {
		t.Fatal("existing records not reindexed by migration")
	}
	page, err := s.Get(ctx, d)
	must(t, err)
	if page == nil || page.Title != "Record" {
		t.Fatal("migration lost existing page")
	}
}

func TestRecordPassagesKeepCanonicalIdentityAndApprovedBlocks(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	id := func(v string) string { return strings.Repeat(v, 32) }
	c, r, d, b1, b2 := id("a"), id("b"), id("c"), id("d"), id("e")
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Projects"}))
	must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: c, Revision: 1}, RecordID: r, Title: "Milo"}))
	must(t, s.EnsureRecordPage(ctx, EnsureRecordPageRequest{Ref: Ref{ID: c, Revision: 2}, RecordID: r, RecordRevision: 1, DocumentID: d}))
	body := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"` + b1 + `"},"content":[{"type":"text","text":"Template blocker"}]},{"type":"paragraph","attrs":{"blockId":"` + b2 + `"},"content":[{"type":"text","text":"Knowledge blocker"}]}]}}`)
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: d, Revision: 1}, Title: "Milo", Content: body}))
	token, err := recordKnowledgeToken(ctx, s, r)
	must(t, err)
	ref := protocol.ResourceRef{Owner: ID, Type: "record", ID: r}
	dep := protocol.ResourceContentDependency{Ref: protocol.ResourceRef{Owner: ID, Type: "block", ID: b1}, Revision: "2"}
	req := protocol.ResourceContentRequest{Version: 1, Ref: ref, Revision: token, MaxBytes: 4096, MaxFragments: 4, Query: "blocker", Dependencies: []protocol.ResourceContentDependency{dep}}
	raw, err := json.Marshal(req)
	must(t, err)
	response, err := s.KnowledgeContent(ctx, raw)
	must(t, err)
	var content protocol.ResourceContent
	must(t, json.Unmarshal(response.Value, &content))
	if !content.ValidFor(req) || len(content.Fragments) != 3 || content.Ref != ref {
		t.Fatalf("passages: %+v", content)
	}
	if content.Fragments[0].FragmentID != "properties" || !strings.Contains(content.Fragments[0].Text, "Projects") {
		t.Fatal("missing collection context")
	}
	seen := map[string]bool{}
	for _, f := range content.Fragments[1:] {
		seen[f.FragmentID] = true
		if f.FragmentID == b1 && (len(f.Dependencies) != 1 || f.Dependencies[0] != dep) {
			t.Fatal("approved block provenance missing")
		}
		if f.FragmentID == b2 && len(f.Dependencies) != 0 {
			t.Fatal("unapproved block dependency")
		}
	}
	if !seen[b1] || !seen[b2] {
		t.Fatal("addressable blocks lost")
	}
	graph, revision, err := s.relationSnapshot(ctx, ref, 64)
	must(t, err)
	if revision != token || len(graph.Edges) != 2 {
		t.Fatalf("record graph: %+v", graph)
	}
	for _, edge := range graph.Edges {
		if edge.Kind != "contains" || edge.Target.Type != "block" {
			t.Fatal("record graph exposes internal document")
		}
	}
}
