package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestRefreshReconcilesOnlyAuthoritativeMissing(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	ref := protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: "1"}
	resource := Resource{Ref: ref, Title: "First", Revision: "1"}
	var failure error
	scope := &lifecycle.Scope{}
	owner, err := s.AttachOwner(scope, ref.Owner, func(context.Context, protocol.ResourceRef) (Resource, error) {
		return resource, failure
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Refresh(ctx, ref); err != nil {
		t.Fatal(err)
	}
	resource.Title, resource.Revision = "Updated", "2"
	if _, err := s.Refresh(ctx, ref); err != nil {
		t.Fatal(err)
	}
	if got, err := owner.Projection(ctx, ref); err != nil || got != resource {
		t.Fatalf("refresh: %+v %v", got, err)
	}
	otherRef := protocol.ResourceRef{Owner: "example.files", Type: "file", ID: "2"}
	publishResource(t, s, otherRef)
	edge := Relation{Source: ref, Target: otherRef, Kind: "references"}
	if err := owner.Link(ctx, edge); err != nil {
		t.Fatal(err)
	}
	failure = ErrUnavailable
	if _, err := s.Refresh(ctx, ref); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("transient error: %v", err)
	}
	if got, err := owner.Projection(ctx, ref); err != nil || got != resource {
		t.Fatalf("transient failure removed projection: %+v %v", got, err)
	}
	failure = ErrNotFound
	if _, err := s.Refresh(ctx, ref); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := owner.Projection(ctx, ref); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing projection retained: %v", err)
	}
	page, err := s.Relations(ctx, otherRef, Incoming, 0, 10)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("missing endpoint links retained: %+v %v", page, err)
	}
}
