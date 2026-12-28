package graph

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
)

func TestKnowledgeUsesCanonicalLiveUserResources(t *testing.T) {
	s := data.New(t.TempDir())
	m := lifecycle.NewManager(slog.New(slog.DiscardHandler))
	g, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Register(s.Definition()); err != nil {
		t.Fatal(err)
	}
	if err := m.Register(g.Definition()); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer m.Shutdown(context.Background())
	ctx := t.Context()
	cid, fid, rid, private := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	if _, err := s.CreateCollection(ctx, data.UserOwner, cid, "Knowledge"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceSchema(ctx, data.UserOwner, cid, 1, "", []data.Field{{ID: fid, Name: "Title", Kind: data.FieldText}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, data.UserOwner, cid, 2, rid, data.RecordValues{fid: json.RawMessage(`"Canonical record"`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCollection(ctx, "private.plugin", private, "Hidden"); err != nil {
		t.Fatal(err)
	}
	ref, _ := data.RecordReference(cid, rid)
	live, err := g.Resolve(ctx, ref)
	if err != nil || live.Title != "Canonical record" || live.Revision != "2:1" {
		t.Fatalf("resolve: %+v %v", live, err)
	}
	if _, err := g.Resolve(ctx, protocol.ResourceRef{Owner: data.RecordResourceOwner, Type: "collection", ID: private}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("private leak: %v", err)
	}
	if _, err := g.RefreshSearchContent(ctx, ref, func(protocol.ResourceRef) bool { return true }); err != nil {
		t.Fatal(err)
	}
	search, err := g.SearchFullText(ctx, "Canonical", 10, func(protocol.ResourceRef) bool { return true })
	if err != nil || len(search.Items) != 1 || search.Items[0].Resource.Ref != ref {
		t.Fatalf("search: %+v %v", search, err)
	}
	page, err := s.IndexChanges(ctx, protocol.IndexChangesRequest{})
	if err != nil || len(page.Items) != 2 || !page.ValidFor(data.RecordResourceOwner, protocol.IndexChangesRequest{}) {
		t.Fatalf("index feed %+v %v", page, err)
	}
	for _, item := range page.Items {
		if item.Ref.ID == private {
			t.Fatal("private index resource")
		}
	}
	if _, err := s.UpdateRecord(ctx, data.UserOwner, cid, 2, rid, 1, data.RecordValues{fid: json.RawMessage(`"Updated record"`)}); err != nil {
		t.Fatal(err)
	}
	updated, err := s.IndexChanges(ctx, protocol.IndexChangesRequest{Epoch: page.Epoch, After: page.Items[len(page.Items)-1].Sequence})
	if err != nil || len(updated.Items) != 1 || updated.Items[0].Ref != ref {
		t.Fatalf("incremental feed: %+v %v", updated, err)
	}
}
