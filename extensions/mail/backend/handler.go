package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const ID = "pavlith.mail"

// Handler is shared by the standalone and bundled transports. Activation
// opens only its assigned database; it never creates sample accounts or mail.
func Handler() milo.Handler { return HandlerWithCredentials(nil) }

func HandlerWithCredentials(credentials CredentialStore) milo.Handler {
	jobs := newAccountJobs(credentials)
	var mu sync.Mutex
	var store *Store
	stopped := false
	current := func() (*Store, error) {
		mu.Lock()
		defer mu.Unlock()
		if store == nil {
			return nil, &protocol.Error{Code: protocol.Unavailable, Message: "mail storage unavailable"}
		}
		return store, nil
	}
	return milo.Handler{
		Activate: func(ctx context.Context, _ *milo.Client, init protocol.Init) error {
			if init.ID != ID {
				return &protocol.Error{Code: protocol.PermissionDenied, Message: "wrong mail owner"}
			}
			s, err := Open(ctx, init.DataDir)
			if err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			if stopped || store != nil || ctx.Err() != nil {
				_ = s.Close()
				return &protocol.Error{Code: protocol.Unavailable, Message: "mail activation unavailable"}
			}
			store = s
			return nil
		},
		Deactivate: func(context.Context) error {
			jobs.stop()
			mu.Lock()
			stopped = true
			s := store
			store = nil
			mu.Unlock()
			if s != nil {
				return s.Close()
			}
			return nil
		},
		Actions: map[string]func(context.Context, map[string]string) error{
			ID + ".imap-add":      jobs.action(current, "add"),
			ID + ".imap-password": jobs.action(current, "password"),
			ID + ".imap-sync":     jobs.action(current, "sync"),
			ID + ".imap-cancel":   jobs.cancelSync,
			ID + ".demo": func(ctx context.Context, args map[string]string) error {
				if len(args) != 0 {
					return invalidInput()
				}
				s, err := current()
				if err != nil {
					return err
				}
				return s.SeedDemo(ctx)
			},
		},
		Data: map[string]func(context.Context, json.RawMessage) (any, error){
			ID + ".imap-accounts": func(ctx context.Context, input json.RawMessage) (any, error) {
				var req struct {
					After string `json:"after"`
				}
				if protocol.Decode(input, &req) != nil || len(req.After) > 128 {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				entries, next, err := s.listIMAPAccounts(ctx, req.After)
				return struct {
					Accounts  []imapAccountEntry `json:"accounts"`
					Next      string             `json:"next"`
					Available bool               `json:"available"`
				}{entries, next, credentials != nil}, err
			},
			ID + ".imap-status": func(ctx context.Context, input json.RawMessage) (any, error) {
				if protocol.Decode(input, &struct{}{}) != nil {
					return nil, invalidInput()
				}
				if _, err := current(); err != nil {
					return nil, err
				}
				return jobs.snapshot(), nil
			},
			ID + ".folders": func(ctx context.Context, input json.RawMessage) (any, error) {
				var req struct {
					After string `json:"after"`
					Limit int    `json:"limit"`
				}
				if protocol.Decode(input, &req) != nil || len(req.After) > 128 || req.Limit < 1 || req.Limit > MaxPageSize {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				return s.ListFolders(ctx, req.After, req.Limit)
			},
			ID + ".messages": func(ctx context.Context, input json.RawMessage) (any, error) {
				var req struct {
					FolderID string `json:"folderId"`
					BeforeID int64  `json:"beforeId"`
					Limit    int    `json:"limit"`
				}
				if protocol.Decode(input, &req) != nil || req.FolderID == "" || len(req.FolderID) > 128 ||
					req.BeforeID < 0 || req.Limit < 1 || req.Limit > MaxPageSize {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				return s.ListMessages(ctx, req.FolderID, req.BeforeID, req.Limit)
			},
			ID + ".message": func(ctx context.Context, input json.RawMessage) (any, error) {
				var req struct {
					FolderID string `json:"folderId"`
					ID       int64  `json:"id"`
				}
				if protocol.Decode(input, &req) != nil || req.FolderID == "" || len(req.FolderID) > 128 || req.ID < 1 {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				message, err := s.ReadMessage(ctx, req.FolderID, req.ID)
				if errors.Is(err, sql.ErrNoRows) {
					return nil, &protocol.Error{Code: protocol.Unavailable, Message: "mail message unavailable"}
				}
				return message, err
			},
		},
	}
}

func invalidInput() error {
	return &protocol.Error{Code: protocol.InvalidArguments, Message: "invalid mail query"}
}
