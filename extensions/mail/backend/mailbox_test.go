package backend

import (
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestMailboxSearchAndFolderScope(t *testing.T) {
	ctx := t.Context()
	h := Handler()
	if err := h.Activate(ctx, nil, protocol.Init{ID: ID, DataDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	defer h.Deactivate(ctx)
	read := func(method, input string, target any) {
		t.Helper()
		data, err := h.QueryData(ctx, ID, protocol.DataRequest{ID: ID + "." + method, Input: json.RawMessage(input)})
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, target); err != nil {
			t.Fatal(err)
		}
	}
	var start accountJob
	read("imap-status", "{}", &start)
	if err := h.Actions[ID+".demo"](ctx, nil); err != nil {
		t.Fatal(err)
	}
	var current accountJob
	read("imap-status", "{}", &current)
	if current.Revision <= start.Revision {
		t.Fatal("demo changes must invalidate live mailbox surfaces")
	}

	var folders FolderPage
	read("folders", `{"account":"milo-demo-account","limit":1}`, &folders)
	if len(folders.Folders) != 1 || folders.Next == "" {
		t.Fatalf("unexpected first folder page: %+v", folders)
	}
	var selected FolderEntry
	read("folder", `{"id":"milo-demo-sent"}`, &selected)
	if selected.ID != "milo-demo-sent" || selected.Remote {
		t.Fatalf("could not restore the selected folder outside the first page: %+v", selected)
	}

	var page Page
	read("messages", `{"folderId":"milo-demo-inbox","limit":1,"search":"TEAM@"}`, &page)
	if len(page.Messages) != 1 || page.Messages[0].Subject != "Welcome to Milo" || page.Messages[0].ReceivedAt == 0 || !page.Messages[0].Unread {
		t.Fatalf("search missed an older matching message: %+v", page)
	}
	read("messages", `{"folderId":"milo-demo-inbox","limit":10,"search":"Example sent"}`, &page)
	if len(page.Messages) != 0 {
		t.Fatalf("search escaped folder scope: %+v", page)
	}
}

func TestConnectionChangesKeepCacheUntilNextSuccess(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account := IMAPConfig{Address: "mail@example.invalid", Username: "mail@example.invalid", Host: "old.example.invalid", Port: 993}
	id, err := store.AddIMAPAccount(ctx, account)
	if err != nil {
		t.Fatal(err)
	}
	save := func() MessageSummary {
		t.Helper()
		err := store.saveInbox(ctx, id, inboxSnapshot{uidValidity: 1, messages: []Message{{
			MessageSummary: MessageSummary{UID: 1, Subject: "Письмо"},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		page, err := store.searchMessages(ctx, "imap-inbox-"+id, 0, 20, "ПИСЬМО")
		if err != nil || len(page.Messages) != 1 {
			t.Fatalf("Unicode search failed: %+v (%v)", page, err)
		}
		return page.Messages[0]
	}
	old := save()
	rows, _, err := store.listAccounts(ctx, "", true)
	if err != nil || len(rows) != 1 || rows[0].LastSync == 0 {
		t.Fatalf("sync time was not persisted: %+v (%v)", rows, err)
	}
	account.Host = "new.example.invalid"
	if err := store.updateAccount(ctx, id, account); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ReadMessage(ctx, old.FolderID, old.ID); err != nil {
		t.Fatal("cached mail vanished before a successful sync")
	}
	if updated := save(); updated.ID == old.ID {
		t.Fatal("message identity was reused across different server settings")
	}
}
