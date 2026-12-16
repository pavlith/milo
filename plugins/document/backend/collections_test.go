package backend

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestCollectionSchemaLifecycle(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	must(t, err)
	id := strings.Repeat("a", 32)
	other := strings.Repeat("b", 32)
	prop := strings.Repeat("c", 32)
	otherProp := strings.Repeat("d", 32)
	req := CollectionSaveRequest{Ref: Ref{ID: id}, Title: "  Project  "}
	must(t, s.SaveCollection(ctx, req))
	if err := s.SaveCollection(ctx, req); err == nil {
		t.Fatal("duplicate collection create")
	}
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: other}, Title: "Other"}))
	check := func(revision int, count int) *Collection {
		t.Helper()
		got, err := s.Collection(ctx, id)
		must(t, err)
		if got == nil || got.Revision != revision || got.Properties == nil || len(got.Properties) != count {
			t.Fatalf("collection: %+v", got)
		}
		return got
	}
	if got := check(1, 0); got.Title != "Project" {
		t.Fatalf("title: %s", got.Title)
	}
	property := PropertySaveRequest{Ref: Ref{ID: id, Revision: 1}, PropertyID: prop, Name: "Priority", Kind: "number", Create: true}
	must(t, s.SaveProperty(ctx, property))
	if err := s.SaveProperty(ctx, property); err == nil {
		t.Fatal("stale property create")
	}
	check(2, 1)
	property.Revision, property.PropertyID, property.Name = 2, otherProp, "PRIORITY"
	if err := s.SaveProperty(ctx, property); err == nil {
		t.Fatal("case-insensitive duplicate name accepted")
	}
	check(2, 1)
	property.Name, property.Kind = "Owner", "reference"
	must(t, s.SaveProperty(ctx, property))
	property.Ref, property.PropertyID, property.Name, property.Kind, property.Create = Ref{ID: other, Revision: 1}, prop, "Moved", "number", false
	if err := s.SaveProperty(ctx, property); err == nil {
		t.Fatal("cross-collection property edit accepted")
	}
	foreign, err := s.Collection(ctx, other)
	must(t, err)
	if foreign.Revision != 1 || len(foreign.Properties) != 0 {
		t.Fatal("failed schema edit mutated foreign collection")
	}
	property.Ref, property.Name, property.Kind = Ref{ID: id, Revision: 3}, "Score", "text"
	if err := s.SaveProperty(ctx, property); err == nil {
		t.Fatal("implicit property conversion accepted")
	}
	property.Kind = "number"
	must(t, s.SaveProperty(ctx, property))
	got := check(4, 2)
	if got.Properties[0].ID != prop || got.Properties[0].Name != "Score" || got.Properties[0].Position != 0 ||
		got.Properties[1].ID != otherProp || got.Properties[1].Position != 1 {
		t.Fatalf("schema: %+v", got.Properties)
	}
	must(t, s.Close())
	s, err = Open(ctx, dir)
	must(t, err)
	defer s.Close()
	check(4, 2)
	must(t, s.DeleteProperty(ctx, PropertyDeleteRequest{Ref: Ref{ID: id, Revision: 4}, PropertyID: prop}))
	check(5, 1)
	property.Revision, property.Create = 5, true
	if err := s.SaveProperty(ctx, property); err == nil {
		t.Fatal("deleted property identity reused")
	}
	check(5, 1)
	req.Revision, req.Title = 5, "Renamed"
	must(t, s.SaveCollection(ctx, req))
	if err := s.DeleteCollection(ctx, req.Ref); err == nil {
		t.Fatal("stale collection deletion accepted")
	}
	check(6, 1)
	ref := protocol.ResourceRef{Owner: ID, Type: "collection", ID: id}
	input, err := json.Marshal(ref)
	must(t, err)
	reply, err := s.ResolveKnowledge(ctx, input)
	must(t, err)
	var lookup protocol.ResourceLookup
	must(t, protocol.Decode(reply.Value, &lookup))
	if lookup.Status != "found" || lookup.Resource == nil || lookup.Resource.Title != "Renamed" ||
		lookup.Resource.Revision != "6" || reply.Action != nil || strings.Contains(string(reply.Value), "Owner") {
		t.Fatalf("projection: %s", reply.Value)
	}
	pageInput, err := json.Marshal(protocol.ResourceRelationRequest{Source: ref, Revision: "6"})
	must(t, err)
	reply, err = s.KnowledgeRelationPage(ctx, pageInput)
	must(t, err)
	var page protocol.ResourceRelationPage
	must(t, protocol.Decode(reply.Value, &page))
	if page.Source != ref || page.Revision != "6" || page.Edges == nil || len(page.Edges) != 0 || page.Next != 0 {
		t.Fatalf("empty relation snapshot: %+v", page)
	}
	must(t, s.DeleteCollection(ctx, Ref{ID: id, Revision: 6}))
	deleted, err := s.Collection(ctx, id)
	must(t, err)
	if deleted != nil {
		t.Fatal("deleted collection returned")
	}
	req.Revision = 0
	if err := s.SaveCollection(ctx, req); err == nil {
		t.Fatal("deleted collection identity reused")
	}
	reply, err = s.ResolveKnowledge(ctx, input)
	must(t, err)
	lookup = protocol.ResourceLookup{}
	must(t, protocol.Decode(reply.Value, &lookup))
	if lookup.Status != "missing" || lookup.Resource != nil {
		t.Fatalf("deleted projection: %s", reply.Value)
	}
	if _, err := s.KnowledgeRelationPage(ctx, pageInput); err == nil {
		t.Fatal("deleted collection returned empty live snapshot")
	}
}

