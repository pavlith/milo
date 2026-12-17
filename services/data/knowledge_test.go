package data

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
	knowledge "github.com/pavlith/milo/services/graph"
	"log/slog"
	"strings"
	"testing"
)

func TestKnowledgeUsesCanonicalLiveUserResources(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	cid, fid, rid, private := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	if _, err := s.CreateCollection(ctx, UserOwner, cid, "Knowledge"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceSchema(ctx, UserOwner, cid, 1, "", []Field{{ID: fid, Name: "Title", Kind: FieldText}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, UserOwner, cid, 2, rid, RecordValues{fid: json.RawMessage(`"Canonical record"`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCollection(ctx, "private.plugin", private, "Hidden"); err != nil {
		t.Fatal(err)
	}
	g := knowledge.New(t.TempDir())
	m := lifecycle.NewManager(slog.New(slog.DiscardHandler))
	if err := m.Register(g.Definition()); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer m.Shutdown(context.Background())
	var scope lifecycle.Scope
	defer scope.Close(context.Background())
	if err := s.RegisterKnowledge(&scope, g); err != nil {
		t.Fatal(err)
	}
	ref, _ := RecordReference(cid, rid)
	live, err := g.Resolve(ctx, ref)
	if err != nil || live.Title != "Canonical record" || live.Revision != "2:1" {
		t.Fatalf("resolve: %+v %v", live, err)
	}
	if _, err := g.Resolve(ctx, protocol.ResourceRef{Owner: RecordResourceOwner, Type: "collection", ID: private}); !errors.Is(err, knowledge.ErrNotFound) {
		t.Fatalf("private leak: %v", err)
	}
	if _, err := g.RefreshSearchContent(ctx, ref, func(protocol.ResourceRef) bool { return true }); err != nil {
		t.Fatal(err)
	}
	search, err := g.SearchFullText(ctx, "Canonical", 10, func(protocol.ResourceRef) bool { return true })
	if err != nil || len(search.Items) != 1 || search.Items[0].Resource.Ref != ref {
		t.Fatalf("search: %+v %v", search, err)
	}
	page, err := s.dataIndexChanges(ctx, protocol.IndexChangesRequest{})
	if err != nil || len(page.Items) != 2 || !page.ValidFor(RecordResourceOwner, protocol.IndexChangesRequest{}) {
		t.Fatalf("index feed %+v %v", page, err)
	}
	for _, item := range page.Items {
		if item.Ref.ID == private {
			t.Fatal("private index resource")
		}
	}
	if _, err := s.UpdateRecord(ctx, UserOwner, cid, 2, rid, 1, RecordValues{fid: json.RawMessage(`"Updated record"`)}); err != nil {
		t.Fatal(err)
	}
	updated, err := s.dataIndexChanges(ctx, protocol.IndexChangesRequest{Epoch: page.Epoch, After: page.Items[len(page.Items)-1].Sequence})
	if err != nil || len(updated.Items) != 1 || updated.Items[0].Ref != ref {
		t.Fatalf("incremental feed: %+v %v", updated, err)
	}
}
