package backend

import (
	"context"
	"crypto/sha256"
	"crypto/rand"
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
	delimiter string
	subscribed *bool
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
	if client.Caps().Has(imap.CapListExtended) || client.Caps().Has(imap.Cap("SPECIAL-USE")) {
		options = &imap.ListOptions{
			ReturnSpecialUse: client.Caps().Has(imap.Cap("SPECIAL-USE")),
			ReturnSubscribed: client.Caps().Has(imap.CapListExtended),
		}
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
		folder := remoteFolder{name:name,role:specialFolderRole(name,item.Attrs)}
		if item.Delim != 0 { folder.delimiter = string(item.Delim) }
		if options != nil && options.ReturnSubscribed {
			value := false
			for _, attr := range item.Attrs {
				if strings.EqualFold(string(attr),"\\Subscribed") { value = true }
			}
			folder.subscribed = &value
		}
		folders = append(folders,folder)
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
			ON CONFLICT DO NOTHING`,remoteFolderID(account,folder.name),account,folder.name); err != nil {
			return err
		}
		// A locally renamed folder retains its original ID. Recreating the
		// old name must not alias that ID.
		if _, err := tx.ExecContext(ctx,`INSERT INTO folders(id,account_id,name,uid_validity)
			SELECT ?,?,?,1 WHERE NOT EXISTS(SELECT 1 FROM folders WHERE account_id=? AND name=?)`,
			"imap-mailbox-"+rand.Text(),account,folder.name,account,folder.name); err != nil {
			return err
		}
		var subscribed any
		if folder.subscribed != nil { subscribed = *folder.subscribed }
		if _, err := tx.ExecContext(ctx,`INSERT INTO folder_metadata(folder_id,role,delimiter,subscribed)
			SELECT id,?,?,? FROM folders WHERE account_id=? AND name=?
			ON CONFLICT(folder_id) DO UPDATE SET role=excluded.role,delimiter=excluded.delimiter,
				subscribed=COALESCE(excluded.subscribed,folder_metadata.subscribed)`,folder.role,folder.delimiter,subscribed,account,folder.name); err != nil {
			return err
		}
	}
	encoded, err := json.Marshal(names)
	if err != nil { return err }
	_, err = tx.ExecContext(ctx,`DELETE FROM folders WHERE account_id=? AND name NOT IN (SELECT value FROM json_each(?))`,account,string(encoded))
	return err
}
