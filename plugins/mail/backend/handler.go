package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"time"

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
	listAccounts := func(onlyIMAP bool) func(context.Context, json.RawMessage) (any, error) {
		return func(ctx context.Context, input json.RawMessage) (any, error) {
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
			entries, next, err := s.listAccounts(ctx, req.After, onlyIMAP)
			available := credentials != nil
			if probe, ok := credentials.(interface{ Available(context.Context) bool }); ok && onlyIMAP && req.After == "" {
				probeContext, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
				defer cancel()
				available = probe.Available(probeContext)
			}
			return struct {
				Accounts  []imapAccountEntry `json:"accounts"`
				Next      string             `json:"next"`
				Available bool               `json:"available"`
			}{entries, next, available}, err
		}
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
			jobs.startScheduler(s)
			return nil
		},
		Deactivate: func(ctx context.Context) error {
			jobs.shutdown(ctx)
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
		Search: map[string]func(context.Context, protocol.Query) ([]protocol.Result, error){
			ID + ".search": workbenchMailSearch(current),
		},
		Integrations: map[string]func(context.Context, json.RawMessage) (protocol.IntegrationResult, error){
			ID + ".compose-recipient": jobs.composeRecipient(current),
			ID + ".reference-search": messageReferences(current, false),
			ID + ".reference-open": messageReferences(current, true),
			ID + ".knowledge-resolve": resolveKnowledge(current),
			ID + ".knowledge-resource-content": knowledgeContent(current),
			ID + ".knowledge-index-changes": knowledgeIndexChanges(current),
		},
		Actions: map[string]func(context.Context, map[string]string) error{
			ID + ".imap-add":      jobs.action(current, "add"),
			ID + ".oauth-connect": jobs.oauthConnect(current),
			ID + ".imap-update":   jobs.action(current, "update"),
			ID + ".imap-password": jobs.action(current, "password"),
			ID + ".imap-sync":     jobs.action(current, "sync"),
			ID + ".imap-cancel":   jobs.cancelSync,
			ID + ".folder-manage": jobs.folderAction(current),
			ID + ".content-hydrate": jobs.contentAction(current, false),
			ID + ".attachment-prepare": jobs.contentAction(current, true),
			ID + ".demo": func(ctx context.Context, args map[string]string) error {
				if len(args) != 0 {
					return invalidInput()
				}
				s, err := current()
				if err != nil {
					return err
				}
				if err := s.SeedDemo(ctx); err != nil {
					return err
				}
				jobs.changed()
				return nil
			},
			ID + ".seen-set":     jobs.flagAction(current, "seen"),
			ID + ".favorite-set": jobs.flagAction(current, "favorite"),
			ID + ".move-message": jobs.moveAction(current),
			ID + ".draft-save":   jobs.draftSave(current),
			ID + ".draft-response": jobs.responseDraft(current),
			ID + ".draft-attachment-import": jobs.attachmentImport(current),
			ID + ".draft-attachment-edit": jobs.attachmentEdit(current),
			ID + ".smtp-save":    jobs.smtpSave(current),
			ID + ".draft-send":   jobs.sendDraft(current),
			ID + ".density-set": func(ctx context.Context, args map[string]string) error {
				density := args["density"]
				if len(args) != 1 || (density != "compact" && density != "comfortable") {
					return invalidInput()
				}
				s, err := current()
				if err != nil {
					return err
				}
				_, err = s.db.ExecContext(ctx, `INSERT INTO mail_preferences(id,value) VALUES ('density',?)
					ON CONFLICT(id) DO UPDATE SET value=excluded.value`, density)
				if err == nil {
					jobs.changed()
				}
				return err
			},
		},
		Data: map[string]func(context.Context, json.RawMessage) (any, error){
			ID + ".content-status": contentStatus(current),
			ID + ".participants": messageParticipants(current),
			ID + ".account-discovery": accountDiscoveryData(current),
			ID + ".draft-attachments": draftAttachmentData(current),
			ID + ".thread": threadData(current),
			ID + ".attachment-info": attachmentFileInfo(current),
			ID + ".attachment-read": attachmentFileRead(current),
			ID + ".inline-image": inlineImageData(current),
			ID + ".imap-accounts": listAccounts(true),
			ID + ".oauth-providers": func(ctx context.Context,input json.RawMessage)(any,error){
				if protocol.Decode(input,&struct{}{})!=nil{return nil,invalidInput()}
				return availableOAuthProviders(),nil
			},
			ID + ".mailboxes":     listAccounts(false),
			ID + ".draft": func(ctx context.Context, input json.RawMessage) (any, error) {
				var req struct {
					ID string `json:"id"`
				}
				if protocol.Decode(input, &req) != nil || req.ID == "" || len(req.ID) > 64 {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				d, err := s.draft(ctx, req.ID)
				if errors.Is(err, sql.ErrNoRows) {
					return nil, nil
				}
				return d, err
			},
			ID + ".drafts": func(ctx context.Context, input json.RawMessage) (any, error) {
				var req struct {
					After string `json:"after"`
				}
				if protocol.Decode(input, &req) != nil || len(req.After) > 64 {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				return s.drafts(ctx, req.After)
			},
			ID + ".smtp-settings": func(ctx context.Context, input json.RawMessage) (any, error) {
				var req struct {
					Account string `json:"account"`
				}
				if protocol.Decode(input, &req) != nil || req.Account == "" || len(req.Account) > 128 {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				c, _, err := s.smtpSettings(ctx, req.Account)
				if errors.Is(err, sql.ErrNoRows) {
					return nil, nil
				}
				return c, err
			},
			ID + ".density": func(ctx context.Context, input json.RawMessage) (any, error) {
				if protocol.Decode(input, &struct{}{}) != nil {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				return s.density(ctx)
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
					Account string `json:"account"`
					After   string `json:"after"`
					Limit   int    `json:"limit"`
				}
				if protocol.Decode(input, &req) != nil || len(req.Account) > 128 || len(req.After) > 128 || req.Limit < 1 || req.Limit > MaxPageSize {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				return s.listFolders(ctx, req.Account, req.After, req.Limit)
			},
			ID + ".folder": func(ctx context.Context, input json.RawMessage) (any, error) {
				var req struct {
					ID string `json:"id"`
				}
				if protocol.Decode(input, &req) != nil || req.ID == "" || len(req.ID) > 128 {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				folder, err := s.readFolder(ctx, req.ID)
				if errors.Is(err, sql.ErrNoRows) {
					return nil, nil
				}
				return folder, err
			},
			ID + ".messages": func(ctx context.Context, input json.RawMessage) (any, error) {
				var req struct {
					FolderID     string `json:"folderId"`
					BeforeID     int64  `json:"beforeId"`
					Search       string `json:"search"`
					UnreadOnly   bool   `json:"unreadOnly"`
					FavoriteOnly bool   `json:"favoriteOnly"`
					Limit        int    `json:"limit"`
				}
				if protocol.Decode(input, &req) != nil || req.FolderID == "" || len(req.FolderID) > 128 ||
					req.BeforeID < 0 || len(req.Search) > 256 || req.Limit < 1 || req.Limit > MaxPageSize {
					return nil, invalidInput()
				}
				s, err := current()
				if err != nil {
					return nil, err
				}
				return s.filteredMailboxMessages(ctx, req.FolderID, req.BeforeID, req.Limit, req.Search, req.UnreadOnly, req.FavoriteOnly)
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
