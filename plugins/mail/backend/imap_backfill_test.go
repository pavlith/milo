package backend

import (
	"errors"
	"net"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

func TestSelectHistoricalUIDs(t *testing.T) {
	set := imap.UIDSet{{Start: 2, Stop: 5}, {Start: 20, Stop: 24}}
	got, next, err := selectHistoricalUIDs(set, 30, 6)
	if err != nil || len(got) != 6 || got[0] != 24 || got[5] != 5 || next != 5 {
		t.Fatalf("reverse sparse scan: %v %d %v", got, next, err)
	}
	got, next, err = selectHistoricalUIDs(imap.UIDSet{{Start: 2, Stop: 4}}, 5, 6)
	if err != nil || len(got) != 3 || next != 1 {
		t.Fatalf("end of history: %v %d %v", got, next, err)
	}
	got, next, err = selectHistoricalUIDs(nil, 5, 6)
	if err != nil || len(got) != 0 || next != 1 {
		t.Fatalf("empty history: %v %d %v", got, next, err)
	}
	if _, _, err := selectHistoricalUIDs(imap.UIDSet{{Start: 1, Stop: 5}}, 5, 6); !errors.Is(err, ErrIMAPInbox) {
		t.Fatalf("out-of-bound UID accepted: %v", err)
	}
}

func TestHistoricalBackfillRestartAndPagination(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	listener, roots := fixtureTLS(t)
	user := imapmemserver.NewUser(fixtureUser, fixturePassword)
	if err := user.Create(inboxName, nil); err != nil {
		t.Fatal(err)
	}
	total := inboxWindow+historyUIDLimit+7
	for i := 0; i < total; i++ {
		appendFixture(t, user, "History")
	}
	mem := imapmemserver.New()
	mem.AddUser(user)
	server := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return mem.NewSession(), nil, nil
		},
	})
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Errorf("fixture: %v", err)
		}
	}()
	t.Cleanup(func() { _ = server.Close() })
	account, err := store.AddIMAPAccount(ctx, fixtureConfig(listener))
	if err != nil {
		t.Fatal(err)
	}
	credentials := fixtureSecret{id: account, password: fixturePassword}
	folder := remoteFolderID(account, inboxName)
	sync := func() {
		t.Helper()
		if err := store.syncInbox(ctx, account, credentials, roots); err != nil {
			t.Fatal(err)
		}
	}
	assertState := func(wantCount int, wantBefore uint32) {
		t.Helper()
		var count int
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM messages WHERE folder_id=?", folder).Scan(&count); err != nil || count != wantCount {
			t.Fatalf("count: %d want %d %v", count, wantCount, err)
		}
		var before uint32
		if err := store.db.QueryRowContext(ctx, "SELECT history_before_uid FROM folder_sync_state WHERE folder_id=?", folder).Scan(&before); err != nil || before != wantBefore {
			t.Fatalf("history cursor: %d want %d %v", before, wantBefore, err)
		}
	}
	sync()
	assertState(inboxWindow, uint32(historyUIDLimit+8))
	first, err := store.ListMessages(ctx, folder, 0, inboxWindow)
	if err != nil || len(first.Messages) != inboxWindow || first.Messages[0].UID != uint32(total) {
		t.Fatalf("initial page: %+v %v", first, err)
	}
	// Include a cached UID in the reverse scan to simulate a migrated cache
	// with holes; the existing identity must survive without duplicate rows.
	if _, err := store.db.ExecContext(ctx, "UPDATE folder_sync_state SET history_before_uid=history_before_uid+1 WHERE folder_id=?", folder); err != nil {
		t.Fatal(err)
	}
	sync()
	assertState(inboxWindow+historyUIDLimit-1, 9)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	appendFixture(t, user, "New arrival")
	sync()
	assertState(total+1, 1)
	sync()
	assertState(total+1, 1)
	page, err := store.ListMessages(ctx, folder, 0, 2)
	if err != nil || len(page.Messages) != 2 || page.Messages[0].UID != uint32(total+1) || page.Messages[1].ID != first.Messages[0].ID {
		t.Fatalf("newest page: %+v %v", page, err)
	}
	// A backfilled row has a higher local ID than the old cursor but a lower
	// UID. It must appear in subsequent pages rather than before the cursor.
	cursor := first.Messages[len(first.Messages)-1].ID
	next, err := store.ListMessages(ctx, folder, cursor, 10)
	if err != nil || len(next.Messages) != 10 || next.Messages[0].UID != uint32(total-inboxWindow) || next.Messages[0].ID <= cursor {
		t.Fatalf("historical page: %+v %v", next, err)
	}
}
