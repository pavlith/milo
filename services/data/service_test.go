package data

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
)

func startService(t *testing.T, dir string) (*Service, *lifecycle.Manager) {
	t.Helper()
	s := New(dir)
	m := lifecycle.NewManager(slog.New(slog.DiscardHandler))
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

func TestCatalogPersistenceAndIsolation(t *testing.T) {
	dir := t.TempDir()
	s, m := startService(t, dir)
	ctx := t.Context()
	a, b, c := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	first, err := s.CreateCollection(ctx, "milo.user", a, " Contacts ")
	if err != nil || first.Name != "Contacts" || first.Revision != 1 {
		t.Fatalf("create: %+v, %v", first, err)
	}
	if _, err := s.CreateCollection(ctx, "milo.user", b, "contacts"); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate name: %v", err)
	}
	if _, err := s.CreateCollection(ctx, "milo.user", b, "Projects"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCollection(ctx, "test.plugin", c, "Contacts"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetCollection(ctx, "test.plugin", a); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-owner get: %v", err)
	}
	page, err := s.ListCollections(ctx, "milo.user", "", 1)
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != a || page.Next != a {
		t.Fatalf("first page: %+v, %v", page, err)
	}
	page, err = s.ListCollections(ctx, "milo.user", page.Next, 1)
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != b || page.Next != "" {
		t.Fatalf("second page: %+v, %v", page, err)
	}
	if err := m.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetCollection(ctx, "milo.user", a); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("read after stop: %v", err)
	}
	reopened, next := startService(t, dir)
	got, err := reopened.GetCollection(ctx, "milo.user", a)
	if err != nil || got != first {
		t.Fatalf("persisted: %+v, %v", got, err)
	}
	if err := next.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidCatalogRequests(t *testing.T) {
	s, m := startService(t, t.TempDir())
	ctx := t.Context()
	id := strings.Repeat("a", 32)
	for _, tc := range []struct{ owner, id, name string }{
		{"../bad", id, "Name"},
		{"milo.user", "bad", "Name"},
		{"milo.user", id, " "},
		{"milo.user", id, "a\nb"},
	} {
		if _, err := s.CreateCollection(ctx, tc.owner, tc.id, tc.name); !errors.Is(err, ErrInvalid) {
			t.Fatalf("invalid create: %v", err)
		}
	}
	if _, err := s.ListCollections(ctx, "milo.user", "", MaxPageSize+1); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unbounded page: %v", err)
	}
	if err := m.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}
