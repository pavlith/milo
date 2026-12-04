package backend

import (
	"context"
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
	compose := jobs.composeContact(func() (*Store, error) { return store, nil })
	args := map[string]string{"id": "test-integration", "email": "recipient@example.test"}
	if compose(ctx, args) == nil {
		t.Fatal("composed without an IMAP account")
	}
	_, err = store.AddIMAPAccount(ctx, IMAPConfig{
		Address: "sender@example.test", Host: "imap.example.test", Port: 993, Username: "sender@example.test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := compose(ctx, args); err != nil {
		t.Fatal(err)
	}
	draft, err := store.draft(context.Background(), args["id"])
	if err != nil || draft.To != args["email"] || draft.State != "draft" || draft.Version != 1 {
		t.Fatalf("draft: %+v %v", draft, err)
	}
}
