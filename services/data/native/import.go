package native

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// importLegacy takes a WAL-aware snapshot of a previous plugin database.
// The source is never modified. The normal migration engine backs up the
// imported snapshot before upgrading it and verifies it inside the transaction.
func importLegacy(ctx context.Context, root string, s Schema) error {
	if !filepath.IsLocal(s.LegacyFile) || !ValidNamespace(s.Namespace) {
		return ErrUnavailable
	}
	target := filepath.Join(root, s.Namespace, s.Namespace+".sqlite")
	if _, err := os.Lstat(target); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	source := filepath.Join(root, s.LegacyFile)
	dir := root
	for _, part := range strings.Split(filepath.Dir(s.LegacyFile), string(filepath.Separator)) {
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return ErrUnavailable
		}
	}
	info, err := os.Lstat(source)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() == 0 {
		return ErrUnavailable
	}
	for _, suffix := range []string{"-journal", "-wal", "-shm"} {
		info, err := os.Lstat(source + suffix)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
			return ErrUnavailable
		}
	}
	u := url.URL{Scheme: "file", Path: source, RawQuery: "mode=ro&_pragma=busy_timeout(3000)"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	var version, app int
	if err := db.QueryRowContext(ctx, "PRAGMA application_id").Scan(&app); err != nil {
		return err
	}
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if app != 0x4d494c4f || version < 1 || version > len(s.Initial)+1 {
		return ErrUnavailable
	}
	if err := Check(ctx, db); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(target), ".import-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	tmp := filepath.Join(stage, "source.sqlite")
	if err := Copy(ctx, db, tmp); err != nil {
		return err
	}
	snapshot, err := OpenSnapshot(tmp)
	if err != nil {
		return err
	}
	defer snapshot.Close()
	if err := Check(ctx, snapshot); err != nil {
		return err
	}
	for _, table := range s.Tables {
		var exists bool
		if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE name=? AND type='table')", table).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			continue
		}
		var before, after int
		query := "SELECT count(*) FROM " + table
		if err := db.QueryRowContext(ctx, query).Scan(&before); err != nil {
			return err
		}
		if err := snapshot.QueryRowContext(ctx, query).Scan(&after); err != nil {
			return err
		}
		if before != after {
			return ErrUnavailable
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Link(tmp, target)
}
