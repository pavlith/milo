package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCommittedChanges(t *testing.T) {
	dir := t.TempDir()
	s, m := startService(t, dir)
	ctx := t.Context()
	id := func(v string) string { return strings.Repeat(v, 32) }
	owner, a, b, r, f := "milo.user", id("a"), id("b"), id("c"), id("d")
	for _, cid := range []string{a, b} {
		if _, err := s.CreateCollection(ctx, owner, cid, cid); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.ReplaceSchema(ctx, owner, a, 1, "", []Field{{ID: f, Name: "Private", Kind: FieldText}}); err != nil {
		t.Fatal(err)
	}
	before, err := s.ListChanges(ctx, owner, ChangeQuery{Limit: 100})
	if err != nil || len(before.Items) != 3 {
		t.Fatalf("before: %+v %v", before, err)
	}
	batch := []CollectionMutation{{CollectionID: a, SchemaRevision: 2, Operations: []RecordMutation{{Kind: InsertRecord, ID: r, Values: RecordValues{f: json.RawMessage(`"secret"`)}}}}, {CollectionID: b, SchemaRevision: 1, Operations: []RecordMutation{{Kind: RemoveRecord, ID: r, Revision: 1}}}}
	if _, err := s.MutateCollections(ctx, owner, batch); !errors.Is(err, ErrNotFound) {
		t.Fatalf("rollback: %v", err)
	}
	page, err := s.ListChanges(ctx, owner, ChangeQuery{After: before.Next, Limit: 100})
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("rollback event: %+v %v", page, err)
	}
	batch[1].Operations = []RecordMutation{{Kind: InsertRecord, ID: r}}
	if _, err := s.MutateCollections(ctx, owner, batch); err != nil {
		t.Fatal(err)
	}
	page, err = s.ListChanges(ctx, owner, ChangeQuery{After: before.Next, Limit: 100})
	if err != nil || len(page.Items) != 2 || page.Items[0].TransactionID != page.Items[1].TransactionID || len(page.Items[0].Fields) != 1 || page.Items[0].Fields[0] != f {
		t.Fatalf("committed: %+v %v", page, err)
	}
	raw, _ := json.Marshal(page)
	if strings.Contains(string(raw), "secret") {
		t.Fatal("value leaked")
	}
	if err := m.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	s, _ = startService(t, dir)
	page, err = s.ListChanges(ctx, owner, ChangeQuery{CollectionID: a, RecordID: r, Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].Kind != "record.create" {
		t.Fatalf("history: %+v %v", page, err)
	}
	foreign, err := s.ListChanges(ctx, "other.plugin", ChangeQuery{Limit: 10})
	if err != nil || len(foreign.Items) != 0 {
		t.Fatalf("foreign: %+v %v", foreign, err)
	}
}
