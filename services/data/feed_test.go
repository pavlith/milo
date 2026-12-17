package data

import (
	"context"
	"github.com/pavlith/milo/core/lifecycle"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCommittedWakeAndDurableRetentionGap(t *testing.T) {
	var wakes atomic.Int64
	s := New(t.TempDir(), func() { wakes.Add(1) })
	m := lifecycle.NewManager(slog.New(slog.DiscardHandler))
	if err := m.Register(s.Definition()); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer m.Shutdown(context.Background())
	cid := strings.Repeat("a", 32)
	if _, err := s.CreateCollection(t.Context(), UserOwner, cid, "Feed"); err != nil {
		t.Fatal(err)
	}
	if wakes.Load() != 1 {
		t.Fatal("missing post-commit wake")
	}
	if _, err := s.CreateCollection(t.Context(), UserOwner, cid, "Again"); err == nil {
		t.Fatal("duplicate accepted")
	}
	if wakes.Load() != 1 {
		t.Fatal("rolled back transaction notified")
	}
	page, err := s.ListChanges(t.Context(), UserOwner, ChangeQuery{Limit: 10})
	if err != nil || len(page.Items) != 1 || page.Items[0].Actor != UserOwner {
		t.Fatalf("feed: %+v %v", page, err)
	}
	if err := s.AcknowledgeChanges(t.Context(), UserOwner, "test.consumer", 0); err != nil {
		t.Fatal(err)
	}
	if n, err := s.PruneChanges(t.Context(), UserOwner, time.Now().UnixMilli()); err != nil || n != 0 {
		t.Fatalf("pruned unacked %d %v", n, err)
	}
	if err := s.AcknowledgeChanges(t.Context(), UserOwner, "test.consumer", page.Next); err != nil {
		t.Fatal(err)
	}
	// Force old timestamps without waiting for wall time.
	if _, err := s.db.ExecContext(t.Context(), "UPDATE data_changes SET at=0"); err != nil {
		t.Fatal(err)
	}
	if n, err := s.PruneChanges(t.Context(), UserOwner, time.Now().UnixMilli()); err != nil || n != 1 {
		t.Fatalf("prune %d %v", n, err)
	}
	page, err = s.ListChanges(t.Context(), UserOwner, ChangeQuery{Limit: 10})
	if err != nil || !page.ResetRequired || page.PrunedThrough == 0 || page.Next != page.PrunedThrough {
		t.Fatalf("gap: %+v %v", page, err)
	}
	if cursor, err := s.ConsumerCursor(t.Context(), UserOwner, "test.consumer"); err != nil || cursor != page.Next {
		t.Fatalf("cursor %d %v", cursor, err)
	}
}
