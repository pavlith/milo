package backend

import (
	"context"
	"encoding/json"
	"testing"
)

func TestComposeContactCreatesUnsentDraft(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	jobs := newAccountJobs(nil)
	compose := jobs.composeRecipient(func() (*Store, error) { return store, nil })
	args := json.RawMessage(`{"email":"recipient@example.test"}`)
	if _, err := compose(ctx, args); err == nil {
		t.Fatal("composed without an IMAP account")
	}
	_, err = store.AddIMAPAccount(ctx, IMAPConfig{
		Address: "sender@example.test", Host: "imap.example.test", Port: 993, Username: "sender@example.test",
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := compose(ctx, args)
	if err != nil || result.Action == nil || result.Action.ID != ID+".open-draft" {
		t.Fatalf("draft action: %+v, %v", result.Action, err)
	}
	draft, err := store.draft(context.Background(), result.Action.Args["resource"])
	if err != nil || draft.To != "recipient@example.test" || draft.State != "draft" || draft.Version != 1 {
		t.Fatalf("draft: %+v %v", draft, err)
	}
}
