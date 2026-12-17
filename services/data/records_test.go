package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestRecordCRUDAndBatch(t *testing.T) {
	dir := t.TempDir()
	s, m := startService(t, dir)
	ctx := t.Context()
	id := func(c string) string { return strings.Repeat(c, 32) }
	owner, cid, name, active := "milo.user", id("a"), id("b"), id("c")
	a, b, c := id("d"), id("e"), id("f")
	if _, err := s.CreateCollection(ctx, owner, cid, "Records"); err != nil {
		t.Fatal(err)
	}
	fields := []Field{{ID: name, Name: "Name", Kind: FieldText, Required: true}, {ID: active, Name: "Active", Kind: FieldCheckbox}}
	if _, err := s.ReplaceSchema(ctx, owner, cid, 1, "", fields); err != nil {
		t.Fatal(err)
	}
	values := RecordValues{name: json.RawMessage(`"Alice"`), active: json.RawMessage("false")}
	r, err := s.CreateRecord(ctx, owner, cid, 2, a, values)
	if err != nil || r.Revision != 1 || string(r.Values[active]) != "false" {
		t.Fatalf("create: %+v %v", r, err)
	}
	if _, err := s.CreateRecord(ctx, owner, cid, 2, a, values); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate: %v", err)
	}
	if _, err := s.CreateRecord(ctx, owner, cid, 2, b, nil); !errors.Is(err, ErrValue) {
		t.Fatalf("required: %v", err)
	}
	if _, err := s.GetRecord(ctx, "other.plugin", cid, a); !errors.Is(err, ErrNotFound) {
		t.Fatalf("owner: %v", err)
	}
	if _, err := s.UpdateRecord(ctx, owner, cid, 1, a, 1, values); !errors.Is(err, ErrRevision) {
		t.Fatalf("schema: %v", err)
	}
	r, err = s.UpdateRecord(ctx, owner, cid, 2, a, 1, RecordValues{active: json.RawMessage("null")})
	if err != nil || r.Revision != 2 || string(r.Values[name]) != `"Alice"` || string(r.Values[active]) != "null" {
		t.Fatalf("patch: %+v %v", r, err)
	}
	if err := s.DeleteRecord(ctx, owner, cid, 2, a, 1); !errors.Is(err, ErrRecordRevision) {
		t.Fatalf("stale: %v", err)
	}
	if _, err := s.MutateRecords(ctx, owner, cid, 2, []RecordMutation{
		{Kind: InsertRecord, ID: b, Values: values},
		{Kind: PatchRecord, ID: a, Revision: 1, Values: values},
	}); !errors.Is(err, ErrRecordRevision) {
		t.Fatalf("batch: %v", err)
	}
	if _, err := s.GetRecord(ctx, owner, cid, b); !errors.Is(err, ErrNotFound) {
		t.Fatalf("partial commit: %v", err)
	}
	if _, err := s.MutateRecords(ctx, owner, cid, 2, []RecordMutation{
		{Kind: InsertRecord, ID: b, Values: values}, {Kind: InsertRecord, ID: c, Values: values},
	}); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListRecords(ctx, owner, cid, "", 2)
	if err != nil || len(page.Items) != 2 || page.Next != b || page.SchemaRevision != 2 {
		t.Fatalf("page: %+v %v", page, err)
	}
	page, err = s.ListRecords(ctx, owner, cid, page.Next, 2)
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != c || page.Next != "" {
		t.Fatalf("next: %+v %v", page, err)
	}
	if err := s.DeleteRecord(ctx, owner, cid, 2, b, 1); err != nil {
		t.Fatal(err)
	}
	if err := m.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	reopened, _ := startService(t, dir)
	got, err := reopened.GetRecord(ctx, owner, cid, a)
	if err != nil || got.Revision != 2 || string(got.Values[name]) != `"Alice"` {
		t.Fatalf("persisted: %+v %v", got, err)
	}
	if _, err := reopened.GetRecord(ctx, owner, cid, b); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted: %v", err)
	}
}

func TestRecordRejectsUnknownFieldAndDuplicateBatchIDs(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	cid, rid, fid := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	if _, err := s.CreateCollection(ctx, "milo.user", cid, "Empty"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, "milo.user", cid, 1, rid, RecordValues{fid: json.RawMessage("1")}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := s.MutateRecords(ctx, "milo.user", cid, 1, []RecordMutation{{Kind: InsertRecord, ID: rid}, {Kind: InsertRecord, ID: rid}}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, "milo.user", cid, 1, rid, nil); err != nil {
		t.Fatal(err)
	}
}
