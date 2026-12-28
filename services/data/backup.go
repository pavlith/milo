package data

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"

	"modernc.org/sqlite"
)

// SnapshotInfo describes a trusted host backup. Whole-store operations span
// owners and must never be exposed on the plugin or Workbench dispatchers.
type SnapshotInfo struct {
	Version     int
	Collections int
}

// Backup publishes a private standalone database without replacing any file.
func (s *Service) Backup(ctx context.Context, path string) (SnapshotInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return SnapshotInfo{}, ErrUnavailable
	}
	return copySnapshot(ctx, s.db, path)
}

func openSnapshot(path string) (*sql.DB, error) {
	if !filepath.IsAbs(path) {
		return nil, ErrInvalid
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, ErrInvalid
	}
	// Only completed, standalone snapshots are eligible. Never ignore a live WAL.
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(path + suffix); !errors.Is(err, os.ErrNotExist) {
			return nil, ErrInvalid
		}
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro&immutable=1"}
	return sql.Open("sqlite", u.String())
}

// PreviewSnapshot checks a host-owned standalone file without running migrations.
func PreviewSnapshot(ctx context.Context, path string) (SnapshotInfo, error) {
	db, err := openSnapshot(path)
	if err != nil {
		return SnapshotInfo{}, err
	}
	defer db.Close()
	var info SnapshotInfo
	var app int
	var check string
	if err := db.QueryRowContext(ctx, "PRAGMA application_id").Scan(&app); err != nil {
		return SnapshotInfo{}, err
	}
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&info.Version); err != nil {
		return SnapshotInfo{}, err
	}
	if app != 0x4d494c4f || info.Version != 16 {
		return SnapshotInfo{}, ErrInvalid
	}
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&check); err != nil {
		return SnapshotInfo{}, err
	}
	if check != "ok" {
		return SnapshotInfo{}, ErrInvalid
	}
	var broken bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pragma_foreign_key_check)").Scan(&broken); err != nil {
		return SnapshotInfo{}, err
	}
	if broken {
		return SnapshotInfo{}, ErrInvalid
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM data_collections").Scan(&info.Collections); err != nil {
		return SnapshotInfo{}, err
	}
	return info, nil
}

// RestoreSnapshot prepares a new Data directory. Existing profiles, including
// their WAL and sidecars, are never opened for writing or replaced.
func RestoreSnapshot(ctx context.Context, path, dir string) (SnapshotInfo, error) {
	if !filepath.IsAbs(dir) {
		return SnapshotInfo{}, ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return SnapshotInfo{}, err
	}
	db, err := openSnapshot(path)
	if err != nil {
		return SnapshotInfo{}, err
	}
	defer db.Close()
	if err := os.Mkdir(dir, 0700); err != nil {
		return SnapshotInfo{}, err
	}
	info, err := copySnapshot(ctx, db, filepath.Join(dir, "data.sqlite"))
	if err != nil {
		_ = os.Remove(dir)
	}
	return info, err
}

func copySnapshot(ctx context.Context, db *sql.DB, path string) (SnapshotInfo, error) {
	if !filepath.IsAbs(path) {
		return SnapshotInfo{}, ErrInvalid
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return SnapshotInfo{}, err
	}
	defer conn.Close()
	stage, err := os.MkdirTemp(filepath.Dir(path), ".milo-snapshot-")
	if err != nil {
		return SnapshotInfo{}, err
	}
	defer os.RemoveAll(stage)
	tmp := filepath.Join(stage, "data.sqlite")
	u := url.URL{Scheme: "file", Path: tmp}
	err = conn.Raw(func(driver any) (err error) {
		source, ok := driver.(interface {
			NewBackup(string) (*sqlite.Backup, error)
		})
		if !ok {
			return ErrUnavailable
		}
		backup, err := source.NewBackup(u.String())
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, backup.Finish()) }()
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			more, err := backup.Step(128)
			if err != nil || !more {
				return err
			}
		}
	})
	if err != nil {
		return SnapshotInfo{}, err
	}
	if err := os.Chmod(tmp, 0600); err != nil {
		return SnapshotInfo{}, err
	}
	info, err := PreviewSnapshot(ctx, tmp)
	if err != nil {
		return SnapshotInfo{}, err
	}
	if err := ctx.Err(); err != nil {
		return SnapshotInfo{}, err
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(path + suffix); !errors.Is(err, os.ErrNotExist) {
			return SnapshotInfo{}, ErrConflict
		}
	}
	if err := os.Link(tmp, path); err != nil {
		return SnapshotInfo{}, err
	}
	return info, nil
}
