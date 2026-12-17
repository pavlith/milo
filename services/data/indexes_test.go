package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestIndexesAndFTS(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	id := func(v string) string { return strings.Repeat(v, 32) }
	owner, cid, fid, rid := "milo.user", id("a"), id("b"), id("c")
	if _, err := s.CreateCollection(ctx, owner, cid, "Search"); err != nil {
		t.Fatal(err)
	}
	fields := []Field{{ID: fid, Name: "Text", Kind: FieldText}}
	if _, err := s.ReplaceSchema(ctx, owner, cid, 1, "", fields); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, owner, cid, 2, rid, RecordValues{fid: json.RawMessage(`"hello world"`)}); err != nil {
		t.Fatal(err)
	}
	specs := []IndexSpec{{ID: id("d"), Kind: "unique", Fields: []string{fid}}, {ID: id("e"), Kind: "fts", Fields: []string{fid}}}
	if _, err := s.ReplaceIndexes(ctx, owner, cid, 2, specs); err != nil {
		t.Fatal(err)
	}
	find := func(rev int64, term string, want int) {
		t.Helper()
		got, err := s.QueryRecords(ctx, owner, cid, RecordQuery{SchemaRevision: rev, Limit: 10, Text: term})
		if err != nil || len(got.Items) != want {
			t.Fatalf("search %q: %+v %v", term, got, err)
		}
	}
	find(3, "hello", 1)
	if _, err := s.CreateRecord(ctx, owner, cid, 3, id("f"), RecordValues{fid: json.RawMessage(`"hello world"`)}); err == nil {
		t.Fatal("unique constraint missing")
	}
	if _, err := s.UpdateRecord(ctx, owner, cid, 3, rid, 1, RecordValues{fid: json.RawMessage(`"new text"`)}); err != nil {
		t.Fatal(err)
	}
	find(3, "hello", 0)
	find(3, "new", 1)
	fields = append(fields, Field{ID: id("9"), Name: "Other", Kind: FieldNumber})
	if _, err := s.ReplaceSchema(ctx, owner, cid, 3, "", fields); err != nil {
		t.Fatal(err)
	}
	find(4, "new", 1)
	if _, err := s.ReplaceSchema(ctx, owner, cid, 4, "", fields[1:]); !errors.Is(err, ErrUnsafeSchema) {
		t.Fatalf("indexed field: %v", err)
	}
	if err := s.DeleteRecord(ctx, owner, cid, 4, rid, 2); err != nil {
		t.Fatal(err)
	}
	find(4, "new", 0)
}
