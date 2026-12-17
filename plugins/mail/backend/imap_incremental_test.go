package backend

import (
	"errors"
	"net"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

func TestSelectNewUIDs(t *testing.T) {
	set := imap.UIDSet{{Start: 10, Stop: 12}, {Start: 20, Stop: 30}}
	uids, next, err := selectNewUIDs(set, 10, 100, 4)
	if err != nil || len(uids) != 4 || uids[3] != 20 || next != 21 {
		t.Fatalf("bounded search: %v %d %v", uids, next, err)
	}
	uids, next, err = selectNewUIDs(nil, 21, 100, 4)
	if err != nil || len(uids) != 0 || next != 100 {
		t.Fatalf("sparse mailbox: %v %d %v", uids, next, err)
	}
	for _, invalid := range []imap.UIDSet{
		{{Start: 9, Stop: 12}},
		{{Start: 99, Stop: 100}},
		{{Start: 10, Stop: 0}},
		{{Start: 15, Stop: 20}, {Start: 18, Stop: 25}},
	} {
		if _, _, err := selectNewUIDs(invalid, 10, 100, 4); !errors.Is(err, ErrIMAPInbox) {
			t.Fatalf("invalid result accepted: %v, %v", invalid, err)
		}
	}
}

func TestIncrementalUIDBurstAndRestart(t *testing.T) {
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
	appendFixture(t, user, "Initial")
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
	sync := func() {
		t.Helper()
		if err := store.syncInbox(ctx, account, credentials, roots); err != nil {
			t.Fatal(err)
		}
	}
	folder := remoteFolderID(account, inboxName)
	assertCount := func(want int) {
		t.Helper()
		var got int
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM messages WHERE folder_id=?", folder).Scan(&got); err != nil || got != want {
			t.Fatalf("message count: %d want %d, %v", got, want, err)
		}
	}
	sync()
	assertCount(1)
	for i := 0; i < incrementalUIDLimit+7; i++ {
		appendFixture(t, user, "Burst")
	}
	sync()
	assertCount(incrementalUIDLimit+1)
	var next, boundary uint32
	if err := store.db.QueryRowContext(ctx, "SELECT next_uid,uid_next FROM folder_sync_state WHERE folder_id=?", folder).Scan(&next, &boundary); err != nil || next != incrementalUIDLimit+2 || boundary != incrementalUIDLimit+9 {
		t.Fatalf("partial checkpoint: %d/%d, %v", next, boundary, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	sync()
	assertCount(incrementalUIDLimit+8)
	sync()
	assertCount(incrementalUIDLimit+8)
	if err := store.db.QueryRowContext(ctx, "SELECT next_uid,uid_next FROM folder_sync_state WHERE folder_id=?", folder).Scan(&next, &boundary); err != nil || next != boundary {
		t.Fatalf("final checkpoint: %d/%d, %v", next, boundary, err)
	}
}
