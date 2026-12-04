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

// OpenSQLite uses a driver supplied by the extension and applies its migrations
// in one transaction. Each pooled connection enables foreign keys.
func OpenSQLite(ctx context.Context, dir, file string, migrations []string) (*sql.DB, error) {
	path := &url.URL{Scheme: "file", Path: filepath.Join(dir, file)}
	db, err := sql.Open("sqlite", path.String()+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	err = Transaction(ctx, db, func(tx *sql.Tx) error {
		var version int
		if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
			return err
		}
		if version < 0 || version > len(migrations) {
			return errors.New("unsupported database schema version")
		}
		for _, migration := range migrations[version:] {
			if _, err := tx.ExecContext(ctx, migration); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "PRAGMA user_version="+strconv.Itoa(len(migrations)))
		return err
	})
	if err == nil {
		err = os.Chmod(path.Path, 0600)
	}
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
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
