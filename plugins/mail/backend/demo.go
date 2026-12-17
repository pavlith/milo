package backend

import (
	"context"
	"errors"
	"strings"
)

const demoAccount = "milo-demo-account"
const unifiedInboxID = "milo-unified-inbox"

// SeedDemo inserts only the reserved synthetic account, once, on explicit
// request. It never writes credentials or changes existing mail.
func (s *Store) SeedDemo(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "INSERT INTO accounts(id,address) VALUES (?,?) ON CONFLICT(id) DO NOTHING", demoAccount, "demo@example.invalid")
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	for _, folder := range []struct{ id, name string }{
		{"milo-demo-inbox", "INBOX"},
		{"milo-demo-sent", "Sent"},
	} {
		if _, err := tx.ExecContext(ctx, "INSERT INTO folders(id,account_id,name,uid_validity) VALUES (?,?,?,1)", folder.id, demoAccount, folder.name); err != nil {
			return err
		}
	}
	for _, m := range []struct {
		folder, subject, sender, body string
		uid, unread                   int
		received                      int64
	}{
		{"milo-demo-inbox", "Welcome to Milo", "team@example.invalid", "This is a synthetic demonstration message. No network connection or mail account is configured.", 1, 1, 1796299200},
		{"milo-demo-inbox", "Your first inbox", "demo@example.invalid", "Open messages and browse folders to try the local Mail plugin.", 2, 0, 1796302800},
		{"milo-demo-sent", "Example sent message", "demo@example.invalid", "A sample sent message. Nothing was transmitted.", 1, 0, 1796306400},
	} {
		if _, err := tx.ExecContext(ctx, `INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body,knowledge_attachments)
			VALUES (?,?,?,?,?,?,?,'attachments: none')`, m.folder, m.uid, m.subject, m.sender, m.received, m.unread, m.body); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// FolderEntry is a bounded projection for the initial mailbox picker.
type FolderEntry struct {
	ID        string `json:"id"`
	AccountID string `json:"accountId"`
	Address   string `json:"address"`
	Name      string `json:"name"`
	Role      string `json:"role,omitempty"`
	Remote    bool   `json:"remote"`
	Unread    int    `json:"unread"`
	Delimiter string `json:"delimiter,omitempty"`
	Subscribed *bool `json:"subscribed,omitempty"`
}

type FolderPage struct {
	Folders []FolderEntry `json:"folders"`
	Next    string        `json:"next"`
}

func (s *Store) ListFolders(ctx context.Context, after string, limit int) (FolderPage, error) {
	return s.listFolders(ctx, "", after, limit)
}

const folderSelect = `SELECT f.id,f.account_id,a.address,f.name,i.account_id IS NOT NULL,
	(SELECT COUNT(*) FROM messages m WHERE m.folder_id=f.id AND m.unread=1), COALESCE(meta.role, ''),COALESCE(meta.delimiter,''),meta.subscribed
	FROM folders f JOIN accounts a ON a.id=f.account_id LEFT JOIN imap_accounts i ON i.account_id=a.id LEFT JOIN folder_metadata meta ON meta.folder_id=f.id`

func (s *Store) listFolders(ctx context.Context, account, after string, limit int) (FolderPage, error) {
	if len(after) > 128 || limit < 1 || limit > MaxPageSize {
		return FolderPage{}, errors.New("invalid folder page")
	}
	rows, err := s.db.QueryContext(ctx, folderSelect+
		" WHERE f.id > ? AND (? = '' OR f.account_id = ?) ORDER BY f.id LIMIT ?", after, account, account, limit+1)
	if err != nil {
		return FolderPage{}, err
	}
	defer rows.Close()
	page := FolderPage{Folders: make([]FolderEntry, 0, limit)}
	for rows.Next() {
		var item FolderEntry
		if err := rows.Scan(&item.ID, &item.AccountID, &item.Address, &item.Name, &item.Remote, &item.Unread, &item.Role,&item.Delimiter,&item.Subscribed); err != nil {
			return FolderPage{}, err
		}
		if len(page.Folders) == limit {
			page.Next = page.Folders[len(page.Folders)-1].ID
			break
		}
		item.Role = folderRole(item)
		page.Folders = append(page.Folders, item)
	}
	return page, rows.Err()
}

func (s *Store) readFolder(ctx context.Context, id string) (FolderEntry, error) {
	if id == unifiedInboxID {
		item := FolderEntry{ID: id, Name: "Unified Inbox", Role: "unified"}
		err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages m JOIN folders f ON f.id=m.folder_id WHERE f.name='INBOX' AND m.unread=1`).Scan(&item.Unread)
		return item, err
	}
	var item FolderEntry
	err := s.db.QueryRowContext(ctx, folderSelect+" WHERE f.id = ?", id).
		Scan(&item.ID, &item.AccountID, &item.Address, &item.Name, &item.Remote, &item.Unread, &item.Role,&item.Delimiter,&item.Subscribed)
	item.Role = folderRole(item)
	return item, err
}

func folderRole(item FolderEntry) string {
	if item.Role != "" {
		return item.Role
	}
	switch {
	case strings.EqualFold(item.Name, "INBOX"):
		return "inbox"
	case item.AccountID == demoAccount && item.ID == "milo-demo-sent":
		return "sent"
	default:
		return ""
	}
}
