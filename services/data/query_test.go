package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestQueryRecords(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	id := func(v string) string { return strings.Repeat(v, 32) }
	owner, cid, name, score, tags := "milo.user", id("a"), id("b"), id("c"), id("d")
	if _, err := s.CreateCollection(ctx, owner, cid, "Query"); err != nil {
		t.Fatal(err)
	}
	fields := []Field{{ID: name, Name: "Name", Kind: FieldText}, {ID: score, Name: "Score", Kind: FieldNumber}, {ID: tags, Name: "Tags", Kind: FieldMultiSelect, Options: []string{"x", "y"}}}
	if _, err := s.ReplaceSchema(ctx, owner, cid, 1, "", fields); err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct{ id, name, score, tags string }{{"1", "Alice", "null", `["x"]`}, {"2", "Bob", "2", `["x"]`}, {"3", "Alfred", "2", `["y"]`}, {"4", "Alicia", "3", `["x"]`}} {
		if _, err := s.CreateRecord(ctx, owner, cid, 2, id(v.id), RecordValues{name: json.RawMessage(`"` + v.name + `"`), score: json.RawMessage(v.score), tags: json.RawMessage(v.tags)}); err != nil {
			t.Fatal(err)
		}
	}
	q := RecordQuery{SchemaRevision: 2, Limit: 1, Count: true, Fields: []string{name}, Sort: []SortField{{FieldID: score, Descending: true}}, Filter: &Filter{Op: "and", Children: []Filter{{Op: "startsWith", FieldID: name, Value: json.RawMessage(`"Al"`)}, {Op: "has", FieldID: tags, Value: json.RawMessage(`"x"`)}}}}
	r, err := s.QueryRecords(ctx, owner, cid, q)
	if err != nil || len(r.Items) != 1 || r.Items[0].ID != id("4") || r.Next != id("4") || r.Total == nil || *r.Total != 2 || len(r.Items[0].Values) != 1 {
		t.Fatalf("first: %+v %v", r, err)
	}
	q.After = r.Next
	r, err = s.QueryRecords(ctx, owner, cid, q)
	if err != nil || len(r.Items) != 1 || r.Items[0].ID != id("1") || r.Next != "" {
		t.Fatalf("second: %+v %v", r, err)
	}
	q.Filter = nil
	q.After = ""
	q.Limit = 2
	r, err = s.QueryRecords(ctx, owner, cid, q)
	if err != nil || len(r.Items) != 2 || r.Items[1].ID != id("2") {
		t.Fatalf("tie: %+v %v", r, err)
	}
	q.After = r.Next
	r, err = s.QueryRecords(ctx, owner, cid, q)
	if err != nil || len(r.Items) != 2 || r.Items[0].ID != id("3") || r.Items[1].ID != id("1") {
		t.Fatalf("tie page: %+v %v", r, err)
	}
	q.After = ""
	q.Filter = &Filter{Op: "raw", FieldID: name, Value: json.RawMessage(`"1=1"`)}
	if _, err := s.QueryRecords(ctx, owner, cid, q); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	q.Filter = nil
	q.SchemaRevision = 1
	if _, err := s.QueryRecords(ctx, owner, cid, q); !errors.Is(err, ErrRevision) {
		t.Fatal(err)
	}
}
