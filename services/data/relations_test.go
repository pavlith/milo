package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestRecordRelations(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	id := func(v string) string { return strings.Repeat(v, 32) }
	owner, a, b, f, r1, r2 := "milo.user", id("a"), id("b"), id("c"), id("d"), id("e")
	for _, cid := range []string{a, b} {
		if _, err := s.CreateCollection(ctx, owner, cid, cid); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.ReplaceSchema(ctx, owner, a, 1, "", []Field{{ID: f, Name: "Target", Kind: FieldReference}}); err != nil {
		t.Fatal(err)
	}
	ref, err := RecordReference(b, r2)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(ref.URI())
	values := RecordValues{f: raw}
	if _, err := s.CreateRecord(ctx, owner, a, 2, r1, values); !errors.Is(err, ErrRelation) {
		t.Fatalf("missing target: %v", err)
	}
	batch := []CollectionMutation{
		{CollectionID: a, SchemaRevision: 2, Operations: []RecordMutation{{Kind: InsertRecord, ID: r1, Values: values}}},
		{CollectionID: b, SchemaRevision: 1, Operations: []RecordMutation{{Kind: InsertRecord, ID: r2}}},
	}
	if _, err := s.MutateCollections(ctx, owner, batch); err != nil {
		t.Fatal(err)
	}
	out, err := s.ListRecordRelations(ctx, owner, a, r1, 0, 10)
	if err != nil || len(out.Items) != 1 || out.Items[0].Target != ref {
		t.Fatalf("outgoing: %+v %v", out, err)
	}
	back, err := s.ListBacklinks(ctx, owner, ref, 0, 10)
	if err != nil || len(back.Items) != 1 || back.Items[0].RecordID != r1 {
		t.Fatalf("backlinks: %+v %v", back, err)
	}
	if err := s.DeleteRecord(ctx, owner, b, 1, r2, 1); !errors.Is(err, ErrRelation) {
		t.Fatalf("referenced delete: %v", err)
	}
	if _, err := s.ListBacklinks(ctx, "other.plugin", ref, 0, 10); !errors.Is(err, ErrRelation) {
		t.Fatalf("foreign backlinks: %v", err)
	}
	batch = []CollectionMutation{
		{CollectionID: b, SchemaRevision: 1, Operations: []RecordMutation{{Kind: RemoveRecord, ID: r2, Revision: 1}}},
		{CollectionID: a, SchemaRevision: 2, Operations: []RecordMutation{{Kind: PatchRecord, ID: r1, Revision: 1, Values: RecordValues{f: json.RawMessage("null")}}}},
	}
	if _, err := s.MutateCollections(ctx, owner, batch); err != nil {
		t.Fatal(err)
	}
	out, err = s.ListRecordRelations(ctx, owner, a, r1, 0, 10)
	if err != nil || len(out.Items) != 0 {
		t.Fatalf("unlink: %+v %v", out, err)
	}
}
