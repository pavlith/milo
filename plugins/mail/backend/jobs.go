package backend

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type accountJob struct {
	ID        string `json:"id,omitempty"`
	Kind      string `json:"kind,omitempty"`
	AccountID string `json:"accountId,omitempty"`
	Revision  uint64 `json:"revision"`
	State     string `json:"state"`
	Error     string `json:"error,omitempty"`
	ErrorKey  string `json:"errorKey,omitempty"`
	FolderID  string `json:"folderId,omitempty"`
	Background *backgroundSyncStatus `json:"background,omitempty"`
	SyncHealth []accountSyncHealth `json:"syncHealth,omitempty"`
}

// Account operations can outlive an action RPC. Their lifetime belongs to the
// plugin activation so the same flow works over both SDK transports.
type accountJobs struct {
	credentials CredentialStore
	lifetime    context.Context
	stop        context.CancelFunc
	mu          sync.Mutex
	job         accountJob
	cancel      context.CancelFunc
	done        chan struct{}
	revision    uint64
	backgroundCancel context.CancelFunc
	backgroundDone chan struct{}
	backgroundStatus *backgroundSyncStatus
	schedulerDone chan struct{}
	idleDone chan struct{}
	idleWatchers map[string]*idleWatcher
	idlePending map[string]uint64
	idleSequence uint64
	idleWake chan struct{}
	retries map[syncRetryKey]syncRetryState
	blockedAccounts map[string]syncRetryState
	syncSuccess map[string]int64
}

func newAccountJobs(credentials CredentialStore) *accountJobs {
	lifetime, stop := context.WithCancel(context.Background())
	return &accountJobs{credentials: credentials, lifetime: lifetime, stop: stop, idleWake: make(chan struct{}, 1), idleWatchers: make(map[string]*idleWatcher), idlePending: make(map[string]uint64), retries: make(map[syncRetryKey]syncRetryState), blockedAccounts: make(map[string]syncRetryState), syncSuccess: make(map[string]int64)}
}

func (j *accountJobs) snapshot() accountJob {
	j.mu.Lock()
	defer j.mu.Unlock()
	job := j.job
	job.Revision = j.revision
	job.Background = j.backgroundStatus
	job.SyncHealth = j.healthSnapshotLocked()
	return job
}

func (j *accountJobs) changed() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.revision++
}

func (j *accountJobs) shutdown(ctx context.Context) {
	j.stop()
	j.mu.Lock()
	done, schedulerDone, idleDone := j.done, j.schedulerDone, j.idleDone
	j.mu.Unlock()
	for _, pending := range []chan struct{}{done, schedulerDone, idleDone} {
		if pending != nil {
			select {
			case <-ctx.Done():
				return
			case <-pending:
			}
		}
	}
}

func (j *accountJobs) action(current func() (*Store, error), kind string) func(context.Context, map[string]string) error {
	return func(ctx context.Context, args map[string]string) error {
		if j.credentials == nil && kind != "update" {
			return &protocol.Error{Code: protocol.Unavailable, Message: ErrCredentialUnavailable.Error()}
		}
		store, err := current()
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if args["job"] == "" || len(args["job"]) > 64 {
			return invalidInput()
		}
		account, password := args["account"], args["password"]
		validPassword := password != "" && len(password) <= 512 && !strings.ContainsAny(password, "\x00\r\n")
		var config IMAPConfig
		var validation error
		switch kind {
		case "add", "update":
			port, err := strconv.ParseUint(args["port"], 10, 16)
			if len(args) != 6 || (kind == "add" && !validPassword) || (kind == "update" && (account == "" || len(account) > 128)) {
				return invalidInput()
			}
			config, validation = normalizeIMAPConfig(IMAPConfig{Address: args["address"], Host: args["host"], Port: uint16(port), Username: args["username"]})
			if err != nil || port == 0 {
				validation = ErrInvalidIMAPAccount
			}
		case "password", "sync":
			expected := 2
			if kind == "password" {
				expected = 3
				if !validPassword {
					return invalidInput()
				}
			}
			if kind == "sync" && args["folder"] != "" && len(args["folder"]) <= 128 {
				expected++
			}
			if account == "" || len(account) > 128 || len(args) != expected {
				return invalidInput()
			}
		}
		return j.start(args["job"], kind, account, func(ctx context.Context) (string, error) {
			if validation != nil {
				return "", validation
			}
			switch kind {
			case "add":
				return "", j.add(ctx, store, config, []byte(password))
			case "update":
				return "", store.updateAccount(ctx, account, config)
			case "password":
				if err := store.checkIMAPAccount(ctx, account); err != nil {
					return "", err
				}
				if _, busy := store.inboxSyncs.LoadOrStore(account, struct{}{}); busy {
					return "", ErrIMAPSyncRunning
				}
				defer store.inboxSyncs.Delete(account)
				if err:=store.requirePasswordAccount(ctx,account);err!=nil{return "",err}
				if err := j.credentials.Set(ctx, account, []byte(password)); err != nil {
					return "", ErrCredentialUnavailable
				}
				store.imapPool.invalidate(account)
				return "", nil
			default:
				err := store.syncMailbox(ctx, account, args["folder"], j.credentials, nil)
				j.recordManualSync(ctx, account, args["folder"], err)
				if err != nil {
					return "", err
				}
				if args["folder"] != "" {
					return args["folder"], nil
				}
				return "imap-inbox-" + account, nil
			}
		})
	}
}

