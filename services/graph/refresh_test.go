package graph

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

func TestIndexExcludedResourceRemainsDirectlyResolvable(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	ref := protocol.ResourceRef{Owner: "example.notes", Type: "document", ID: "body"}
	resource := Resource{Ref: ref, Title: "Project body", Revision: "1"}
	_, err := s.AttachOwner(&lifecycle.Scope{}, ref.Owner, func(context.Context, protocol.ResourceRef) (Resource, error) {
		return resource, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Refresh(ctx, ref); err != nil {
		t.Fatal(err)
	}
	resource.IndexExcluded = true
	allow := func(protocol.ResourceRef) bool { return true }
	titles, err := s.SearchTitles(ctx, "project", 10, allow)
	if err != nil || len(titles.Items) != 0 {
		t.Fatalf("indexed title leaked: %+v %v", titles, err)
	}
	fullText, err := s.SearchFullText(ctx, "project", 10, allow)
	if err != nil || len(fullText.Items) != 0 {
		t.Fatalf("indexed full-text match leaked: %+v %v", fullText, err)
	}
	graph, err := s.GlobalGraph(ctx, "", allow)
	if err != nil || len(graph.Nodes) != 0 {
		t.Fatalf("indexed node leaked: %+v %v", graph, err)
	}
	if _, err := s.RefreshSearchContent(ctx, ref, allow); !errors.Is(err, ErrNotFound) {
		t.Fatalf("index refresh: %v", err)
	}
	if _, err := s.store.get(ctx, ref); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old index entry retained: %v", err)
	}
	if got, err := s.Resolve(ctx, ref); err != nil || got != resource {
		t.Fatalf("direct resolution failed: %+v %v", got, err)
	}
}
