// Package backend contains Mail's portable domain and private storage.
package backend

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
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
// Account IDs are opaque and local to this plugin. No credentials are stored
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
	ID             int64
	FolderID       string
	UID            uint32
	Subject        string
	From           string
	ReceivedAt     int64 // Unix seconds
	Unread         bool
	Flagged        bool
	Preview        string `json:",omitempty"`
	AccountAddress string `json:",omitempty"`
}

type Message struct {
	MessageSummary
	TextBody             string
	HTMLBody             string `json:",omitempty"`
	BlockedImages        int `json:",omitempty"`
	InlineImages         []string `json:",omitempty"`
	DisabledLinks        int `json:",omitempty"`
	BodyPartial          bool `json:",omitempty"`
	ReplyHeadersAvailable bool `json:",omitempty"`
	knowledgeRecipients  string
	knowledgeAttachments string
	mime *mimeDetails // private; never serialized to the reader or AI
}

type Page struct {
	Messages []MessageSummary
	// NextBeforeID is zero at the end of the result set.
	NextBeforeID int64
}

type Store struct {
	db         *sql.DB
	inboxSyncs sync.Map
	imapPool *imapSessionPool
	oauthMu sync.Mutex
	oauthCooldown map[string]time.Time // guarded by oauthMu, keyed by secret id
}

// Open creates or opens a private Mail database within the host-assigned
// plugin data directory. It does not import donor profiles or seed mail.
func Open(ctx context.Context, dataDir string) (*Store, error) {
	db, err := local.OpenSQLite(ctx, dataDir, "mail.sqlite", schema+indexChangesSchema, folderSyncMigration, condstoreMigration, mimeMigration, contentMigration, threadingMigration, mailSearchMigration, folderManagementMigration, submissionMigration, responseMigration, outgoingAttachmentMigration, oauthAccountMigration, oauthRefreshMigration)
	if err != nil {
		return nil, err
	}
	// A process may have stopped after SMTP accepted DATA. Never retry automatically.
	if _, err := db.ExecContext(ctx, "UPDATE mail_drafts SET state='uncertain' WHERE state='sending'; UPDATE mail_submissions SET state='uncertain' WHERE state='sending'; DELETE FROM draft_attachments WHERE ready=0"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("initialize mail storage: %w", err)
	}
	return &Store{db: db, imapPool: newIMAPSessionPool()}, nil
}

func (s *Store) Close() error {
	if s.imapPool != nil {
		s.imapPool.close()
	}
	return s.db.Close()
}

// Initial public-release Mail schema.
const schema = `CREATE TABLE accounts (
		id TEXT PRIMARY KEY NOT NULL,
		address TEXT NOT NULL
	);
CREATE TABLE folders (
		id TEXT PRIMARY KEY NOT NULL,
		account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		uid_validity INTEGER NOT NULL CHECK(uid_validity BETWEEN 1 AND 4294967295),
		UNIQUE(account_id, name)
	);
CREATE TABLE messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		folder_id TEXT NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
		uid INTEGER NOT NULL CHECK(uid BETWEEN 1 AND 4294967295),
		subject TEXT NOT NULL,
		sender TEXT NOT NULL,
		received_at INTEGER NOT NULL,
		unread INTEGER NOT NULL CHECK(unread IN (0,1)),
		text_body TEXT NOT NULL,
		flagged INTEGER NOT NULL DEFAULT 0 CHECK(flagged IN (0,1)),
		knowledge_revision INTEGER NOT NULL DEFAULT 1,
		knowledge_recipients TEXT NOT NULL DEFAULT '',
		knowledge_attachments TEXT NOT NULL DEFAULT '',
		UNIQUE(folder_id, uid)
	);
CREATE INDEX messages_folder_page ON messages(folder_id, id DESC);
CREATE TABLE imap_accounts (
	account_id TEXT PRIMARY KEY NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
	host TEXT NOT NULL,
	port INTEGER NOT NULL CHECK(port BETWEEN 1 AND 65535),
	username TEXT NOT NULL,
	last_sync INTEGER NOT NULL DEFAULT 0,
	reset_inbox INTEGER NOT NULL DEFAULT 0,
	UNIQUE(host, port, username)
);
CREATE TABLE mail_preferences (id TEXT PRIMARY KEY NOT NULL, value TEXT NOT NULL);
CREATE INDEX messages_folder_unread ON messages(folder_id, id DESC) WHERE unread=1;
CREATE INDEX messages_folder_flagged ON messages(folder_id, id DESC) WHERE flagged=1;
CREATE TABLE folder_metadata (folder_id TEXT PRIMARY KEY REFERENCES folders(id) ON DELETE CASCADE, role TEXT NOT NULL DEFAULT '');
CREATE INDEX messages_received_page ON messages(received_at DESC,id DESC);
CREATE TABLE smtp_accounts (account_id TEXT PRIMARY KEY REFERENCES imap_accounts(account_id) ON DELETE CASCADE, host TEXT NOT NULL, port INTEGER NOT NULL, username TEXT NOT NULL, mode TEXT NOT NULL, secret_id TEXT NOT NULL);
CREATE TABLE mail_drafts (id TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE, recipients TEXT NOT NULL, cc TEXT NOT NULL, bcc TEXT NOT NULL, subject TEXT NOT NULL, body TEXT NOT NULL, state TEXT NOT NULL DEFAULT 'draft', updated INTEGER NOT NULL, version INTEGER NOT NULL DEFAULT 1);
CREATE INDEX mail_drafts_page ON mail_drafts(updated DESC,id DESC);
`