// Use the existing activation-owned job lifetime: a remote STORE can take
// longer than the action RPC deadline. Account changes and sync cannot race it.
func (j *accountJobs) flagAction(current func() (*Store, error), kind string) func(context.Context, map[string]string) error {
	return func(ctx context.Context, args map[string]string) error {
		folder, job, raw := args["folderId"], args["job"], args["ids"]
		key := "unread"
		if kind == "favorite" {
			key = "favorite"
		}
		if len(args) != 4 || folder == "" || len(folder) > 128 || job == "" || len(job) > 64 || len(raw) > 512 || (args[key] != "true" && args[key] != "false") {
			return invalidInput()
		}
		var ids []int64
		if json.Unmarshal([]byte(raw), &ids) != nil || len(ids) == 0 || len(ids) > maxSeenBatch {
			return invalidInput()
		}
		unique := make(map[int64]bool, len(ids))
		for _, id := range ids {
			if id <= 0 || unique[id] {
				return invalidInput()
			}
			unique[id] = true
		}
		store, err := current()
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		value := args[key] == "true"
		return j.start(job, kind, "", func(ctx context.Context) (string, error) {
			if kind == "favorite" {
				return folder, store.setFavorite(ctx, folder, ids, value, j.credentials, nil)
			}
			return folder, store.setUnread(ctx, folder, ids, value, j.credentials, nil)
		})
	}
}

func (j *accountJobs) moveAction(current func() (*Store, error)) func(context.Context, map[string]string) error {
	return func(ctx context.Context, args map[string]string) error {
		source, target, job := args["folderId"], args["destination"], args["job"]
		id, err := strconv.ParseInt(args["id"], 10, 64)
		if len(args) != 4 || err != nil || id <= 0 || source == "" || len(source) > 128 || target == "" || len(target) > 128 || source == target || job == "" || len(job) > 64 {
			return invalidInput()
		}
		store, err := current()
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return j.start(job, "move", "", func(ctx context.Context) (string, error) {
			return source, store.moveMessage(ctx, source, target, id, j.credentials, nil)
		})
	}
}

func (j *accountJobs) add(ctx context.Context, store *Store, config IMAPConfig, password []byte) error {
	id := rand.Text()
	err := j.credentials.Set(ctx, id, password)
	if err != nil {
		err = ErrCredentialUnavailable
	} else {
		err = store.insertIMAPAccount(ctx, id, config)
	}
	if err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		_ = j.credentials.Delete(cleanup, id)
	}
	return err
}

