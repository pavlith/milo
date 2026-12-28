package backend

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestViewKnowledgeLifecycle(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	ref := func(kind, digit string) protocol.ResourceRef {
		return protocol.ResourceRef{Owner: ID, Type: kind, ID: strings.Repeat(digit, 32)}
	}
	collection, view, doc, block, other := ref("collection", "a"), ref("view", "b"), ref("document", "c"), ref("block", "d"), ref("collection", "e")
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: collection.ID}, Title: "Projects"}))
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: other.ID}, Title: "Other"}))
	req := ViewSaveRequest{ViewReadRequest: ViewReadRequest{Ref: Ref{ID: collection.ID, Revision: 1}, ViewID: view.ID}, Title: "Active projects", Config: CollectionViewConfig{Version: 1, Layout: "table"}}
	raw := func(owner protocol.ResourceRef) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"collectionEmbed","attrs":{"blockId":%q,"collectionId":%q,"viewId":%q}}]}}`, block.ID, owner.ID, view.ID))
	}
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID}, Title: "Dashboard", Content: raw(collection)}))
	lookup := func(target protocol.ResourceRef) protocol.ResourceLookup {
		t.Helper()
		reply, err := s.ResolveKnowledge(ctx, relationInput(t, target))
		must(t, err)
		var got protocol.ResourceLookup
		must(t, protocol.Decode(reply.Value, &got))
		if !got.ValidFor(target) {
			t.Fatalf("invalid lookup: %+v", got)
		}
		return got
	}
	check := func(target protocol.ResourceRef, want ...protocol.ResourceEdge) {
		t.Helper()
		got := readDocumentRelations(t, s, target).Edges
		if len(got) != len(want) {
			t.Fatalf("edges for %s: %+v, want %+v", target.URI(), got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("edges: %+v, want %+v", got, want)
			}
		}
	}
	embed := protocol.ResourceEdge{Target: collection, Kind: "embeds"}
	uses := protocol.ResourceEdge{Target: view, Kind: "uses-view"}
	check(block, embed)
	before := lookup(block).Resource.Revision
	if got := lookup(view); got.Status != "missing" {
		t.Fatalf("uncreated view: %+v", got)
	}
	must(t, s.SaveView(ctx, req))
	check(collection, protocol.ResourceEdge{Target: view, Kind: "has-view"})
	check(block, embed, uses)
	check(view)
	current := lookup(block).Resource.Revision
	if current == before {
		t.Fatal("view creation failed to invalidate embed snapshot")
	}
	page := func(revision string) error {
		input, err := json.Marshal(protocol.ResourceRelationRequest{Source: block, Revision: revision})
		must(t, err)
		_, err = s.KnowledgeRelationPage(ctx, input)
		return err
	}
	if err := page(before); err == nil {
		t.Fatal("stale embed page accepted")
	}
	must(t, page(current))
	got := lookup(view)
	if got.Resource.Title != "Active projects" || got.Resource.Revision != "1" {
		t.Fatalf("view: %+v", got)
	}
	matches, err := s.referenceMatches(ctx, referenceSearch{Type: "view", Search: "ACTIVE"})
	must(t, err)
	if len(matches) != 1 || matches[0].ID != view.ID {
		t.Fatalf("search: %+v", matches)
	}
	_, action, err := s.referenceTarget(ctx, "view", view.ID)
	must(t, err)
	if action == nil || action.ID != ID+".collection-open" || action.Args["resource"] != collection.ID || action.Args["anchor"] != "view:"+view.ID {
		t.Fatalf("open: %+v", action)
	}
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID, Revision: 1}, Title: "Dashboard", Content: raw(other)}))
	check(block, protocol.ResourceEdge{Target: other, Kind: "embeds"})
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID, Revision: 2}, Title: "Dashboard", Content: raw(collection)}))
	current = lookup(block).Resource.Revision
	req.Ref.Revision = 2
	req.ViewRevision = 1
	req.Title = "Renamed"
	must(t, s.SaveView(ctx, req))
	if got := lookup(view); got.Resource.Title != "Renamed" || got.Resource.Revision != "2" {
		t.Fatalf("rename: %+v", got)
	}
	must(t, s.DeleteView(ctx, ViewDeleteRequest{ViewReadRequest: ViewReadRequest{Ref: Ref{ID: collection.ID, Revision: 3}, ViewID: view.ID}, ViewRevision: 2}))
	check(collection)
	check(block, embed)
	if got := lookup(view); got.Status != "missing" {
		t.Fatalf("deleted view: %+v", got)
	}
	if err := page(current); err == nil {
		t.Fatal("deleted view left stale page valid")
	}
	if _, err := s.KnowledgeRelations(ctx, relationInput(t, view)); err == nil {
		t.Fatal("deleted view returned relations")
	}
	matches, err = s.referenceMatches(ctx, referenceSearch{Type: "view", Search: view.URI()})
	must(t, err)
	if len(matches) != 0 {
		t.Fatal("deleted view searchable")
	}
}
