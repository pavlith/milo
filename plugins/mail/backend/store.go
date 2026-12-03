// Package backend contains Mail's portable domain and private storage.
package backend

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"modernc.org/sqlite"
)

const MaxPageSize = 100

func init() {
	sqlite.MustRegisterDeterministicScalarFunction("milo_mail_lower", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		value, _ := args[0].(string)
		return strings.ToLower(value), nil
	})
}

// CredentialStore is implemented by a platform-specific secure storage adapter.
// Account IDs are opaque and local to this extension. No credentials are stored
// in the Mail database. Implementations must not log or persist plaintext secrets.
type CredentialStore interface {
	Get(ctx context.Context, accountID string) ([]byte, error)
	Set(ctx context.Context, accountID string, secret []byte) error
	Delete(ctx context.Context, accountID string) error
}

var ErrCredentialUnavailable = errors.New("mail credentials unavailable")

type Account struct {
	ID      string
	Address string
}

type Folder struct {
	ID          string
	AccountID   string
	Name        string
	UIDValidity uint32
}

type MessageSummary struct {
	ID         int64
	FolderID   string
	UID        uint32
	Subject    string
	From       string
	ReceivedAt int64 // Unix seconds
	Unread     bool
	Flagged    bool
	Preview    string `json:",omitempty"`
	AccountAddress string `json:",omitempty"`
}

type Message struct {
	MessageSummary
	TextBody string
}

type Page struct {
	Messages []MessageSummary
	// NextBeforeID is zero at the end of the result set.
	NextBeforeID int64
}

type Store struct {
	db         *sql.DB
	inboxSyncs sync.Map
}

