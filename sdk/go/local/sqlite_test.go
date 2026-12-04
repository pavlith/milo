package local

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareDatabaseCreatesPrivateFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "extension")
	path, err := prepareDatabase(t.Context(), dir, "local.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	for name, mode := range map[string]os.FileMode{dir: 0700, path: 0600} {
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			t.Errorf("%s has mode %o, want %o", filepath.Base(name), info.Mode().Perm(), mode)
		}
	}
	journal := path + "-wal"
	if err := os.WriteFile(journal, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareDatabase(t.Context(), dir, filepath.Base(path)); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(journal)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("journal permission check failed: %v, %v", info, err)
	}
}

func TestPrepareDatabaseRejectsInvalidPaths(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, nil, 0644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"link.sqlite", "journal.sqlite-wal"} {
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"", ".", "../outside.sqlite", "link.sqlite", "journal.sqlite"} {
		if _, err := prepareDatabase(t.Context(), dir, name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if _, err := prepareDatabase(t.Context(), "relative", "local.sqlite"); err == nil {
		t.Error("accepted a relative directory")
	}
	info, err := os.Stat(target)
	if err != nil || info.Mode().Perm() != 0644 {
		t.Fatalf("symlink target changed: %v, %v", info, err)
	}
}

func TestPrepareDatabaseHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	dir := filepath.Join(t.TempDir(), "extension")
	if _, err := prepareDatabase(ctx, dir, "local.sqlite"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("canceled open affected the filesystem: %v", err)
	}
}
