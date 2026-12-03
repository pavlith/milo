package backend

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"strconv"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

const maxSeenBatch = 20

var ErrMessageFlags = errors.New("could not update message flags")
var ErrMessageStale = errors.New("mailbox changed; synchronize before changing flags")

// setUnread changes only the requested cached rows. For an IMAP account it
// confirms the remote flag before updating SQLite; no offline success is faked.
func (s *Store) setUnread(ctx context.Context, folder string, ids []int64, unread bool, credentials CredentialStore, roots *x509.CertPool) error {
	return s.setMessageFlag(ctx, folder, ids, imap.FlagSeen, !unread, credentials, roots)
}

func (s *Store) setFavorite(ctx context.Context, folder string, ids []int64, favorite bool, credentials CredentialStore, roots *x509.CertPool) error {
	return s.setMessageFlag(ctx, folder, ids, imap.FlagFlagged, favorite, credentials, roots)
}

func (s *Store) setMessageFlag(ctx context.Context, folder string, ids []int64, flag imap.Flag, enabled bool, credentials CredentialStore, roots *x509.CertPool) error {
	column, value := "unread", !enabled
	switch flag {
	case imap.FlagSeen:
	case imap.FlagFlagged:
		column, value = "flagged", enabled
	default:
		return ErrMessageFlags
	}
	if folder == "" || len(ids) == 0 || len(ids) > maxSeenBatch {
		return ErrMessageFlags
	}
	unique := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id <= 0 || unique[id] {
			return ErrMessageFlags
		}
		unique[id] = true
	}
	var account, name string
	var validity uint32
	var remote, reset bool
	var config IMAPConfig
	if err := s.db.QueryRowContext(ctx, "SELECT account_id FROM folders WHERE id=?", folder).Scan(&account); err != nil {
		return err
	}
	if _, busy := s.inboxSyncs.LoadOrStore(account, struct{}{}); busy {
		return ErrIMAPSyncRunning
	}
	defer s.inboxSyncs.Delete(account)
	err := s.db.QueryRowContext(ctx, `SELECT f.account_id,f.name,f.uid_validity,i.account_id IS NOT NULL,
		COALESCE(i.reset_inbox,0),COALESCE(i.host,''),COALESCE(i.port,0),COALESCE(i.username,'')
		FROM folders f LEFT JOIN imap_accounts i ON f.account_id=i.account_id WHERE f.id=? AND f.account_id=?`, folder, account).
		Scan(&account, &name, &validity, &remote, &reset, &config.Host, &config.Port, &config.Username)
	if err != nil {
		return err
	}
	if remote && (reset || name != inboxName) {
		return ErrMessageStale
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	// Check all IDs and folder scope before any remote mutation.
	rows, err := s.db.QueryContext(ctx, `SELECT uid FROM messages WHERE folder_id=? AND id IN (SELECT value FROM json_each(?))`, folder, string(encoded))
	if err != nil {
		return err
	}
	var uids []uint32
	for rows.Next() {
		var uid uint32
		if err := rows.Scan(&uid); err != nil {
			rows.Close()
			return err
		}
		uids = append(uids, uid)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(uids) != len(ids) {
		return ErrMessageStale
	}
	if remote {
		if credentials == nil {
			return ErrCredentialUnavailable
		}
		password, err := credentials.Get(ctx, account)
		if err != nil || len(password) == 0 {
			return ErrCredentialUnavailable
		}
		if err := storeMessageFlag(ctx, config, string(password), roots, name, validity, uids, flag, enabled); err != nil {
			return err
		}
	}
	result, err := s.db.ExecContext(ctx, `UPDATE messages SET `+column+`=? WHERE folder_id=? AND id IN (SELECT value FROM json_each(?))`, value, folder, string(encoded))
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return ErrMessageStale
	}
	return nil
}

func storeMessageFlag(ctx context.Context, config IMAPConfig, password string, roots *x509.CertPool, folder string, validity uint32, uids []uint32, flag imap.Flag, enabled bool) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	dialer := net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(config.Host, strconv.Itoa(int(config.Port))))
	if err != nil {
		return ErrIMAPConnection
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	secure := tls.Client(conn, &tls.Config{ServerName: config.Host, RootCAs: roots, MinVersion: tls.VersionTLS12})
	if err := secure.HandshakeContext(ctx); err != nil {
		return ErrIMAPConnection
	}
	client := imapclient.New(secure, nil)
	defer client.Close()
	if err := client.WaitGreeting(); err != nil {
		return ErrIMAPConnection
	}
	if err := client.Login(config.Username, password).Wait(); err != nil {
		return ErrIMAPLogin
	}
	selected, err := client.Select(folder, nil).Wait()
	if err != nil || selected.UIDValidity != validity {
		return ErrMessageStale
	}
	var set imap.UIDSet
	for _, uid := range uids {
		set.AddNum(imap.UID(uid))
	}
	op := imap.StoreFlagsAdd
	if !enabled {
		op = imap.StoreFlagsDel
	}
	if err := client.Store(set, &imap.StoreFlags{Op: op, Flags: []imap.Flag{flag}}, nil).Close(); err != nil {
		return ErrMessageFlags
	}
	// STORE may succeed for an empty UID set on the server. Confirm every
	// requested UID and flag using a bounded FETCH before updating the cache.
	fetch := client.Fetch(set, &imap.FetchOptions{UID: true, Flags: true})
	defer fetch.Close()
	confirmed := make(map[uint32]bool, len(uids))
	for item := fetch.Next(); item != nil; item = fetch.Next() {
		var uid uint32
		var valid bool
		for data := item.Next(); data != nil; data = item.Next() {
			switch data := data.(type) {
			case imapclient.FetchItemDataUID:
				uid = uint32(data.UID)
			case imapclient.FetchItemDataFlags:
				valid = slices.Contains(data.Flags, flag) == enabled
			}
		}
		if uid != 0 && valid {
			confirmed[uid] = true
		}
	}
	if err := fetch.Close(); err != nil {
		return ErrMessageFlags
	}
	for _, uid := range uids {
		if !confirmed[uid] {
			return ErrMessageFlags
		}
	}
	return nil
}
