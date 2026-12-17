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
func (s *Store) reconcileCachedMessages(ctx context.Context, client *imapclient.Client, accountID, name string, snapshot *inboxSnapshot, discovered map[uint32]bool, condstore bool, mailboxModSeq uint64) error {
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
	state := snapshot.checkpoint
	if state != nil && useCondstore(condstore, len(cached), *state, mailboxModSeq) {
		flags, deleted, err := reconcileChangedUIDs(ctx, client, cached, state.uidNext, state.highestModSeq)
		if err == nil {
			snapshot.cachedFlags = append(snapshot.cachedFlags, flags...)
			snapshot.deletedUIDs = append(snapshot.deletedUIDs, deleted...)
			state.highestModSeq = mailboxModSeq
			state.flagDeltaCycles++
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Discard the failed delta and reconcile every cached UID normally.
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
	if state != nil {
		state.flagDeltaCycles = 0
		state.highestModSeq = 0
		if condstore {
			// Advance only to the baseline observed at SELECT, not a later
			// FETCH MODSEQ, so concurrent changes remain eligible.
			state.highestModSeq = mailboxModSeq
		}
	}
	return nil
}

func fetchCachedUIDFlags(client *imapclient.Client, uids []uint32) ([]cachedMessageFlags, []uint32, error) {
	return fetchUIDFlags(client, uids, 0)
}

func fetchUIDFlags(client *imapclient.Client, uids []uint32, changedSince uint64) ([]cachedMessageFlags, []uint32, error) {
	var set imap.UIDSet
	requested := make(map[uint32]bool, len(uids))
	for _, uid := range uids {
		set.AddNum(imap.UID(uid))
		requested[uid] = true
	}
	fetch := client.Fetch(set, &imap.FetchOptions{UID: true, Flags: true, ModSeq: changedSince != 0, ChangedSince: changedSince})
	defer fetch.Close()
	found := make(map[uint32]bool, len(uids))
	flags := make([]cachedMessageFlags, 0, len(uids))
	for message := fetch.Next(); message != nil; message = fetch.Next() {
		var value cachedMessageFlags
		var hasFlags bool
		var modSeq uint64
		for item := message.Next(); item != nil; item = message.Next() {
			switch item := item.(type) {
			case imapclient.FetchItemDataUID:
				value.uid = uint32(item.UID)
			case imapclient.FetchItemDataModSeq:
				modSeq = item.ModSeq
			case imapclient.FetchItemDataFlags:
				hasFlags = true
				value.unread = !slices.Contains(item.Flags, imap.FlagSeen)
				value.flagged = slices.Contains(item.Flags, imap.FlagFlagged)
			}
		}
		if !hasFlags || !requested[value.uid] || found[value.uid] || (changedSince != 0 && modSeq <= changedSince) {
			return nil, nil, ErrIMAPInbox
		}
		found[value.uid] = true
		flags = append(flags, value)
	}
	if err := fetch.Close(); err != nil {
		return nil, nil, ErrIMAPInbox
	}
	// Omission in a delta means unchanged, not deleted.
	if changedSince != 0 {
		return flags, nil, nil
	}
	var deleted []uint32
	for _, uid := range uids {
		if !found[uid] {
			deleted = append(deleted, uid)
		}
	}
	return flags, deleted, nil
}
