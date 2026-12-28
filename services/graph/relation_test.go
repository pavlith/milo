package graph

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func publishResource(t *testing.T, s *Service, ref protocol.ResourceRef) *Owner {
	t.Helper()
	r := Resource{Ref: ref, Title: ref.ID, Revision: "1"}
	scope := &lifecycle.Scope{}
	t.Cleanup(func() {
		if err := scope.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	owner, err := s.AttachOwner(scope, ref.Owner, func(context.Context, protocol.ResourceRef) (Resource, error) { return r, nil })
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.Publish(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	return owner
}

func TestRelationsOwnershipAndPagination(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	a := protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: "a"}
	b := protocol.ResourceRef{Owner: "example.files", Type: "file", ID: "b"}
	owner := publishResource(t, s, a)
	other := publishResource(t, s, b)
	r := Relation{Source: a, Target: b, Kind: "references"}
	if err := other.Link(ctx, r); !errors.Is(err, ErrOwner) {
		t.Fatalf("foreign link: %v", err)
	}
	if err := other.Unlink(ctx, r); !errors.Is(err, ErrOwner) {
		t.Fatalf("foreign unlink: %v", err)
	}
	missing := r
	missing.Target.ID = "missing"
	if err := owner.Link(ctx, missing); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing endpoint: %v", err)
	}
	self := r
	self.Target = a
	if err := owner.Link(ctx, self); !errors.Is(err, ErrInvalid) {
		t.Fatalf("self link: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := owner.Link(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	second := r
	second.Kind = "related"
	if err := owner.Link(ctx, second); err != nil {
		t.Fatal(err)
	}
	page, err := s.Relations(ctx, a, Outgoing, 0, 1)
	if err != nil || len(page.Items) != 1 || page.Items[0] != r || page.Next <= 0 {
		t.Fatalf("first page: %+v %v", page, err)
	}
	last, err := s.Relations(ctx, a, Outgoing, page.Next, 1)
	if err != nil || len(last.Items) != 1 || last.Items[0] != second || last.Next != 0 {
		t.Fatalf("last page: %+v %v", last, err)
	}
	backlinks, err := s.Relations(ctx, b, Incoming, 0, MaxRelationPage)
	if err != nil || len(backlinks.Items) != 2 || backlinks.Items[0] != r {
		t.Fatalf("backlinks: %+v %v", backlinks, err)
	}
	if err := owner.Unlink(ctx, r); err != nil {
		t.Fatal(err)
	}
	if err := owner.Unlink(ctx, r); err != nil {
		t.Fatal(err)
	}
	if err := other.Remove(ctx, b); err != nil {
		t.Fatal(err)
	}
	empty, err := s.Relations(ctx, a, Outgoing, 0, 10)
	if err != nil || len(empty.Items) != 0 {
		t.Fatalf("cascade: %+v %v", empty, err)
	}
	if _, err := s.Relations(ctx, a, Outgoing, 0, MaxRelationPage+1); !errors.Is(err, ErrInvalid) {
		t.Fatalf("oversized page: %v", err)
	}
}

func TestRelationPersistence(t *testing.T) {
	dir := t.TempDir()
	ctx := t.Context()
	legacy, err := local.OpenSQLite(ctx, filepath.Join(dir, "knowledge"), "knowledge.sqlite", schema+relationSchema+searchSchema+indexingSchema)
	if err != nil {
		t.Fatal(err)
	}
	a := protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: "old"}
	b := protocol.ResourceRef{Owner: "example.files", Type: "file", ID: "new"}
	if _, err := legacy.ExecContext(ctx, "INSERT INTO resources VALUES(?,?,?,?,?)", a.Owner, a.Type, a.ID, "Existing title", "1"); err != nil {
		legacy.Close()
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	s, manager := startService(t, dir)
	owner, err := s.AttachOwner(&lifecycle.Scope{}, a.Owner, func(context.Context, protocol.ResourceRef) (Resource, error) {
		return Resource{Ref: a, Title: "Existing title", Revision: "1"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := owner.Projection(ctx, a); err != nil || got.Title != "Existing title" {
		t.Fatalf("reopened projection: %+v %v", got, err)
	}
	publishResource(t, s, b)
	r := Relation{Source: a, Target: b, Kind: "references"}
	if err := owner.Link(ctx, r); err != nil {
		t.Fatal(err)
	}
	if err := manager.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	reopened, _ := startService(t, dir)
	page, err := reopened.Relations(ctx, b, Incoming, 0, 10)
	if err != nil || len(page.Items) != 1 || page.Items[0] != r {
		t.Fatalf("persisted edge: %+v %v", page, err)
	}
	if _, err := reopened.Resolve(ctx, a); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("index must not grant live access: %v", err)
	}
	if err := owner.Link(ctx, r); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("stale owner: %v", err)
	}
}
