package backend

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/mail"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func (j *accountJobs) composeRecipient(current func() (*Store, error)) func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return func(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
		var req struct {
			Email string `json:"email"`
		}
		if protocol.Decode(input, &req) != nil {
			return protocol.IntegrationResult{}, invalidInput()
		}
		address, err := mail.ParseAddress(req.Email)
		if len(req.Email) > 160 || err != nil || address.Address != req.Email || address.Name != "" {
			return protocol.IntegrationResult{}, invalidInput()
		}
		store, err := current()
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		accounts, _, err := store.listAccounts(ctx, "", true)
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		if len(accounts) == 0 {
			return protocol.IntegrationResult{}, ErrSMTPConfig
		}
		id := rand.Text()
		if err := store.saveDraft(ctx, Draft{ID: id, Account: accounts[0].ID, To: req.Email}); err != nil {
			return protocol.IntegrationResult{}, err
		}
		j.changed()
		return protocol.IntegrationResult{
			Action: &protocol.Reference{ID: ID + ".open-draft", Args: map[string]string{"resource": id}},
		}, nil
	}
}
