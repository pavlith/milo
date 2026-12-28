package data

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshotWALIdentityAndIsolation(t *testing.T) {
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
	root := t.TempDir()
	path := filepath.Join(root, "snapshot #1.sqlite")
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Backup(cancelled, path); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	info, err := s.Backup(ctx, path)
	if err != nil || info.Collections != 1 {
		t.Fatal(info, err)
	}
	if stat, err := os.Stat(path); err != nil || stat.Mode().Perm() != 0600 {
		t.Fatal(stat, err)
	}
	if _, err := s.UpdateRecord(ctx, owner, cid, 3, rid, 1, RecordValues{fid: json.RawMessage(`"changed"`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Backup(ctx, path); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "restored")
	if _, err := RestoreSnapshot(ctx, path, dest); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreSnapshot(ctx, path, dest); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	restored, _ := startService(t, dest)
	page, err := restored.QueryRecords(ctx, owner, cid, RecordQuery{SchemaRevision: 3, Limit: 10, Text: "hello"})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != rid || page.Items[0].Revision != 1 {
		t.Fatal(page, err)
	}
	if _, err := restored.GetRecord(ctx, "test.plugin", cid, rid); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	bad := filepath.Join(root, "bad")
	if err := os.WriteFile(bad, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreSnapshot(ctx, bad, bad+".restore"); err == nil {
		t.Fatal("corrupt backup accepted")
	}
	if _, err := os.Stat(bad + ".restore"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}