func (j *accountJobs) start(id, kind, account string, run func(context.Context) (string, error)) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.lifetime.Err() != nil || j.cancel != nil {
		return &protocol.Error{Code: protocol.Unavailable, Message: "another Mail operation is running"}
	}
	// Foreground actions reserve the existing job slot before interrupting
	// background work. They must wait until its account lease is released.
	backgroundDone := j.backgroundDone
	var idleDone chan struct{}
	if kind == "update" || kind == "password" || kind == "oauth" {
		if watcher := j.idleWatchers[account]; watcher != nil {
			watcher.retired = true
			watcher.cancel()
			idleDone = watcher.done
		}
		delete(j.idlePending, account)
	}
	if j.backgroundCancel != nil {
		j.backgroundCancel()
	}
	timeout:=35*time.Second
	if kind=="oauth"{timeout=5*time.Minute}
	ctx, cancel := context.WithTimeout(j.lifetime, timeout)
	j.cancel = cancel
	done := make(chan struct{})
	j.done = done
	j.job = accountJob{ID: id, Kind: kind, AccountID: account, State: "running"}
	go func() {
		defer close(done)
		var folder string
		var err error
		for _, pending := range []chan struct{}{backgroundDone, idleDone} {
			if pending != nil {
				select {
				case <-pending:
				case <-ctx.Done():
				}
			}
		}
		if err = ctx.Err(); err == nil {
			folder, err = run(ctx)
		}
		state, message, key := "done", "", ""
		if err != nil {
			state = "failed"
			message, key = accountJobError(err)
			if errors.Is(err, ErrSMTPUncertain) {
				// Preserve delivery ambiguity even when the network timed out.
			} else if errors.Is(ctx.Err(), context.Canceled) {
				state, message, key = "cancelled", "", ""
			} else if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
				message, key = "Mail operation timed out", "timedOut"
			}
		}
		cancel()
		j.mu.Lock()
		defer j.mu.Unlock()
		j.job = accountJob{ID: id, Kind: kind, AccountID: account, State: state, Error: message, ErrorKey: key, FolderID: folder}
		if state == "done" || kind == "send" || kind == "folder" {
			j.revision++
		}
		if state == "done" && (kind == "update" || kind == "password" || kind == "oauth") {
			j.resetAccountRetryLocked(account)
			j.queueSyncLocked(account)
		}
		if kind == "folder" {
			// A failed mutation may have reached the server. Reconcile
			// through read-only sync; never replay the mutation.
			j.queueSyncLocked(account)
		}
		j.cancel = nil
	}()
	return nil
}

func (j *accountJobs) cancelSync(_ context.Context, args map[string]string) error {
	if len(args) != 1 || args["job"] == "" {
		return invalidInput()
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if (j.job.Kind == "sync" || j.job.Kind == "hydrate" || j.job.Kind == "attachment" || j.job.Kind == "oauth") && j.job.ID == args["job"] && j.cancel != nil {
		j.cancel()
	}
	return nil
}

func accountJobError(err error) (string, string) {
	for _, known := range [...]struct {
		err error
		key string
	}{
		{ErrInvalidIMAPAccount, "invalidConnection"},
		{ErrIMAPAccountExists, "duplicate"},
		{ErrIMAPAccountMissing, "missing"},
		{ErrCredentialUnavailable, "storageUnavailable"},
		{ErrOAuthUnavailable,"oauthUnavailable"},
		{ErrOAuthProtected,"oauthProtected"},
		{ErrOAuthUnsupported,"oauthUnsupported"},
		{ErrOAuthReconnect,"oauthReconnect"},
		{ErrOAuthRateLimited,"oauthRateLimited"},
		{ErrIMAPConnection, "tlsFailed"},
		{ErrIMAPLogin, "loginFailed"},
		{ErrIMAPInbox, "snapshotFailed"},
		{ErrMailContent, "contentFailed"},
		{ErrMailContentLimit, "contentTooLarge"},
		{ErrIMAPSyncRunning, "alreadyRunning"},
		{ErrMessageFlags, "flagsFailed"},
		{ErrMessageStale, "messageStale"},
		{ErrFolderCatalog, "folderCatalogFailed"},
		{ErrFolderOperation, "folderOperationFailed"},
		{ErrFolderProtected, "folderProtected"},
		{ErrFolderNotEmpty, "folderNotEmpty"},
		{ErrFolderUncertain, "folderUncertain"},
		{ErrMoveUnavailable, "moveUnsupported"},
		{ErrMoveFailed, "moveFailed"},
		{ErrSMTPConfig, "smtpInvalid"},
		{ErrSMTPFailed, "sendFailed"},
		{ErrSMTPUncertain, "sendUncertain"},
		{ErrSMTPRejected, "smtpRejected"},
		{ErrSMTPAuth, "smtpAuthFailed"},
		{ErrSMTPUTF8, "smtpUTF8Unsupported"},
	} {
		if errors.Is(err, known.err) {
			return known.err.Error(), known.key
		}
	}
	return "Mail operation failed", ""
}
