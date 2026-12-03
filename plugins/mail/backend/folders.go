package backend

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

const maxRemoteFolders = 200

var ErrFolderCatalog = errors.New("could not read a complete IMAP folder catalog")

type remoteFolder struct {
	name string
	role string
}

func remoteFolderID(account, name string) string {
	if name == inboxName {
		return "imap-inbox-" + account
	}
	return fmt.Sprintf("imap-mailbox-%x", sha256.Sum256([]byte(account+"\x00"+name)))
}

func specialFolderRole(name string, attrs []imap.MailboxAttr) string {
	if strings.EqualFold(name, inboxName) {
		return "inbox"
	}
	for _, attr := range attrs {
		switch strings.ToLower(string(attr)) {
		case "\\sent": return "sent"
		case "\\trash": return "trash"
		case "\\archive": return "archive"
		case "\\drafts": return "drafts"
		case "\\junk": return "junk"
		}
	}
	return ""
}

func discoverFolders(client *imapclient.Client) ([]remoteFolder, error) {
	var options *imap.ListOptions
	if client.Caps().Has(imap.Cap("SPECIAL-USE")) {
		options = &imap.ListOptions{ReturnSpecialUse:true}
	}
	list := client.List("", "*", options)
	defer list.Close()
	folders := make([]remoteFolder, 0)
	seen := make(map[string]bool)
	for item := list.Next(); item != nil; item = list.Next() {
		name := item.Mailbox
		if strings.EqualFold(name,inboxName) {
			name = inboxName
		}
		skip := false
		for _, attr := range item.Attrs {
			if strings.EqualFold(string(attr),"\\Noselect") || strings.EqualFold(string(attr),"\\NonExistent") {
				skip = true
			}
		}
		if skip || seen[name] { continue }
		if len(name)==0 || len(name)>512 || strings.ContainsFunc(name,unicode.IsControl) || len(folders)>=maxRemoteFolders {
			return nil, ErrFolderCatalog
		}
		seen[name] = true
		folders = append(folders,remoteFolder{name:name,role:specialFolderRole(name,item.Attrs)})
	}
	if err := list.Close(); err != nil || !seen[inboxName] {
		return nil, ErrFolderCatalog
	}
	return folders,nil
}

// Reconcile only a complete catalog, in the same transaction as the INBOX
// snapshot. New folders are empty until selected for explicit synchronization.
func saveFolderCatalog(ctx context.Context, tx *sql.Tx, account string, folders []remoteFolder) error {
	names := make([]string,0,len(folders))
	for _, folder := range folders {
		names = append(names,folder.name)
		if _, err := tx.ExecContext(ctx,`INSERT INTO folders(id,account_id,name,uid_validity) VALUES(?,?,?,1)
			ON CONFLICT(account_id,name) DO NOTHING`,remoteFolderID(account,folder.name),account,folder.name); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,`INSERT INTO folder_metadata(folder_id,role)
			SELECT id,? FROM folders WHERE account_id=? AND name=?
			ON CONFLICT(folder_id) DO UPDATE SET role=excluded.role`,folder.role,account,folder.name); err != nil {
			return err
		}
	}
	encoded, err := json.Marshal(names)
	if err != nil { return err }
	_, err = tx.ExecContext(ctx,`DELETE FROM folders WHERE account_id=? AND name NOT IN (SELECT value FROM json_each(?))`,account,string(encoded))
	return err
}
