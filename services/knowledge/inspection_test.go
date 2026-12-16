package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestInspectionUsesLiveAuthorizedSnapshot(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	a := protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: "a"}
	b := protocol.ResourceRef{Owner: "example.files", Type: "entry", ID: "b"}
	publishResource(t, s, b)
	calls := 0
	_, err := s.AttachProvider(&lifecycle.Scope{}, a.Owner,
		func(context.Context, protocol.ResourceRef) (Resource, error) {
			return Resource{Ref: a, Title: "A", Revision: "1"}, nil
		}, func(context.Context, protocol.ResourceRef) (protocol.ResourceRelations, error) {
			calls++
			return protocol.ResourceRelations{Source: a, Edges: []protocol.ResourceEdge{{Target: b, Kind: "references"}}}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	seedOnly := func(ref protocol.ResourceRef) bool { return ref == a }
	got, err := s.Inspect(ctx, a, false, seedOnly)
	if err != nil || !got.RelationsSupported || got.RelationsLoaded || calls != 0 || got.Resource.Ref != a {
		t.Fatalf("seed only: %+v %v", got, err)
	}
	if _, err := s.Inspect(ctx, a, true, seedOnly); !errors.Is(err, ErrOwner) {
		t.Fatalf("unauthorized target: %v", err)
	}
	got, err = s.Inspect(ctx, a, true, func(protocol.ResourceRef) bool { return true })
	if err != nil || !got.RelationsLoaded || len(got.Outgoing) != 1 || got.Outgoing[0].Resource.Ref != b {
		t.Fatalf("live snapshot: %+v %v", got, err)
	}
	got, err = s.Inspect(ctx, b, true, func(ref protocol.ResourceRef) bool { return ref == b })
	if err != nil || got.RelationsSupported || got.RelationsLoaded || len(got.Outgoing) != 0 {
		t.Fatalf("resolve-only provider: %+v %v", got, err)
	}
}
