package backend

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// UIDNext is an observed server boundary; NextUID is the first UID not yet
// covered by forward discovery. They differ when a large burst needs another
// bounded sync. Neither value is inferred from message counts or local IDs.
const folderSyncMigration = `CREATE TABLE folder_sync_state (
	folder_id TEXT PRIMARY KEY NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
	uid_validity INTEGER NOT NULL CHECK(uid_validity BETWEEN 1 AND 4294967295),
	next_uid INTEGER NOT NULL CHECK(next_uid BETWEEN 1 AND 4294967295),
	uid_next INTEGER NOT NULL CHECK(uid_next BETWEEN next_uid AND 4294967295),
	history_before_uid INTEGER NOT NULL CHECK(history_before_uid BETWEEN 1 AND next_uid),
	last_sync_at INTEGER NOT NULL
);`

const (
	incrementalUIDLimit = 250
	messageFetchBatch = 50
)

type folderSyncCheckpoint struct {
	nextUID uint32
	uidNext uint32
	historyBeforeUID uint32
	highestModSeq uint64
	flagDeltaCycles int
}

func (s *Store) folderCheckpoint(ctx context.Context, account, name string, validity uint32) (folderSyncCheckpoint, error) {
	var state folderSyncCheckpoint
	var modSeq string
	err := s.db.QueryRowContext(ctx, `SELECT st.next_uid,st.uid_next,st.history_before_uid,st.highest_modseq,st.flag_delta_cycles
		FROM folder_sync_state st JOIN folders f ON f.id=st.folder_id
		JOIN imap_accounts a ON a.account_id=f.account_id
		WHERE f.account_id=? AND f.name=? AND f.uid_validity=? AND st.uid_validity=f.uid_validity
		AND a.reset_inbox=0`, account, name, validity).
		Scan(&state.nextUID, &state.uidNext, &state.historyBeforeUID, &modSeq, &state.flagDeltaCycles)
	if err == nil {
		state.highestModSeq, err = strconv.ParseUint(modSeq, 10, 64)
		return state, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return state, err
	}
	// Upgrade an existing v1 cache without skipping arrivals since its last
	// sync. Older holes in that cache remain eligible for historical backfill.
	var oldest, newest uint32
	err = s.db.QueryRowContext(ctx, `SELECT COALESCE(MIN(m.uid),0),COALESCE(MAX(m.uid),0)
		FROM messages m JOIN folders f ON f.id=m.folder_id
		JOIN imap_accounts a ON a.account_id=f.account_id
		WHERE f.account_id=? AND f.name=? AND f.uid_validity=? AND a.reset_inbox=0`,
		account, name, validity).Scan(&oldest, &newest)
	if err != nil {
		return state, err
	}
	if newest == ^uint32(0) {
		return state, ErrIMAPInbox
	}
	if newest != 0 {
		state.nextUID = newest + 1
		// v1 caches may have gaps anywhere before their newest UID.
		state.historyBeforeUID = state.nextUID
	}
	return state, nil
}

