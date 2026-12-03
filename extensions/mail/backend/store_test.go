package backend

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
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
