package backend

import (
	"context"
	"slices"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

const cachedUIDBatch = 250

type cachedMessageFlags struct {
	uid uint32
	unread bool
	flagged bool
}

// reconcileCachedMessages checks previously cached UIDs outside the newest
// discovery window. Never infer a deletion from a truncated message list.
// A successful UID FETCH may omit expunged UIDs; a failed command cannot
// establish absence and prevents the entire snapshot from being committed.
func (s *Store) reconcileCachedMessages(ctx context.Context, client *imapclient.Client, accountID, name string, snapshot *inboxSnapshot, discovered map[uint32]bool) error {
	rows, err := s.db.QueryContext(ctx, `SELECT m.uid FROM messages m
		JOIN folders f ON f.id=m.folder_id
		JOIN imap_accounts a ON a.account_id=f.account_id
		WHERE f.account_id=? AND f.name=? AND f.uid_validity=? AND a.reset_inbox=0
		ORDER BY m.uid`, accountID, name, snapshot.uidValidity)
	if err != nil {
		return err
	}
	var cached []uint32
	for rows.Next() {
		var uid uint32
		if err := rows.Scan(&uid); err != nil {
			rows.Close()
			return err
		}
		if !discovered[uid] {
			cached = append(cached, uid)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for batch := range slices.Chunk(cached, cachedUIDBatch) {
		if err := ctx.Err(); err != nil {
			return err
		}
		flags, deleted, err := fetchCachedUIDFlags(client, batch)
		if err != nil {
			return err
		}
		snapshot.cachedFlags = append(snapshot.cachedFlags, flags...)
		snapshot.deletedUIDs = append(snapshot.deletedUIDs, deleted...)
	}
	return nil
}

func fetchCachedUIDFlags(client *imapclient.Client, uids []uint32) ([]cachedMessageFlags, []uint32, error) {
	var set imap.UIDSet
	requested := make(map[uint32]bool, len(uids))
	for _, uid := range uids {
		set.AddNum(imap.UID(uid))
		requested[uid] = true
	}
	fetch := client.Fetch(set, &imap.FetchOptions{UID: true, Flags: true})
	defer fetch.Close()
	found := make(map[uint32]bool, len(uids))
	flags := make([]cachedMessageFlags, 0, len(uids))
	for message := fetch.Next(); message != nil; message = fetch.Next() {
		var value cachedMessageFlags
		var hasFlags bool
		for item := message.Next(); item != nil; item = message.Next() {
			switch item := item.(type) {
			case imapclient.FetchItemDataUID:
				value.uid = uint32(item.UID)
			case imapclient.FetchItemDataFlags:
				hasFlags = true
				value.unread = !slices.Contains(item.Flags, imap.FlagSeen)
				value.flagged = slices.Contains(item.Flags, imap.FlagFlagged)
			}
		}
		if !hasFlags || !requested[value.uid] || found[value.uid] {
			return nil, nil, ErrIMAPInbox
		}
		found[value.uid] = true
		flags = append(flags, value)
	}
	if err := fetch.Close(); err != nil {
		return nil, nil, ErrIMAPInbox
	}
	var deleted []uint32
	for _, uid := range uids {
		if !found[uid] {
			deleted = append(deleted, uid)
		}
	}
	return flags, deleted, nil
}