// ListMessages returns a bounded page with short plaintext previews. The stable
// cursor is a stable local row ID, resolved to the mailbox UID (or to the
// chronological sort key for unified INBOX). Zero starts at the newest mail.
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
	if strings.TrimSpace(search) != "" {
		return s.searchFullMail(ctx, folderID, beforeID, limit, search, unreadOnly, favoriteOnly)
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
	if unified {
		if beforeID != 0 {
			query += " AND (m.received_at,m.uid,m.id) < (SELECT received_at,uid,id FROM messages WHERE id=?)"
			args = append(args, beforeID)
		}
		query += " ORDER BY m.received_at DESC,m.uid DESC,m.id DESC LIMIT ?"
	} else {
		if beforeID != 0 {
			query += " AND uid < (SELECT uid FROM messages WHERE id=? AND folder_id=?)"
			args = append(args, beforeID, folderID)
		}
		query += " ORDER BY uid DESC LIMIT ?"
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
		if unified {
			fields = append(fields, &m.AccountAddress)
		}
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

// ReadMessage exposes only a bounded sanitized HTML projection. Raw HTML
// never crosses the reader or knowledge-provider boundary.
func (s *Store) ReadMessage(ctx context.Context, folderID string, id int64) (Message, error) {
	var m Message
	if folderID == "" || id < 1 {
		return m, errors.New("invalid mail message reference")
	}
	var rawHTML, partsJSON, responseJSON string
	var malformed, structureTruncated bool
	err := s.db.QueryRowContext(ctx, `SELECT m.id,m.folder_id,m.uid,m.subject,m.sender,
		m.received_at,m.unread,m.flagged,m.text_body,COALESCE(mm.html_preview,''),
		COALESCE(mm.partial,0),COALESCE(mm.malformed,0),COALESCE(mm.parts_json,'[]'),COALESCE(mm.structure_truncated,0),COALESCE(mm.response_headers,'')
		FROM messages m LEFT JOIN message_mime mm ON mm.message_id=m.id
		WHERE m.folder_id=? AND m.id=?`, folderID, id).
		Scan(&m.ID, &m.FolderID, &m.UID, &m.Subject, &m.From, &m.ReceivedAt, &m.Unread,
			&m.Flagged, &m.TextBody, &rawHTML, &m.BodyPartial, &malformed, &partsJSON, &structureTruncated, &responseJSON)
	if err != nil {
		return Message{}, err
	}
	var headers responseHeaders
	m.ReplyHeadersAvailable = json.Unmarshal([]byte(responseJSON), &headers) == nil && headers.Available
	if rawHTML != "" && !malformed {
		var parts []mimePart
		if structureTruncated || json.Unmarshal([]byte(partsJSON), &parts) != nil {
			parts = nil
		}
		safe := sanitizeMailHTMLWithCID(rawHTML, parts)
		m.HTMLBody = safe.HTML
		m.InlineImages = safe.InlineSections
		m.BlockedImages, m.DisabledLinks = safe.Images, safe.Links
		m.BodyPartial = m.BodyPartial || safe.Partial
		if m.TextBody == "" {
			m.TextBody = safe.Text
		}
	}
	return m, nil
}
