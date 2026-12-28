package native

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"

	"modernc.org/sqlite"
)

func OpenSnapshot(path string) (*sql.DB, error) {
	if !filepath.IsAbs(path) {
		return nil, ErrUnavailable
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, ErrUnavailable
	}
	// Only completed, standalone snapshots are eligible. Never ignore a live WAL.
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(path + suffix); !errors.Is(err, os.ErrNotExist) {
			return nil, ErrUnavailable
		}
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro&immutable=1"}
	return sql.Open("sqlite", u.String())
}

func Copy(ctx context.Context, db *sql.DB, path string) error {
	if !filepath.IsAbs(path) {
		return ErrUnavailable
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	stage, err := os.MkdirTemp(filepath.Dir(path), ".milo-snapshot-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	tmp := filepath.Join(stage, "snapshot.sqlite")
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
		return err
	}
	if err := os.Chmod(tmp, 0600); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Link(tmp, path)
}

// StripDeviceState runs only on the private, standalone catalog copy.
// VACUUM removes free pages containing previous pairing or journal data.
func StripDeviceState(ctx context.Context, path string) error {
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.ExecContext(ctx, `PRAGMA journal_mode=DELETE;
 DELETE FROM data_sync_peers;
 DELETE FROM data_sync_journal;
 DELETE FROM data_sync_conflicts;
 VACUUM;`)
	return err
}

// PrepareSnapshot opens installed native databases in the private restore
// staging directory using the same schema and migration checks as startup.
func (r *Registry) PrepareSnapshot(ctx context.Context, root string, databases []string) error {
	r.mu.RLock()
	schemas := make([]Schema, 0, len(databases))
	for _, name := range databases {
		if entry := r.entries[name]; entry != nil {
			schemas = append(schemas, entry.schema)
		}
	}
	r.mu.RUnlock()

	for _, schema := range schemas {
		db, err := Open(ctx, root, schema)
		if err != nil {
			return err
		}
		if err := db.Close(); err != nil {
			return err
		}
	}
	return nil
}