// Open creates or opens a private Mail database within the host-assigned
// extension data directory. It does not import donor profiles or seed mail.
func Open(ctx context.Context, dataDir string) (*Store, error) {
	if !filepath.IsAbs(dataDir) {
		return nil, errors.New("mail data directory must be absolute")
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dataDir, "mail.sqlite")
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return nil, errors.New("mail database must be a regular file")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	dsn := (&url.URL{Scheme: "file", Path: path, RawQuery: "_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)"}).String()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// Keep resource use bounded on mobile. Revisit after measuring real sync.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("initialize mail storage: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version < 0 || version > 6 {
		return fmt.Errorf("unsupported mail schema version %d", version)
	}
	if version == 0 {
		for _, statement := range schemaV1 {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
	}
	if version < 2 {
		if _, err := tx.ExecContext(ctx, schemaV2); err != nil {
			return err
		}
	}
	if version < 3 {
		for _, statement := range []string{
			"ALTER TABLE imap_accounts ADD COLUMN last_sync INTEGER NOT NULL DEFAULT 0",
			"ALTER TABLE imap_accounts ADD COLUMN reset_inbox INTEGER NOT NULL DEFAULT 0",
			"CREATE TABLE mail_preferences (id TEXT PRIMARY KEY NOT NULL, value TEXT NOT NULL)",
			"PRAGMA user_version = 3",
		} {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
	}
	if version < 4 {
		for _, statement := range []string{
			"ALTER TABLE messages ADD COLUMN flagged INTEGER NOT NULL DEFAULT 0 CHECK(flagged IN (0,1))",
			"CREATE INDEX messages_folder_unread ON messages(folder_id, id DESC) WHERE unread=1",
			"CREATE INDEX messages_folder_flagged ON messages(folder_id, id DESC) WHERE flagged=1",
			"PRAGMA user_version = 4",
		} {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
	}
	if version < 5 {
		for _, statement := range []string{
			"CREATE TABLE folder_metadata (folder_id TEXT PRIMARY KEY REFERENCES folders(id) ON DELETE CASCADE, role TEXT NOT NULL DEFAULT '')",
			"CREATE INDEX messages_received_page ON messages(received_at DESC,id DESC)",
			"PRAGMA user_version = 5",
		} {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
	}
	if version < 6 {
		for _, statement := range []string{
			"CREATE TABLE smtp_accounts (account_id TEXT PRIMARY KEY REFERENCES imap_accounts(account_id) ON DELETE CASCADE, host TEXT NOT NULL, port INTEGER NOT NULL, username TEXT NOT NULL, mode TEXT NOT NULL, secret_id TEXT NOT NULL)",
			"CREATE TABLE mail_drafts (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE, recipients TEXT NOT NULL, cc TEXT NOT NULL, bcc TEXT NOT NULL, subject TEXT NOT NULL, body TEXT NOT NULL, state TEXT NOT NULL DEFAULT 'draft', updated INTEGER NOT NULL, version INTEGER NOT NULL DEFAULT 1)",
			"CREATE INDEX mail_drafts_page ON mail_drafts(updated DESC,id DESC)",
			"PRAGMA user_version = 6",
		} {
			if _, err := tx.ExecContext(ctx, statement); err != nil { return err }
		}
	}
	// A process may have stopped after SMTP accepted DATA. Never retry automatically.
	if _, err := tx.ExecContext(ctx, "UPDATE mail_drafts SET state='uncertain' WHERE state='sending'"); err != nil { return err }
	return tx.Commit()
}

var schemaV1 = []string{
	`CREATE TABLE accounts (
		id TEXT PRIMARY KEY NOT NULL,
		address TEXT NOT NULL
	)`,
	`CREATE TABLE folders (
		id TEXT PRIMARY KEY NOT NULL,
		account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		uid_validity INTEGER NOT NULL CHECK(uid_validity BETWEEN 1 AND 4294967295),
		UNIQUE(account_id, name)
	)`,
	`CREATE TABLE messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		folder_id TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
		uid INTEGER NOT NULL CHECK(uid BETWEEN 1 AND 4294967295),
		subject TEXT NOT NULL,
		sender TEXT NOT NULL,
		received_at INTEGER NOT NULL,
		unread INTEGER NOT NULL CHECK(unread IN (0,1)),
		text_body TEXT NOT NULL,
		UNIQUE(folder_id, uid)
	)`,
	`CREATE INDEX messages_folder_page ON messages(folder_id, id DESC)`,
}

const schemaV2 = `CREATE TABLE imap_accounts (
	account_id TEXT PRIMARY KEY NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
	host TEXT NOT NULL,
	port INTEGER NOT NULL CHECK(port BETWEEN 1 AND 65535),
	username TEXT NOT NULL,
	UNIQUE(host, port, username)
)`

// ListMessages returns a bounded page with short plaintext previews. The stable
// cursor is the local row ID; a zero cursor starts at the newest inserted row.
func (s *Store) ListMessages(ctx context.Context, folderID string, beforeID int64, limit int) (Page, error) {
	return s.searchMessages(ctx, folderID, beforeID, limit, "")
}

func (s *Store) searchMessages(ctx context.Context, folderID string, beforeID int64, limit int, search string) (Page, error) {
	return s.filteredMessages(ctx, folderID, beforeID, limit, search, false)
}

func (s *Store) filteredMessages(ctx context.Context, folderID string, beforeID int64, limit int, search string, unreadOnly bool) (Page, error) {
	return s.filteredMailboxMessages(ctx, folderID, beforeID, limit, search, unreadOnly, false)
}

func (s *Store) filteredMailboxMessages(ctx context.Context, folderID string, beforeID int64, limit int, search string, unreadOnly, favoriteOnly bool) (Page, error) {
	if folderID == "" || beforeID < 0 || limit < 1 || limit > MaxPageSize || len(search) > 256 {
		return Page{}, errors.New("invalid mail page")
	}
	query := `SELECT id, folder_id, uid, subject, sender, received_at, unread, flagged, substr(text_body, 1, 120)
		FROM messages WHERE folder_id = ?`
	args := []any{folderID}
	unified := folderID == unifiedInboxID
	if unified {
		query = `SELECT m.id,m.folder_id,m.uid,m.subject,m.sender,m.received_at,m.unread,m.flagged,substr(m.text_body,1,120),a.address
			FROM messages m JOIN folders f ON m.folder_id=f.id JOIN accounts a ON f.account_id=a.id WHERE f.name='INBOX'`
		args = nil
	}
	if unreadOnly {
		query += " AND unread = 1"
	}
	if favoriteOnly {
		query += " AND flagged = 1"
	}
	if term := strings.ToLower(strings.TrimSpace(search)); term != "" {
		query += " AND (instr(milo_mail_lower(sender), ?) > 0 OR instr(milo_mail_lower(subject), ?) > 0)"
		args = append(args, term, term)
	}
	if unified {
		if beforeID != 0 {
			query += " AND (m.received_at,m.id) < (SELECT received_at,id FROM messages WHERE id=?)"
			args = append(args,beforeID)
		}
		query += " ORDER BY m.received_at DESC,m.id DESC LIMIT ?"
	} else {
		if beforeID != 0 {
			query += " AND id < ?"
			args = append(args,beforeID)
		}
		query += " ORDER BY id DESC LIMIT ?"
	}
	args = append(args, limit+1)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()
	page := Page{Messages: make([]MessageSummary, 0, limit)}
	for rows.Next() {
		var m MessageSummary
		fields := []any{&m.ID, &m.FolderID, &m.UID, &m.Subject, &m.From, &m.ReceivedAt, &m.Unread, &m.Flagged, &m.Preview}
		if unified { fields = append(fields,&m.AccountAddress) }
		if err := rows.Scan(fields...); err != nil {
			return Page{}, err
		}
		if len(page.Messages) == limit {
			page.NextBeforeID = page.Messages[len(page.Messages)-1].ID
			break
		}
		m.Preview = strings.Join(strings.Fields(m.Preview), " ")
		page.Messages = append(page.Messages, m)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	return page, nil
}

// ReadMessage reads local plaintext content, scoped to the requested folder.
// The future wire adapter must enforce its own serialized response limits.
func (s *Store) ReadMessage(ctx context.Context, folderID string, id int64) (Message, error) {
	var m Message
	if folderID == "" || id < 1 {
		return m, errors.New("invalid mail message reference")
	}
	err := s.db.QueryRowContext(ctx, `SELECT id, folder_id, uid, subject, sender,
		received_at, unread, flagged, text_body FROM messages WHERE folder_id = ? AND id = ?`,
		folderID, id).Scan(&m.ID, &m.FolderID, &m.UID, &m.Subject, &m.From, &m.ReceivedAt, &m.Unread, &m.Flagged, &m.TextBody)
	if err != nil {
		return Message{}, err
	}
	return m, nil
}