func saveFolderCheckpoint(ctx context.Context, tx *sql.Tx, folder string, validity uint32, state folderSyncCheckpoint) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO folder_sync_state
		(folder_id,uid_validity,next_uid,uid_next,history_before_uid,last_sync_at,highest_modseq,flag_delta_cycles)
		VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(folder_id) DO UPDATE SET
		uid_validity=excluded.uid_validity,next_uid=excluded.next_uid,
		uid_next=excluded.uid_next,history_before_uid=excluded.history_before_uid,
		last_sync_at=excluded.last_sync_at,highest_modseq=excluded.highest_modseq,
		flag_delta_cycles=excluded.flag_delta_cycles`,
		folder, validity, state.nextUID, state.uidNext, state.historyBeforeUID, time.Now().Unix(), strconv.FormatUint(state.highestModSeq, 10), state.flagDeltaCycles)
	return err
}

// selectNewUIDs validates a finite UID SEARCH result without expanding a
// server-provided huge range into memory. Return at most one sync's budget.
func selectNewUIDs(set imap.UIDSet, from, until uint32, limit int) ([]imap.UID, uint32, error) {
	if from == 0 || until < from || limit < 1 || set.Dynamic() {
		return nil, 0, ErrIMAPInbox
	}
	var previous uint32
	for _, r := range set {
		start, stop := uint32(r.Start), uint32(r.Stop)
		if start < from || stop < start || stop >= until || (previous != 0 && start <= previous) {
			return nil, 0, ErrIMAPInbox
		}
		previous = stop
	}
	result := make([]imap.UID, 0, limit)
	for _, r := range set {
		for uid := uint32(r.Start); uid <= uint32(r.Stop); uid++ {
			if len(result) == limit {
				return result, uint32(result[len(result)-1])+1, nil
			}
			result = append(result, imap.UID(uid))
		}
	}
	return result, until, nil
}

func (s *Store) discoverMessages(ctx context.Context, client *imapclient.Client, account, name string, selected *imap.SelectData, snapshot *inboxSnapshot) (map[uint32]bool, error) {
	state, err := s.folderCheckpoint(ctx, account, name, selected.UIDValidity)
	if err != nil {
		return nil, err
	}
	boundary := uint32(selected.UIDNext)
	if boundary == 0 || state.nextUID > boundary || state.uidNext > boundary {
		return nil, ErrIMAPInbox
	}
	seen := make(map[uint32]bool)
	bootstrap := state.nextUID == 0
	if bootstrap {
		// First activation of a mailbox generation: fetch only the most recent
		// messages. Historical discovery is independent of the forward cursor.
		if selected.NumMessages != 0 {
			count := min(uint32(inboxWindow), selected.NumMessages)
			var sequence imap.SeqSet
			sequence.AddRange(selected.NumMessages-count+1, selected.NumMessages)
			messages, err := fetchDiscoveryMessages(client, sequence, int(count), boundary)
			if err != nil {
				return nil, err
			}
			snapshot.messages = messages
		}
		state.nextUID = boundary
		state.historyBeforeUID = boundary
		if selected.NumMessages <= uint32(inboxWindow) {
			// The initial fetch covered every live message, even if early UIDs
			// were expunged and the first remaining UID is greater than one.
			state.historyBeforeUID = 1
		} else if len(snapshot.messages) != 0 {
			state.historyBeforeUID = snapshot.messages[0].UID
		}
	} else if state.nextUID < boundary {
		var requested imap.UIDSet
		// Never use n:*; a reversed IMAP range can include an already cached
		// message. A fixed upper bound also excludes arrivals after SELECT.
		requested.AddRange(imap.UID(state.nextUID), imap.UID(boundary-1))
		search, err := client.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{requested}}, nil).Wait()
		if err != nil {
			return nil, ErrIMAPInbox
		}
		set, ok := search.All.(imap.UIDSet)
		if !ok {
			return nil, ErrIMAPInbox
		}
		uids, next, err := selectNewUIDs(set, state.nextUID, boundary, incrementalUIDLimit)
		if err != nil {
			return nil, err
		}
		for batch := range slices.Chunk(uids, messageFetchBatch) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			messages, err := fetchDiscoveryMessages(client, imap.UIDSetNum(batch...), len(batch), boundary)
			if err != nil {
				return nil, err
			}
			snapshot.messages = append(snapshot.messages, messages...)
		}
		state.nextUID = next
	}
	// Keep first open responsive and give forward discovery priority over
	// history. Once caught up, scan a bounded historical UID page.
	if !bootstrap && state.nextUID == boundary && state.historyBeforeUID > 1 {
		if err := s.backfillHistory(ctx, client, account, name, selected.UIDValidity, &state, snapshot); err != nil {
			return nil, err
		}
	}
	for _, msg := range snapshot.messages {
		if seen[msg.UID] {
			return nil, ErrIMAPInbox
		}
		seen[msg.UID] = true
	}
	state.uidNext = boundary
	snapshot.checkpoint = &state
	return seen, nil
}

func fetchDiscoveryMessages(client *imapclient.Client, set imap.NumSet, count int, boundary uint32) ([]Message, error) {
	section := &imap.FetchItemBodySection{Peek: true, Partial: &imap.SectionPartial{Size: maxMessageBytes}}
	fetch := client.Fetch(set, &imap.FetchOptions{
		UID: true, Flags: true, Envelope: true, InternalDate: true,
		BodySection: []*imap.FetchItemBodySection{section},
		BodyStructure: &imap.FetchItemBodyStructure{Extended: true},
	})
	defer fetch.Close()
	seen := make(map[uint32]bool, count)
	messages := make([]Message, 0, count)
	uidSet, byUID := set.(imap.UIDSet)
	for item := fetch.Next(); item != nil; item = fetch.Next() {
		value := readIMAPMessage(item)
		if value.UID == 0 || value.UID >= boundary || seen[value.UID] ||
			len(messages) >= count || (byUID && !uidSet.Contains(imap.UID(value.UID))) {
			return nil, ErrIMAPInbox
		}
		seen[value.UID] = true
		messages = append(messages, value)
	}
	// A vanished UID between SEARCH and FETCH is retried on the next sync.
	// No partial response is allowed to advance the durable checkpoint.
	if err := fetch.Close(); err != nil || len(messages) != count {
		return nil, ErrIMAPInbox
	}
	slices.SortFunc(messages, func(a, b Message) int { return cmp.Compare(a.UID, b.UID) })
	return messages, nil
}
