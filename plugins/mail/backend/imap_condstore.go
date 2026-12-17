package backend

import (
	"context"
	"slices"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// Inspired by Aerion's periodic full-reconciliation policy. Store MODSEQ as
// decimal text: the protocol uses uint64 and SQLite INTEGER is signed.
const condstoreMigration = `ALTER TABLE folder_sync_state ADD COLUMN highest_modseq TEXT NOT NULL DEFAULT '0';
ALTER TABLE folder_sync_state ADD COLUMN flag_delta_cycles INTEGER NOT NULL DEFAULT 0 CHECK(flag_delta_cycles BETWEEN 0 AND 9);`

const (
	condstoreMinCached = 2000
	condstoreMaxDeltaCycles = 9
)

func useCondstore(supported bool, cached int, state folderSyncCheckpoint, observed uint64) bool {
	return supported && cached >= condstoreMinCached &&
		state.highestModSeq != 0 && observed >= state.highestModSeq &&
		state.flagDeltaCycles >= 0 && state.flagDeltaCycles < condstoreMaxDeltaCycles
}

// UID SEARCH independently establishes existence because CHANGEDSINCE
// is not an expunge feed. Never treat missing changed flags as deletion.
func splitExistingUIDs(cached []uint32, remote imap.UIDSet, boundary uint32) (existing, deleted []uint32, err error) {
	if _, _, err := selectNewUIDs(remote, 1, boundary, 1); err != nil {
		return nil, nil, err
	}
	for _, uid := range cached {
		if uid == 0 || uid >= boundary {
			return nil, nil, ErrIMAPInbox
		}
		if remote.Contains(imap.UID(uid)) {
			existing = append(existing, uid)
		} else {
			deleted = append(deleted, uid)
		}
	}
	return existing, deleted, nil
}

func reconcileChangedUIDs(ctx context.Context, client *imapclient.Client, cached []uint32, boundary uint32, previous uint64) ([]cachedMessageFlags, []uint32, error) {
	if boundary <= 1 || previous == 0 {
		return nil, nil, ErrIMAPInbox
	}
	var requested imap.UIDSet
	requested.AddRange(1, imap.UID(boundary-1))
	search, err := client.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{requested}}, nil).Wait()
	if err != nil {
		return nil, nil, ErrIMAPInbox
	}
	remote, ok := search.All.(imap.UIDSet)
	if !ok {
		return nil, nil, ErrIMAPInbox
	}
	existing, deleted, err := splitExistingUIDs(cached, remote, boundary)
	if err != nil {
		return nil, nil, err
	}
	var flags []cachedMessageFlags
	for batch := range slices.Chunk(existing, cachedUIDBatch) {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		changed, _, err := fetchUIDFlags(client, batch, previous)
		if err != nil {
			return nil, nil, err
		}
		flags = append(flags, changed...)
	}
	return flags, deleted, nil
}
