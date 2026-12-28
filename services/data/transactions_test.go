package data

import (
	"errors"
	"strings"
	"testing"
)

func TestMultiCollectionTransactionAndTombstone(t *testing.T) {
	dir := t.TempDir()
	s, m := startService(t, dir)
	ctx := t.Context()
	id := func(v string) string { return strings.Repeat(v, 32) }
	a, b, r := ""+id("a"), id("b"), id("c")
	owner := "milo.user"
	for _, cid := range []string{a, b} {
		if _, err := s.CreateCollection(ctx, owner, cid, cid); err != nil {
			t.Fatal(err)
		}
	}
	batch := []CollectionMutation{
		{CollectionID: a, SchemaRevision: 1, Operations: []RecordMutation{{Kind: InsertRecord, ID: r}}},
		{CollectionID: b, SchemaRevision: 1, Operations: []RecordMutation{{Kind: PatchRecord, ID: r, Revision: 1, Values: RecordValues{id("d"): []byte("1")}}}},
	}
	if _, err := s.MutateCollections(ctx, owner, batch); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected rollback: %v", err)
	}
	if _, err := s.GetRecord(ctx, owner, a, r); !errors.Is(err, ErrNotFound) {
		t.Fatalf("partial commit: %v", err)
	}
	batch[1].Operations = []RecordMutation{{Kind: InsertRecord, ID: r}}
	if _, err := s.PreviewCollections(ctx, "other.plugin", batch); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if result, err := s.PreviewCollections(ctx, owner, batch); err != nil || len(result) != 2 {
		t.Fatal(result, err)
	}
	if _, err := s.GetRecord(ctx, owner, a, r); !errors.Is(err, ErrNotFound) {
		t.Fatal("preview persisted", err)
	}
	var changes int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM data_changes WHERE record_id=?", r).Scan(&changes); err != nil || changes != 0 {
		t.Fatal(changes, err)
	}
	if _, err := s.MutateCollections(ctx, owner, batch); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteRecord(ctx, owner, a, 1, r, 1); err != nil {
		t.Fatal(err)
	}
	if err := m.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	s, _ = startService(t, dir)
	if _, err := s.CreateRecord(ctx, owner, a, 1, r, nil); !errors.Is(err, ErrConflict) {
		t.Fatalf("reused identity: %v", err)
	}
	if _, err := s.GetRecord(ctx, owner, b, r); err != nil {
		t.Fatal(err)
	}
}
