package local

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const sqliteApplicationID = 0x4d494c4f // MILO

// OpenSQLite initializes a private WAL database with the release schema at
// version 1. Each migration advances the version by one.
func OpenSQLite(ctx context.Context, dir, file, schema string, migrations ...string) (*sql.DB, error) {
	return OpenSQLiteChecked(ctx, dir, file, schema, migrations, nil, nil)
}

// OpenSQLiteChecked lets host storage back up existing versions and validate
// the resulting schema inside the migration transaction.
func OpenSQLiteChecked(ctx context.Context, dir, file, schema string, migrations []string, before func(*sql.DB, int) error, validate func(*sql.Tx) error) (*sql.DB, error) {
	if schema == "" {
		return nil, errors.New("empty database schema")
	}
	db, err := openSQLite(ctx, dir, file)
	if err != nil {
		return nil, err
	}
	if before != nil {
		var version, app int
		err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version)
		if err == nil {
			err = db.QueryRowContext(ctx, "PRAGMA application_id").Scan(&app)
		}
		if err == nil && app == sqliteApplicationID && version > 0 && version <= len(migrations) {
			err = before(db, version)
		}
		if err != nil {
			return nil, errors.Join(err, db.Close())
		}
	}
	if err := migrateSQLite(ctx, db, schema, migrations, validate); err != nil {
		_ = db.Close()
		return nil, err
	}
	var journal string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&journal); err != nil {
		_ = db.Close()
		return nil, err
	}
	if journal != "wal" {
		_ = db.Close()
		return nil, errors.New("unable to enable SQLite WAL")
	}
	return db, nil
}

func migrateSQLite(ctx context.Context, db *sql.DB, schema string, migrations []string, validate func(*sql.Tx) error) error {
	return Transaction(ctx, db, func(tx *sql.Tx) error {
		var version, applicationID int
		if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, "PRAGMA application_id").Scan(&applicationID); err != nil {
			return err
		}
		latest := 1 + len(migrations)
		switch {
		case version == 0 && applicationID == 0:
			var empty bool
			if err := tx.QueryRowContext(ctx, "SELECT NOT EXISTS(SELECT 1 FROM sqlite_schema)").Scan(&empty); err != nil {
				return err
			}
			if !empty {
				return &protocol.Error{Code: protocol.Incompatible, Message: "unsupported unversioned SQLite database"}
			}
			if _, err := tx.ExecContext(ctx, schema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "PRAGMA application_id="+strconv.Itoa(sqliteApplicationID)); err != nil {
				return err
			}
		case applicationID != sqliteApplicationID:
			return &protocol.Error{
				Code:    protocol.Incompatible,
				Message: fmt.Sprintf("unsupported SQLite profile with schema version %d (missing release database identifier)", version),
			}
		case version < 1 || version > latest:
			return &protocol.Error{
				Code:    protocol.Incompatible,
				Message: fmt.Sprintf("unsupported SQLite schema version %d (supported versions 1 through %d)", version, latest),
			}
		}
		if version == latest {
			if validate != nil {
				return validate(tx)
			}
			return nil
		}
		for _, migration := range migrations[max(0, version-1):] {
			if _, err := tx.ExecContext(ctx, migration); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "PRAGMA user_version="+strconv.Itoa(latest))
		if err == nil && validate != nil {
			return validate(tx)
		}
		return err
	})
}

func openSQLite(ctx context.Context, dir, file string) (*sql.DB, error) {
	path, err := prepareDatabase(ctx, dir, file)
	if err != nil {
		return nil, err
	}
	options := url.Values{"_pragma": {"foreign_keys(1)", "busy_timeout(3000)"}}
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
		return "", errors.New("invalid plugin database path")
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
		return errors.New("plugin database and journals must be regular files")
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
			return errors.New("plugin database path changed")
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
