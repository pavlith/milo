package knowledge

import (
	"context"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestBacklinksVerifyDomainEdges(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	a := protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: "a"}
	b := protocol.ResourceRef{Owner: "example.files", Type: "entry", ID: "b"}
	publishResource(t, s, b)
	title := "Old title"
	edges := []protocol.ResourceEdge{{Target: b, Kind: "references"}}
	scope := &lifecycle.Scope{}
	_, err := s.AttachProvider(scope, a.Owner,
		func(context.Context, protocol.ResourceRef) (Resource, error) {
			return Resource{Ref: a, Title: title}, nil
		},
		func(context.Context, protocol.ResourceRef) (protocol.ResourceRelations, error) {
			return protocol.ResourceRelations{Source: a, Edges: edges}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	allow := func(protocol.ResourceRef) bool { return true }
	if err := s.RefreshRelations(ctx, a, allow); err != nil {
		t.Fatal(err)
	}
	title = "Live title"
	page, err := s.Backlinks(ctx, b, 0, allow)
	if err != nil || len(page.Items) != 1 || page.Items[0].Resource.Title != title || page.Incomplete {
		t.Fatalf("live backlink: %+v %v", page, err)
	}
	page, err = s.Backlinks(ctx, b, 0, func(ref protocol.ResourceRef) bool { return ref == b })
	if err != nil || len(page.Items) != 0 || !page.Incomplete {
		t.Fatalf("unauthorized source: %+v %v", page, err)
	}
	edges = []protocol.ResourceEdge{}
	page, err = s.Backlinks(ctx, b, 0, allow)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("stale edge disclosed: %+v %v", page, err)
	}
	// An index candidate remains until its own source refreshes.
	candidates, err := s.Relations(ctx, b, Incoming, 0, 10)
	if err != nil || len(candidates.Items) != 1 {
		t.Fatalf("read modified index: %+v %v", candidates, err)
	}
	if err := scope.Close(ctx); err != nil {
		t.Fatal(err)
	}
	page, err = s.Backlinks(ctx, b, 0, allow)
	if err != nil || len(page.Items) != 0 || !page.Incomplete {
		t.Fatalf("inactive source: %+v %v", page, err)
	}
}