func TestCollectionMigrationAndBounds(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", []string{schema, blockSchema})
	must(t, err)
	id := strings.Repeat("e", 32)
	body := `{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"ffffffffffffffffffffffffffffffff"}}]}}`
	_, err = db.ExecContext(ctx, `INSERT INTO documents(id,title,title_key,content,revision,created,updated) VALUES(?,?,?,?,1,1,1)`, id, "Existing", "existing", body)
	must(t, err)
	must(t, db.Close())
	s, err := Open(ctx, dir)
	must(t, err)
	defer s.Close()
	document, err := s.Get(ctx, id)
	must(t, err)
	if document == nil || string(document.Content) != body || document.Revision != 1 {
		t.Fatalf("migration changed existing document: %+v", document)
	}
	block, err := s.BlockMetadata(ctx, strings.Repeat("f", 32))
	must(t, err)
	if block == nil || block.DocumentID != id {
		t.Fatal("migration lost block identity")
	}
	for i := 1; i <= pageSize+2; i++ {
		must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: fmt.Sprintf("%032x", i)}, Title: "Проект"}))
	}
	first, err := s.ListCollections(ctx, ListRequest{Search: "ПРОЕКТ"})
	must(t, err)
	next, err := s.ListCollections(ctx, ListRequest{Search: "ПРОЕКТ", After: first.Next})
	must(t, err)
	if len(first.Items) != pageSize || first.Next == "" || len(next.Items) != 2 || next.Next != "" {
		t.Fatal("incorrect collection pagination")
	}
	id = first.Items[0].ID
	for i := 1; i <= maxCollectionProperties; i++ {
		must(t, s.SaveProperty(ctx, PropertySaveRequest{Ref: Ref{ID: id, Revision: i}, PropertyID: fmt.Sprintf("%032x", 100+i), Name: fmt.Sprintf("Field %d", i), Kind: "text", Create: true}))
	}
	req := PropertySaveRequest{Ref: Ref{ID: id, Revision: maxCollectionProperties+1}, PropertyID: strings.Repeat("b", 32), Name: "Overflow", Kind: "text", Create: true}
	if err := s.SaveProperty(ctx, req); err == nil {
		t.Fatal("oversized schema accepted")
	}
	got, err := s.Collection(ctx, id)
	must(t, err)
	if got.Revision != maxCollectionProperties+1 || len(got.Properties) != maxCollectionProperties {
		t.Fatal("failed edit changed collection")
	}
}
