package backend

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/emersion/go-imap/v2"
)

func TestCondstorePolicy(t *testing.T) {
	state := folderSyncCheckpoint{highestModSeq: 20}
	if !useCondstore(true, condstoreMinCached, state, 21) {
		t.Fatal("eligible mailbox rejected")
	}
	if useCondstore(false, condstoreMinCached, state, 21) ||
		useCondstore(true, condstoreMinCached-1, state, 21) ||
		useCondstore(true, condstoreMinCached, state, 0) ||
		useCondstore(true, condstoreMinCached, state, 19) ||
		useCondstore(true, condstoreMinCached, folderSyncCheckpoint{}, 21) {
		t.Fatal("unsafe delta accepted")
	}
	state.flagDeltaCycles = condstoreMaxDeltaCycles
	if useCondstore(true, condstoreMinCached, state, 21) {
		t.Fatal("periodic full sweep skipped")
	}
}

func TestCondstoreDeletionIsIndependentOfFlags(t *testing.T) {
	cached := []uint32{1, 2, 5, 8}
	remote := imap.UIDSet{{Start: 1, Stop: 2}, {Start: 8, Stop: 9}}
	existing, deleted, err := splitExistingUIDs(cached, remote, 10)
	if err != nil || !slices.Equal(existing, []uint32{1, 2, 8}) || !slices.Equal(deleted, []uint32{5}) {
		t.Fatalf("existence: %v %v %v", existing, deleted, err)
	}
	for _, invalid := range []imap.UIDSet{
		{{Start: 1, Stop: 0}},
		{{Start: 1, Stop: 10}},
	} {
		if _, _, err := splitExistingUIDs(cached, invalid, 10); !errors.Is(err, ErrIMAPInbox) {
			t.Fatalf("invalid search accepted: %v", err)
		}
	}
}

func TestCondstoreCheckpointRoundTrip(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	id, err := store.AddIMAPAccount(ctx, IMAPConfig{Address: "mail@example.invalid", Host: "mail.example.invalid", Username: "mail", Port: 993})
	if err != nil {
		t.Fatal(err)
	}
	state := folderSyncCheckpoint{nextUID: 10, uidNext: 10, historyBeforeUID: 1, highestModSeq: math.MaxUint64, flagDeltaCycles: 8}
	if err := store.saveInbox(ctx, id, inboxSnapshot{uidValidity: 42, checkpoint: &state}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.folderCheckpoint(ctx, id, inboxName, 42)
	if err != nil || got != state {
		t.Fatalf("checkpoint: %+v %v", got, err)
	}
	got, err = store.folderCheckpoint(ctx, id, inboxName, 43)
	if err != nil || got.highestModSeq != 0 || got.flagDeltaCycles != 0 {
		t.Fatalf("old generation reused: %+v %v", got, err)
	}
}
