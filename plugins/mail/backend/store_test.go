package backend

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
)

func TestStoreFixture(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	for _, statement := range []string{
		"INSERT INTO accounts VALUES ('fixture', 'fixture@example.invalid')",
		"INSERT INTO folders VALUES ('inbox', 'fixture', 'INBOX', 1)",
		"INSERT INTO folders VALUES ('sent', 'fixture', 'Sent', 1)",
		"INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body) VALUES ('inbox',1,'One','sender@example.invalid',1,1,'first'),('inbox',2,'Two','sender@example.invalid',2,0,'second'),('inbox',3,'Three','sender@example.invalid',3,1,'third'),('sent',1,'Other','sender@example.invalid',4,0,'other')",
	} {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	first, err := s.ListMessages(ctx, "inbox", 0, 2)
	if err != nil || len(first.Messages) != 2 || first.Messages[0].UID != 3 || first.Messages[1].UID != 2 || first.NextBeforeID == 0 {
		t.Fatalf("first page: %+v, %v", first, err)
	}
	second, err := s.ListMessages(ctx, "inbox", first.NextBeforeID, 2)
	if err != nil || len(second.Messages) != 1 || second.Messages[0].UID != 1 || second.NextBeforeID != 0 {
		t.Fatalf("second page: %+v, %v", second, err)
	}
	if first.Messages[0].Preview != "third" {
		t.Fatalf("preview: %q", first.Messages[0].Preview)
	}
	unread, err := s.filteredMessages(ctx, "inbox", 0, 1, "", true)
	if err != nil || len(unread.Messages) != 1 || unread.Messages[0].UID != 3 || unread.NextBeforeID == 0 {
		t.Fatalf("unread page: %+v, %v", unread, err)
	}
	remaining, err := s.filteredMessages(ctx, "inbox", unread.NextBeforeID, 1, "", true)
	if err != nil || len(remaining.Messages) != 1 || remaining.Messages[0].UID != 1 || remaining.NextBeforeID != 0 {
		t.Fatalf("remaining unread: %+v, %v", remaining, err)
	}
	filtered, err := s.filteredMessages(ctx, "inbox", 0, 20, "Two", true)
	if err != nil || len(filtered.Messages) != 0 {
		t.Fatalf("search and unread: %+v, %v", filtered, err)
	}
	m, err := s.ReadMessage(ctx, "inbox", first.Messages[0].ID)
	if err != nil || m.TextBody != "third" || !m.Unread {
		t.Fatalf("message: %+v, %v", m, err)
	}
	if _, err := s.ReadMessage(ctx, "sent", m.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("cross-folder access: %v", err)
	}
	if _, err := s.ListMessages(ctx, "inbox", 0, MaxPageSize+1); err == nil {
		t.Fatal("oversized page accepted")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.ListMessages(cancelled, "inbox", 0, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled query: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, err := reopened.ReadMessage(ctx, "inbox", m.ID); err != nil {
		t.Fatal(err)
	}
}

func TestStoreRejectsPreReleaseSchema(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	var version int
	if err := store.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != 12 {
		t.Fatalf("initial schema version: %d, %v", version, err)
	}
	if _, err := store.db.ExecContext(ctx, "PRAGMA application_id = 0; PRAGMA user_version = 6"); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if reopened, err := Open(ctx, dir); err == nil {
		_ = reopened.Close()
		t.Fatal("pre-release schema accepted")
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "mail.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != 6 {
		t.Fatalf("rejected schema modified: %d, %v", version, err)
	}
}

func TestStoreRejectsFutureSchema(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "PRAGMA user_version = 999"); err != nil {
		_ = s.Close()
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if opened, err := Open(ctx, dir); err == nil {
		_ = opened.Close()
		t.Fatal("future schema accepted")
	}
}

func TestStoreRejectsNonRegularFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "mail.sqlite"), 0700); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(context.Background(), dir); err == nil {
		_ = s.Close()
		t.Fatal("non-regular database accepted")
	}
}

