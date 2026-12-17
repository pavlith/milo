package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestSavedViews(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	id := func(v string) string { return strings.Repeat(v, 32) }
	owner, cid, fid, rid, vid := "milo.user", id("a"), id("b"), id("c"), id("d")
	if _, err := s.CreateCollection(ctx, owner, cid, "Views"); err != nil {
		t.Fatal(err)
	}
	fields := []Field{{ID: fid, Name: "Status", Kind: FieldSelect, Options: []string{"open", "done"}}}
	if _, err := s.ReplaceSchema(ctx, owner, cid, 1, "", fields); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, owner, cid, 2, rid, RecordValues{fid: json.RawMessage(`"open"`)}); err != nil {
		t.Fatal(err)
	}
	v := ViewSpec{ID: vid, Name: "Board", Kind: "board", GroupField: fid, Query: SavedQuery{Filter: &Filter{Op: "eq", FieldID: fid, Value: json.RawMessage(`"open"`)}, Fields: []string{}}}
	catalog, err := s.ReplaceViews(ctx, owner, cid, 2, []ViewSpec{v})
	if err != nil || catalog.SchemaRevision != 3 || len(catalog.Views) != 1 || !catalog.Views[0].Valid {
		t.Fatalf("save: %+v %v", catalog, err)
	}
	page, err := s.QueryView(ctx, owner, cid, vid, 3, "", 10)
	if err != nil || len(page.Items) != 1 || len(page.Items[0].Values) != 0 {
		t.Fatalf("query: %+v %v", page, err)
	}
	if _, err := s.QueryView(ctx, owner, cid, vid, 2, "", 10); !errors.Is(err, ErrRevision) {
		t.Fatal(err)
	}
	if _, err := s.ListViews(ctx, "other.plugin", cid); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := s.DeleteRecord(ctx, owner, cid, 3, rid, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceSchema(ctx, owner, cid, 3, "", nil); err != nil {
		t.Fatal(err)
	}
	catalog, err = s.ListViews(ctx, owner, cid)
	if err != nil || len(catalog.Views) != 1 || catalog.Views[0].Valid {
		t.Fatalf("invalid dependency: %+v %v", catalog, err)
	}
	if _, err := s.QueryView(ctx, owner, cid, vid, 4, "", 10); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}
