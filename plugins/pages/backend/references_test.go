package backend

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestDocumentReferenceProviders(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	doc, block, collection, record := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	content := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"` + block + `"},"content":[{"type":"text","text":"private body"}]}]}}`)
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc}, Title: "Project document", Content: content}))
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: collection}, Title: "Project collection"}))
	must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: collection, Revision: 1}, RecordID: record, Title: "Project record", BlockID: block}))
	for _, fixture := range []struct{ kind, id, action, resource, anchor string }{
		{"document", doc, ID + ".open", doc, ""},
		{"block", block, ID + ".open", doc, block},
		{"collection", collection, ID + ".collection-open", collection, ""},
		{"record", record, ID + ".open", recordEditorResource(record), ""},
	} {
		t.Run(fixture.kind, func(t *testing.T) {
			search := "PROJECT"
			if fixture.kind == "block" {
				search = "milo://" + ID + "/block/" + block
			}
			input, err := json.Marshal(map[string]string{"search": search})
			must(t, err)
			reply, err := searchReferences(fixture.kind)(s, ctx, input)
			must(t, err)
			var matches []referenceMatch
			must(t, json.Unmarshal(reply.Value, &matches))
			if len(matches) != 1 || matches[0].ID != fixture.id || reply.Action != nil || strings.Contains(string(reply.Value), "private body") {
				t.Fatalf("search: %s", reply.Value)
			}
			exact, err := s.referenceMatches(ctx, referenceSearch{Type: fixture.kind, Search: "milo://" + ID + "/" + fixture.kind + "/" + fixture.id})
			must(t, err)
			if len(exact) != 1 || exact[0].ID != fixture.id {
				t.Fatalf("exact: %+v", exact)
			}
			input, err = json.Marshal(map[string]string{"id": fixture.id})
			must(t, err)
			opened, err := openReference(fixture.kind)(s, ctx, input)
			must(t, err)
			if opened.Action == nil || opened.Action.ID != fixture.action || opened.Action.Args["resource"] != fixture.resource || opened.Action.Args["anchor"] != fixture.anchor {
				t.Fatalf("open: %+v", opened)
			}
		})
	}
	items, err := s.referenceMatches(ctx, referenceSearch{Type: "block", Search: "private body"})
	must(t, err)
	if len(items) != 0 {
		t.Fatal("body matched block search")
	}
	if _, err := openReference("record")(s, ctx, json.RawMessage(`{"id":"`+doc+`"}`)); err == nil {
		t.Fatal("wrong resource type resolved")
	}
	if _, err := searchReferences("record")(s, ctx, json.RawMessage(`{"search":" "}`)); err == nil {
		t.Fatal("empty search accepted")
	}
	must(t, s.DeleteRecord(ctx, RecordDeleteRequest{Ref: Ref{ID: collection, Revision: 2}, RecordID: record, RecordRevision: 1}))
	if _, err := openReference("record")(s, ctx, json.RawMessage(`{"id":"`+record+`"}`)); err == nil {
		t.Fatal("deleted record resolved")
	}
	items, err = s.referenceMatches(ctx, referenceSearch{Type: "record", Search: "Project"})
	must(t, err)
	if len(items) != 0 {
		t.Fatal("deleted record visible")
	}
	must(t, s.Delete(ctx, Ref{ID: doc, Revision: 1}))
	if _, err := openReference("block")(s, ctx, json.RawMessage(`{"id":"`+block+`"}`)); err == nil {
		t.Fatal("deleted document block resolved")
	}
}

func TestReferenceRecordSearchBoundedAcrossCollections(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	for group := 1; group <= 2; group++ {
		collection := fmt.Sprintf("%032x", group)
		must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: collection}, Title: "Collection"}))
		for i := 0; i < pageSize; i++ {
			id := fmt.Sprintf("%032x", 100*group+i)
			must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: collection, Revision: i+1}, RecordID: id, Title: "Match"}))
		}
	}
	items, err := s.referenceMatches(ctx, referenceSearch{Type: "record", Search: "match"})
	must(t, err)
	if len(items) != pageSize {
		t.Fatalf("unbounded search: %d", len(items))
	}
}