func TestLocalMessageFlagsAndCounts(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	folder := "milo-demo-inbox"
	page, err := store.ListMessages(ctx, folder, 0, 20)
	if err != nil || len(page.Messages) != 2 {
		t.Fatalf("demo page: %+v, %v", page, err)
	}
	ids := []int64{page.Messages[0].ID, page.Messages[1].ID}
	if err := store.setUnread(ctx, folder, ids, false, nil, nil); err != nil {
		t.Fatal(err)
	}
	entry, err := store.readFolder(ctx, folder)
	if err != nil || entry.Unread != 0 {
		t.Fatalf("read count: %+v, %v", entry, err)
	}
	if err := store.setUnread(ctx, folder, ids, true, nil, nil); err != nil {
		t.Fatal(err)
	}
	entry, err = store.readFolder(ctx, folder)
	if err != nil || entry.Unread != 2 {
		t.Fatalf("unread count: %+v, %v", entry, err)
	}
	if err := store.setUnread(ctx, "milo-demo-sent", ids, false, nil, nil); !errors.Is(err, ErrMessageStale) {
		t.Fatalf("cross-folder batch: %v", err)
	}
	if err := store.setUnread(ctx, folder, []int64{ids[0], ids[0]}, false, nil, nil); !errors.Is(err, ErrMessageFlags) {
		t.Fatalf("duplicate batch: %v", err)
	}
	if err := store.setFavorite(ctx, folder, ids, true, nil, nil); err != nil {
		t.Fatal(err)
	}
	favorite, err := store.filteredMailboxMessages(ctx, folder, 0, 1, "", false, true)
	if err != nil || len(favorite.Messages) != 1 || !favorite.Messages[0].Flagged || favorite.NextBeforeID == 0 {
		t.Fatalf("favorite page: %+v, %v", favorite, err)
	}
	remaining, err := store.filteredMailboxMessages(ctx, folder, favorite.NextBeforeID, 1, "", false, true)
	if err != nil || len(remaining.Messages) != 1 || remaining.NextBeforeID != 0 {
		t.Fatalf("favorite remainder: %+v, %v", remaining, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if m, err := reopened.ReadMessage(ctx, folder, ids[0]); err != nil || !m.Flagged || !m.Unread {
		t.Fatalf("persisted flags: %+v, %v", m, err)
	}
	if err := reopened.setFavorite(ctx, folder, ids, false, nil, nil); err != nil {
		t.Fatal(err)
	}
	if page, err := reopened.filteredMailboxMessages(ctx, folder, 0, 20, "", false, true); err != nil || len(page.Messages) != 0 {
		t.Fatalf("unstar: %+v, %v", page, err)
	}
}

func TestFolderSyncMigrationPreservesCache(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "mail.sqlite", schema+indexChangesSchema)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"INSERT INTO accounts VALUES ('old','old@example.invalid')",
		"INSERT INTO folders VALUES ('old-inbox','old','INBOX',42)",
		"INSERT INTO imap_accounts(account_id,host,port,username) VALUES ('old','old.example.invalid',993,'old')",
		"INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body) VALUES ('old-inbox',10,'Old','sender',1,1,'body'),('old-inbox',30,'New','sender',2,1,'body')",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			db.Close()
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	page, err := store.ListMessages(ctx, "old-inbox", 0, 20)
	if err != nil || len(page.Messages) != 2 || page.Messages[0].ID != 2 || page.Messages[1].ID != 1 {
		t.Fatalf("migration lost identity: %+v, %v", page, err)
	}
	state, err := store.folderCheckpoint(ctx, "old", "INBOX", 42)
	if err != nil || state.nextUID != 31 || state.historyBeforeUID != 31 {
		t.Fatalf("upgrade checkpoint: %+v, %v", state, err)
	}
	state, err = store.folderCheckpoint(ctx, "old", "INBOX", 43)
	if err != nil || state.nextUID != 0 {
		t.Fatalf("wrong generation checkpoint: %+v, %v", state, err)
	}
}
