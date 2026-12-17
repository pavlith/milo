package backend

import (
	"context"
	"slices"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// Bound historical work independently of forward discovery. The budget counts
// inspected live UIDs, including those already cached by an older release.
const historyUIDLimit = 100

// selectHistoricalUIDs returns the newest live UIDs strictly below before.
// It does not expand the entire server-provided range. A cursor of one means
// every older UID has been examined (including empty or expunged ranges).
func selectHistoricalUIDs(set imap.UIDSet, before uint32, limit int) ([]imap.UID, uint32, error) {
	if before == 0 || limit < 1 {
		return nil, 0, ErrIMAPInbox
	}
	if _, _, err := selectNewUIDs(set, 1, before, 1); err != nil {
		return nil, 0, err
	}
	result := make([]imap.UID, 0, limit)
	for i := len(set)-1; i >= 0; i-- {
		r := set[i]
		for uid := uint32(r.Stop); ; uid-- {
			if len(result) == limit {
				return result, uint32(result[len(result)-1]), nil
			}
			result = append(result, imap.UID(uid))
			if uid == uint32(r.Start) {
				break
			}
		}
	}
	return result, 1, nil
}

func (s *Store) backfillHistory(ctx context.Context, client *imapclient.Client, account, name string, validity uint32, state *folderSyncCheckpoint, snapshot *inboxSnapshot) error {
	before := state.historyBeforeUID
	if before <= 1 {
		return nil
	}
	var requested imap.UIDSet
	requested.AddRange(1, imap.UID(before-1))
	search, err := client.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{requested}}, nil).Wait()
	if err != nil {
		return ErrIMAPInbox
	}
	set, ok := search.All.(imap.UIDSet)
	if !ok {
		return ErrIMAPInbox
	}
	uids, next, err := selectHistoricalUIDs(set, before, historyUIDLimit)
	if err != nil {
		return err
	}
	if len(uids) == 0 {
		state.historyBeforeUID = next
		return nil
	}

	// v1 caches can have holes anywhere before the forward checkpoint. Read
	// only the examined UID interval and avoid downloading cached bodies.
	candidates := make(map[uint32]bool, len(uids))
	for _, uid := range uids {
		candidates[uint32(uid)] = true
	}
	rows, err := s.db.QueryContext(ctx, `SELECT m.uid FROM messages m
		JOIN folders f ON f.id=m.folder_id
		JOIN imap_accounts a ON a.account_id=f.account_id
		WHERE f.account_id=? AND f.name=? AND f.uid_validity=? AND a.reset_inbox=0
		AND m.uid>=? AND m.uid<?`, account, name, validity, uint32(uids[len(uids)-1]), before)
	if err != nil {
		return err
	}
	for rows.Next() {
		var uid uint32
		if err := rows.Scan(&uid); err != nil {
			rows.Close()
			return err
		}
		delete(candidates, uid)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	missing := make([]imap.UID, 0, len(candidates))
	for _, uid := range uids {
		if candidates[uint32(uid)] {
			missing = append(missing, uid)
		}
	}
	for batch := range slices.Chunk(missing, messageFetchBatch) {
		if err := ctx.Err(); err != nil {
			return err
		}
		messages, err := fetchDiscoveryMessages(client, imap.UIDSetNum(batch...), len(batch), before)
		if err != nil {
			return err
		}
		snapshot.messages = append(snapshot.messages, messages...)
	}
	// The caller commits both cursors, all bodies and the index journal in
	// the same transaction. An interrupted or incomplete FETCH advances none.
	state.historyBeforeUID = next
	return nil
}
