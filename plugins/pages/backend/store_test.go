package backend

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const empty = `{"version":1,"content":{"type":"doc","content":[{"type":"paragraph"}]}}`

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestStoreRevisionPersistenceAndDeletion(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := openTest(t,ctx,dir)
	must(t, err)
	id := strings.Repeat("a", 32)
	content := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},"content":[{"type":"text","text":"private body"}]}]}}`)
	req := SaveRequest{Ref: Ref{ID: id}, Title: "  Project  ", Content: content}
	must(t, s.Save(ctx, req))
	if err := s.Save(ctx, req); err == nil {
		t.Fatal("duplicate create accepted")
	}
	got, err := s.Get(ctx, id)
	must(t, err)
	if got == nil || got.Revision != 1 || got.Title != "Project" || string(got.Content) != string(content) {
		t.Fatalf("document: %+v", got)
	}
	req.Revision, req.Title = 1, "Renamed"
	must(t, s.Save(ctx, req))
	if err := s.Save(ctx, req); err == nil {
		t.Fatal("stale update accepted")
	}
	if err := s.Delete(ctx, req.Ref); err == nil {
		t.Fatal("stale delete accepted")
	}
	must(t, s.Close())
	s, err = openTest(t,ctx,dir)
	must(t, err)
	defer s.Close()
	got, err = s.Get(ctx, id)
	must(t, err)
	if got == nil || got.Revision != 2 || got.Title != "Renamed" {
		t.Fatalf("reopened: %+v", got)
	}
	ref := protocol.ResourceRef{Owner: ID, Type: "document", ID: id}
	input, err := json.Marshal(ref)
	must(t, err)
	reply, err := s.ResolveKnowledge(ctx, input)
	must(t, err)
	var result protocol.ResourceLookup
	must(t, protocol.Decode(reply.Value, &result))
	if result.Status != "found" || result.Resource == nil || result.Resource.Title != "Renamed" ||
		result.Resource.Revision != "2" || strings.Contains(string(reply.Value), "private body") || reply.Action != nil {
		t.Fatalf("projection: %s", reply.Value)
	}
	must(t, s.Delete(ctx, Ref{ID: id, Revision: 2}))
	got, err = s.Get(ctx, id)
	must(t, err)
	if got != nil {
		t.Fatal("deleted document still visible")
	}
	req.Revision = 0
	if err := s.Save(ctx, req); err == nil {
		t.Fatal("deleted identity reused")
	}
	reply, err = s.ResolveKnowledge(ctx, input)
	must(t, err)
	result = protocol.ResourceLookup{}
	must(t, protocol.Decode(reply.Value, &result))
	if result.Status != "missing" || result.Resource != nil {
		t.Fatalf("missing projection: %s", reply.Value)
	}
	ref.Owner = "example.foreign"
	input, err = json.Marshal(ref)
	must(t, err)
	if _, err := s.ResolveKnowledge(ctx, input); err == nil {
		t.Fatal("foreign ref accepted")
	}
}

func TestListMetadataPagination(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	for i := 1; i <= pageSize+2; i++ {
		must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: fmt.Sprintf("%032x", i)}, Title: "Проект", Content: json.RawMessage(empty)}))
	}
	page, err := s.List(ctx, ListRequest{Search: "ПРОЕКТ"})
	must(t, err)
	if len(page.Items) != pageSize || page.Next == "" {
		t.Fatalf("first page: %+v", page)
	}
	next, err := s.List(ctx, ListRequest{Search: "ПРОЕКТ", After: page.Next})
	must(t, err)
	if len(next.Items) != 2 || next.Next != "" || next.Items[0].ID <= page.Items[pageSize-1].ID {
		t.Fatalf("next page: %+v", next)
	}
	must(t, s.Delete(ctx, page.Items[0].Ref))
	all, err := s.List(ctx, ListRequest{Search: "no match"})
	must(t, err)
	if len(all.Items) != 0 {
		t.Fatal("unmatched items")
	}
}
