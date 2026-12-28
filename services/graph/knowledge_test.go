package graph

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data"
)

func startService(t *testing.T, dir string) (*Service, *lifecycle.Manager) {
	t.Helper()
	catalog := data.New(dir)
	s, err := New(catalog)
	if err != nil {
		t.Fatal(err)
	}
	m := lifecycle.NewManager(slog.New(slog.DiscardHandler))
	if err := m.Register(catalog.Definition()); err != nil {
		t.Fatal(err)
	}
	if err := m.Register(s.Definition()); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := m.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return s, m
}

func TestOwnerProjectionLifecycle(t *testing.T) {
	dir := t.TempDir()
	ctx := t.Context()
	ref := protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: "1"}
	resource := Resource{Ref: ref, Title: "Title", Revision: "1"}
	resolver := func(context.Context, protocol.ResourceRef) (Resource, error) { return resource, nil }
	s, manager := startService(t, dir)
	scope := &lifecycle.Scope{}
	owner, err := s.AttachOwner(scope, ref.Owner, resolver)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AttachOwner(&lifecycle.Scope{}, ref.Owner, resolver); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("duplicate owner: %v", err)
	}
	if err := owner.Publish(ctx, resource); err != nil {
		t.Fatal(err)
	}
	foreign := resource
	foreign.Ref.Owner = "example.other"
	if err := owner.Publish(ctx, foreign); !errors.Is(err, ErrOwner) {
		t.Fatalf("foreign write: %v", err)
	}
	if _, err := owner.Projection(ctx, foreign.Ref); !errors.Is(err, ErrOwner) {
		t.Fatalf("foreign read: %v", err)
	}
	if err := owner.Remove(ctx, foreign.Ref); !errors.Is(err, ErrOwner) {
		t.Fatalf("foreign delete: %v", err)
	}
	if got, err := s.Resolve(ctx, ref); err != nil || got != resource {
		t.Fatalf("resolve: %+v %v", got, err)
	}
	if err := scope.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err := owner.Publish(ctx, resource); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("stale write: %v", err)
	}
	if _, err := s.Resolve(ctx, ref); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("inactive resolve: %v", err)
	}
	if err := manager.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, "knowledge", "knowledge.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("database permissions: %v", info.Mode().Perm())
	}

	reopened, _ := startService(t, dir)
	next, err := reopened.AttachOwner(&lifecycle.Scope{}, ref.Owner, func(context.Context, protocol.ResourceRef) (Resource, error) {
		return Resource{}, ErrNotFound
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := next.Projection(ctx, ref); err != nil || got != resource {
		t.Fatalf("reopened projection: %+v %v", got, err)
	}
	if _, err := reopened.Resolve(ctx, ref); !errors.Is(err, ErrNotFound) {
		t.Fatalf("must not return stale cache: %v", err)
	}
	if err := next.Remove(ctx, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := next.Projection(ctx, ref); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted projection: %v", err)
	}
}

func TestResolveRejectsStaleAndMismatchedProvider(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ref := protocol.ResourceRef{Owner: "example.notes", Type: "block", ID: "1"}
	scope := &lifecycle.Scope{}
	started := make(chan struct{})
	_, err := s.AttachOwner(scope, ref.Owner, func(ctx context.Context, ref protocol.ResourceRef) (Resource, error) {
		close(started)
		<-ctx.Done()
		return Resource{Ref: ref, Title: "stale"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := s.Resolve(t.Context(), ref)
		done <- err
	}()
	<-started
	if err := scope.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, ErrUnavailable) {
		t.Fatalf("stale resolution: %v", err)
	}
	_, err = s.AttachOwner(&lifecycle.Scope{}, ref.Owner, func(_ context.Context, ref protocol.ResourceRef) (Resource, error) {
		ref.ID = "other"
		return Resource{Ref: ref, Title: "wrong"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Resolve(t.Context(), ref); !errors.Is(err, ErrInvalid) {
		t.Fatalf("mismatched resource: %v", err)
	}
}
