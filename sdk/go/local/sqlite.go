package local

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// OpenSQLite uses a driver supplied by the extension, enables WAL and applies
// its migrations in one transaction.
func OpenSQLite(ctx context.Context, dir, file string, migrations []string) (*sql.DB, error) {
	db, err := openSQLite(ctx, dir, file, true)
	if err != nil {
		return nil, err
	}
	if err := MigrateSQLite(ctx, db, migrations); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// MigrateSQLite applies the remaining migrations and records their version atomically.
func MigrateSQLite(ctx context.Context, db *sql.DB, migrations []string) error {
	return Transaction(ctx, db, func(tx *sql.Tx) error {
		var version int
		if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
			return err
		}
		if version < 0 || version > len(migrations) {
			return errors.New("unsupported database schema version")
		}
		if version == len(migrations) {
			return nil
		}
		for _, migration := range migrations[version:] {
			if _, err := tx.ExecContext(ctx, migration); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "PRAGMA user_version="+strconv.Itoa(len(migrations)))
		return err
	})
}

// OpenSQLiteDatabase opens a private SQLite database for an extension with its
// own migration lifecycle. SQLite's existing journal mode is preserved.
func OpenSQLiteDatabase(ctx context.Context, dir, file string) (*sql.DB, error) {
	return openSQLite(ctx, dir, file, false)
}

func openSQLite(ctx context.Context, dir, file string, wal bool) (*sql.DB, error) {
	path, err := prepareDatabase(ctx, dir, file)
	if err != nil {
		return nil, err
	}
	options := url.Values{"_pragma": {"foreign_keys(1)", "busy_timeout(3000)"}}
	if wal {
		options.Add("_pragma", "journal_mode(WAL)")
	}
	dsn := (&url.URL{Scheme: "file", Path: path, RawQuery: options.Encode()}).String()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func prepareDatabase(ctx context.Context, dir, file string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !filepath.IsAbs(dir) || !filepath.IsLocal(file) || filepath.Base(file) != file || strings.ContainsRune(file, 0) {
		return "", errors.New("invalid extension database path")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, file)
	if err := prepareFile(path, true); err != nil {
		return "", err
	}
	// SQLite places its journals beside the database and derives their mode
	// from it. Existing journals must also be regular and private.
	for _, suffix := range []string{"-journal", "-wal", "-shm"} {
		if err := prepareFile(path+suffix, false); err != nil {
			return "", err
		}
	}
	return path, nil
}

func prepareFile(path string, create bool) error {
	info, err := os.Lstat(path)
	switch {
	case err == nil && !info.Mode().IsRegular():
		return errors.New("extension database and journals must be regular files")
	case err == nil && info.Mode().Perm() == 0600:
		// Opening and closing another descriptor can release SQLite's process locks.
		return nil
	case err == nil:
		file, err := os.Open(path)
		if !create && errors.Is(err, os.ErrNotExist) {
			return nil // An active connection may have removed its journal.
		}
		if err != nil {
			return err
		}
		defer file.Close()
		opened, err := file.Stat()
		if err != nil {
			return err
		}
		if !os.SameFile(info, opened) {
			return errors.New("extension database path changed")
		}
		return file.Chmod(0600)
	case !errors.Is(err, os.ErrNotExist):
		return err
	case !create:
		return nil
	default:
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if errors.Is(err, os.ErrExist) {
			return prepareFile(path, false)
		}
		if err != nil {
			return err
		}
		return file.Close()
	}
}

func Transaction(ctx context.Context, db *sql.DB, run func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := run(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func Changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return Unavailable()
	}
	return nil
}

func ValidID(id string) bool {
	return len(id) == 32 && strings.IndexFunc(id, func(r rune) bool {
		return (r < '0' || r > '9') && (r < 'a' || r > 'f')
	}) < 0
}

func TextOK(value string, limit int) bool {
	return len(value) <= limit && utf8.ValidString(value) && strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\t'
	}) < 0
}

// Cursor stores the last sort key and stable ID of a page.
type Cursor struct {
	Key string `json:"key"`
	ID  string `json:"id"`
}

func (c Cursor) Encode() string {
	bytes, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(bytes)
}

func DecodeCursor(value string) (Cursor, error) {
	if value == "" {
		return Cursor{}, nil
	}
	var cursor Cursor
	if len(value) > 1024 {
		return cursor, Invalid()
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || json.Unmarshal(raw, &cursor) != nil || !ValidID(cursor.ID) || !TextOK(cursor.Key, 480) {
		return Cursor{}, Invalid()
	}
	return cursor, nil
}
