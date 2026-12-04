package backend

import (
	"context"
	"net/mail"
)

func (j *accountJobs) composeContact(current func() (*Store, error)) func(context.Context, map[string]string) error {
	return func(ctx context.Context, args map[string]string) error {
		email := args["email"]
		address, err := mail.ParseAddress(email)
		if len(args) != 2 || len(email) > 160 || err != nil || address.Address != email || address.Name != "" {
			return invalidInput()
		}
		store, err := current()
		if err != nil {
			return err
		}
		accounts, _, err := store.listAccounts(ctx, "", true)
		if err != nil {
			return err
		}
		if len(accounts) == 0 {
			return ErrSMTPConfig
		}
		if err := store.saveDraft(ctx, Draft{ID: args["id"], Account: accounts[0].ID, To: email}); err != nil {
			return err
		}
		j.changed()
		return nil
	}
}
