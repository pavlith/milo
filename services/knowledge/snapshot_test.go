package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestRefreshRelationsReplacesOnlyProjectedEdges(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	a := protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: "a"}
	b := protocol.ResourceRef{Owner: "example.files", Type: "entry", ID: "b"}
	target := publishResource(t, s, b)
	edges := []protocol.ResourceEdge{{Target: b, Kind: "references"}}
	owner, err := s.AttachProvider(&lifecycle.Scope{}, a.Owner,
		func(context.Context, protocol.ResourceRef) (Resource, error) {
			return Resource{Ref: a, Title: "A", Revision: "1"}, nil
		}, func(context.Context, protocol.ResourceRef) (protocol.ResourceRelations, error) {
			return protocol.ResourceRelations{Source: a, Edges: edges}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	allow := func(protocol.ResourceRef) bool { return true }
	if err := s.RefreshRelations(ctx, a, allow); err != nil {
		t.Fatal(err)
	}
	manual := Relation{Source: a, Target: b, Kind: "manual"}
	if err := owner.Link(ctx, manual); err != nil {
		t.Fatal(err)
	}
	page, err := s.Relations(ctx, b, Incoming, 0, 10)
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("initial backlinks: %+v %v", page, err)
	}
	if err := s.RefreshRelations(ctx, a, func(ref protocol.ResourceRef) bool { return ref == a }); !errors.Is(err, ErrOwner) {
		t.Fatalf("denied target: %v", err)
	}
	edges = nil
	if err := s.RefreshRelations(ctx, a, allow); !errors.Is(err, ErrInvalid) {
		t.Fatalf("partial snapshot: %v", err)
	}
	page, err = s.Relations(ctx, b, Incoming, 0, 10)
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("failed refresh changed edges: %+v %v", page, err)
	}
	edges = []protocol.ResourceEdge{}
	if err := s.RefreshRelations(ctx, a, allow); err != nil {
		t.Fatal(err)
	}
	page, err = s.Relations(ctx, b, Incoming, 0, 10)
	if err != nil || len(page.Items) != 1 || page.Items[0] != manual {
		t.Fatalf("replacement removed manual edge: %+v %v", page, err)
	}
	if err := target.Remove(ctx, b); err != nil {
		t.Fatal(err)
	}
	page, err = s.Relations(ctx, a, Outgoing, 0, 10)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("cascade: %+v %v", page, err)
	}
}
