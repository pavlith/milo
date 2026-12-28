package data

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pavlith/milo/services/data/blob"
	"github.com/pavlith/milo/services/data/native"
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
	path := filepath.Join(root, "snapshot #1.zip")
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

func TestManagedSnapshotRoundTrip(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	content := "model bytes"
	m := blob.Metadata{ID: "model.bin", Size: int64(len(content)), MIME: "application/octet-stream", SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(content)))}
	start := func(dir string) (*Service, *native.Repository) {
		s := New(dir)
		if err := s.blobs.Register("audio", m); err != nil {
			t.Fatal(err)
		}
		repo, err := s.Register(native.Schema{Owner: "example", Namespace: "example", Tables: []string{"items"}, Baseline: "CREATE TABLE items(id INTEGER PRIMARY KEY, title TEXT NOT NULL)"})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.start(ctx, nil); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := s.stop(context.Background()); err != nil {
				t.Error(err)
			}
		})
		return s, repo
	}
	s, repo := start(filepath.Join(root, "profile"))
	if _, err := repo.Write(ctx, native.Change{Operation: "create"}, "INSERT INTO items VALUES(42,'saved')"); err != nil {
		t.Fatal(err)
	}
	if err := s.blobs.Put(ctx, m, strings.NewReader(content), nil); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "backup.zip")
	if _, err := s.Backup(ctx, path); err != nil {
		t.Fatal(err)
	}
	if err := s.blobs.Delete(m.ID); err != nil {
		t.Fatal(err)
	}
	incompatible := New(filepath.Join(root, "incompatible"))
	if _, err := incompatible.Register(native.Schema{
		Owner: "example", Namespace: "example", Tables: []string{"items"},
		Baseline:   "CREATE TABLE items(id INTEGER PRIMARY KEY, title TEXT NOT NULL)",
		Migrations: []string{"ALTER TABLE nonexistent ADD COLUMN extra TEXT"},
	}); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "restore")
	if _, err := incompatible.PreviewSnapshot(ctx, path); err == nil {
		t.Fatal("preview accepted a failing migration")
	}
	if _, err := incompatible.RestoreSnapshot(ctx, path, dest); err == nil {
		t.Fatal("restore published a failing migration")
	}
	if _, err := os.Stat(dest); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if _, err := s.RestoreSnapshot(ctx, path, dest); err != nil {
		t.Fatal(err)
	}
	restored, repo := start(dest)
	var title string
	if err := repo.QueryRowContext(ctx, "SELECT title FROM items WHERE id=42").Scan(&title); err != nil || title != "saved" {
		t.Fatal(title, err)
	}
	file, err := restored.blobs.Open(ctx, m)
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	index := bytes.Index(raw, []byte(content))
	if index < 0 {
		t.Fatal("missing model")
	}
	raw[index] ^= 1
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PreviewSnapshot(ctx, path); err == nil {
		t.Fatal("damaged archive accepted")
	}
}
