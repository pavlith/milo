package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type preferences struct {
	Layout        string `json:"layout"`
	Columns       []string `json:"columns"`
	FoldersFirst  bool   `json:"foldersFirst"`
	Images        bool   `json:"images"`
	RestoreFolder bool   `json:"restoreFolder"`
	ConfirmTrash  bool   `json:"confirmTrash"`
	AskDownload   bool   `json:"askDownload"`
	DownloadDir   string `json:"downloadDir"`
	LastFolder    string `json:"lastFolder"`
}

type preferencesPatch struct {
	Layout        *string `json:"layout"`
	Columns       *[]string `json:"columns"`
	FoldersFirst  *bool   `json:"foldersFirst"`
	Images        *bool   `json:"images"`
	RestoreFolder *bool   `json:"restoreFolder"`
	ConfirmTrash  *bool   `json:"confirmTrash"`
	AskDownload   *bool   `json:"askDownload"`
	DownloadDir   *string `json:"downloadDir"`
	LastFolder    *string `json:"lastFolder"`
}

type accountStatus struct {
	Status      string `json:"status"`
	Login       string `json:"login,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Used        int64  `json:"used"`
	Total       int64  `json:"total"`
	Picker      bool   `json:"picker"`
}

type operationResult struct {
	Done  bool   `json:"done"`
	Error string `json:"error,omitempty"`
	Entry *Entry `json:"entry,omitempty"`
}

type desktopDrive struct {
	store       *Store
	dir         string
	http        *http.Client
	credentials credentialStore
	open        func(string) error
	picker      string

	ctx            context.Context
	cancel         context.CancelFunc
	mu             sync.Mutex
	cfgMu          sync.Mutex
	authMu         sync.Mutex
	live           sync.WaitGroup
	closed         bool
	accountContext context.Context
	accountCancel  context.CancelFunc
	attempt        oauthAttempt
	operations     map[string]*operationResult
	transfers      []*transfer
	choosing       bool
	previews       []previewCache
	previewSlots   chan struct{}
	syncRunning bool
	syncStatus metadataSyncStatus
}

func openDesktop(ctx context.Context, dir string) (*Store, error) {
	store, err := Open(ctx, dir)
	if err != nil {
		return nil, err
	}
	scope, cancel := context.WithCancel(context.Background())
	account, cancelAccount := context.WithCancel(scope)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	picker, _ := exec.LookPath("zenity")
	store.desktop = &desktopDrive{
		store: store, dir: dir, ctx: scope, cancel: cancel, accountContext: account, accountCancel: cancelAccount,
		credentials: platformCredentials(), picker: picker, open: shellOpen,
		http:       &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		operations: make(map[string]*operationResult), previewSlots: make(chan struct{}, 3),
	}
	if err := os.RemoveAll(filepath.Join(dir, "previews")); err != nil {
		store.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	if d := s.desktop; d != nil {
		d.mu.Lock()
		d.closed = true
		d.cancel()
		d.mu.Unlock()
		d.live.Wait()
		d.http.CloseIdleConnections()
	}
	return s.DB.Close()
}

func assign[T any](field *T, value *T) {
	if value != nil {
		*field = *value
	}
}

func validDriveColumns(columns []string) bool {
	seen := map[string]bool{}
	for _, column := range columns {
		switch column {
		case "name", "size", "type", "created", "updated":
		default:
			return false
		}
		if seen[column] { return false }
		seen[column] = true
	}
	return seen["name"] && columns[0] == "name"
}

func (d *desktopDrive) preferences(ctx context.Context, patch *preferencesPatch) (preferences, error) {
	d.cfgMu.Lock()
	defer d.cfgMu.Unlock()
	home, _ := os.UserHomeDir()
	p := preferences{Layout: "table", Columns: []string{"name","size","type","updated"}, Images: true, FoldersFirst: true, RestoreFolder: true,
		ConfirmTrash: true, AskDownload: d.picker != "", DownloadDir: filepath.Join(home, "Downloads")}
	var raw []byte
	err := d.store.QueryRowContext(ctx, "SELECT value FROM desktop_preferences WHERE id=1").Scan(&raw)
	if err == nil {
		err = json.Unmarshal(raw, &p)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return p, err
	}
	if !validDriveColumns(p.Columns) { p.Columns = []string{"name","size","type","updated"} }
	if patch == nil {
		return p, nil
	}

	assign(&p.Layout, patch.Layout)
	assign(&p.Columns, patch.Columns)
	assign(&p.FoldersFirst, patch.FoldersFirst)
	assign(&p.Images, patch.Images)
	assign(&p.RestoreFolder, patch.RestoreFolder)
	assign(&p.ConfirmTrash, patch.ConfirmTrash)
	assign(&p.AskDownload, patch.AskDownload)
	assign(&p.DownloadDir, patch.DownloadDir)
	assign(&p.LastFolder, patch.LastFolder)
	if !validDriveColumns(p.Columns) || (p.Layout != "table" && p.Layout != "list" && p.Layout != "grid") ||
		!filepath.IsAbs(p.DownloadDir) || !local.TextOK(p.DownloadDir, 4096) ||
		!local.TextOK(p.LastFolder, 64) {
		return p, local.Invalid()
	}
	raw, err = json.Marshal(p)
	if err != nil {
		return p, err
	}
	_, err = d.store.ExecContext(ctx, "INSERT OR REPLACE INTO desktop_preferences(id,value) VALUES(1,?)", raw)
	return p, err
}

func (d *desktopDrive) status(ctx context.Context) accountStatus {
	out := accountStatus{Picker: d.picker != ""}
	y, err := d.cloud(ctx)
	if err != nil {
		out.Status = reason(err)
		return out
	}
	quota, err := y.quota(ctx)
	if err != nil {
		out.Status = reason(err)
		return out
	}
	d.startMetadataSync(y.token.Account)
	out.Status, out.Login, out.DisplayName, out.Used, out.Total = "connected", quota.User.Login, quota.User.Name, quota.Used, quota.Total
	return out
}

func (d *desktopDrive) provider(ctx context.Context, resource string) (fileProvider, error) {
	if cloudResource(resource) {
		return d.cloud(ctx)
	}
	return localProvider{d.store}, nil
}

// mutableResource excludes virtual roots and special cloud collections.
func mutableResource(id string) bool {
	switch id {
	case "", "root", "trash", cloudRoot, cloudTrash, cloudShared, cloudRecent:
		return false
	default:
		return true
	}
}

func (d *desktopDrive) startOperation(ctx context.Context, op fileOperation) (string, error) {
	if len(op.Entries) > pageSize || !local.TextOK(op.Name, 240) {
		return "", local.Invalid()
	}
	resource := op.Parent
	switch op.Operation {
	case "mkdir":
		if len(op.Entries) != 0 || op.Parent == "" || op.Name == "" {
			return "", local.Invalid()
		}
		op.Entries = []Ref{{}}
	case "rename", "move", "copy", "trash", "restore", "publish", "unpublish":
		if len(op.Entries) == 0 {
			return "", local.Invalid()
		}
		resource = op.Entries[0].ID
		if !mutableResource(resource) {
			return "", local.Invalid()
		}
		for _, ref := range op.Entries {
			if !mutableResource(ref.ID) || cloudResource(ref.ID) != cloudResource(resource) {
				return "", local.Invalid()
			}
		}
		switch op.Operation {
		case "move", "copy":
			if op.Parent == "" || cloudResource(op.Parent) != cloudResource(resource) {
				return "", local.Invalid()
			}
		case "rename":
			if op.Name == "" {
				return "", local.Invalid()
			}
		case "publish", "unpublish":
			if !cloudResource(resource) {
				return "", errUnsupported
			}
		}
	default:
		return "", errUnsupported
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || len(d.operations) >= 64 {
		return "", errRate
	}
	provider, err := d.provider(ctx, resource)
	if err != nil {
		return "", err
	}
	parent := d.ctx
	if cloudResource(resource) {
		parent = d.accountContext
	}
	id := randomID()
	result := &operationResult{}
	d.operations[id] = result
	d.live.Go(func() {
		ctx, cancel := context.WithTimeout(parent, 5*time.Minute)
		defer cancel()
		var resultEntry *Entry
		var err error
		for _, ref := range op.Entries {
			if err = ctx.Err(); err != nil {
				break
			}
			resultEntry, err = provider.apply(ctx, op, ref)
			if err != nil {
				break
			}
		}
		d.mu.Lock()
		result.Done, result.Error, result.Entry = true, reason(err), resultEntry
		d.mu.Unlock()
		// Retain the completed reply for retries without growing an unbounded history.
		time.AfterFunc(5*time.Minute, func() {
			d.mu.Lock()
			delete(d.operations, id)
			d.mu.Unlock()
		})
	})
	return id, nil
}

func (d *desktopDrive) operationStatus(id string) (operationResult, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if result := d.operations[id]; result != nil {
		return *result, nil
	}
	return operationResult{}, errNotFound
}

type desktopRequest struct {
	Resource  string            `json:"resource"`
	ID        string            `json:"id"`
	ClientID  string            `json:"clientID"`
	ClientSecret string         `json:"clientSecret"`
	Code      string            `json:"code"`
	Direction string            `json:"direction"`
	Command   string            `json:"command"`
	Thumbnail bool              `json:"thumbnail"`
	Ticket    string            `json:"ticket"`
	Offset    int               `json:"offset"`
	Patch     *preferencesPatch `json:"patch"`
}

type desktopReply struct {
	Value any    `json:"value"`
	Error string `json:"error,omitempty"`
}

func desktopData(name string) func(*Store, context.Context, json.RawMessage) (any, error) {
	return func(s *Store, ctx context.Context, raw json.RawMessage) (any, error) {
		if s.desktop == nil {
			return nil, local.Unavailable()
		}
		value, err := s.desktop.dispatch(ctx, name, raw)
		return desktopReply{Value: value, Error: reason(err)}, nil
	}
}

func (d *desktopDrive) dispatch(ctx context.Context, name string, raw json.RawMessage) (any, error) {
	switch name {
	case "list":
		var req browseRequest
		if protocol.Decode(raw, &req) != nil {
			return nil, local.Invalid()
		}
		provider, err := d.provider(ctx, req.Resource)
		if err != nil {
			return nil, err
		}
		return provider.list(ctx, req)
	case "operation", "transfer-copy":
		var op fileOperation
		if protocol.Decode(raw, &op) != nil {
			return nil, local.Invalid()
		}
		if name == "transfer-copy" {
			return nil, d.beginProviderCopy(op)
		}
		return d.startOperation(ctx, op)
	}
	var req desktopRequest
	if protocol.Decode(raw, &req) != nil {
		return nil, local.Invalid()
	}
	switch name {
	case "entry", "open-link":
		provider, err := d.provider(ctx, req.Resource)
		if err != nil {
			return nil, err
		}
		entry, err := provider.entry(ctx, req.Resource)
		if name == "entry" || err != nil {
			return entry, err
		}
		if !allowedPublicURL(entry.PublicURL) {
			return nil, errAccess
		}
		return nil, d.open(entry.PublicURL)
	case "account":
		return d.status(ctx), nil
	case "sync-status":
		return d.metadataStatus(), nil
	case "preferences":
		return d.preferences(ctx, req.Patch)
	case "auth-begin":
		return d.beginAuth(ctx, req.ClientID)
	case "auth-finish":
		return nil, d.finishAuth(ctx, req.Code, req.ClientSecret)
	case "disconnect":
		return nil, d.disconnect(ctx)
	case "clear-cache":
		return nil, d.clearCache()
	case "operation-status":
		return d.operationStatus(req.ID)
	case "transfer-begin":
		return nil, d.beginTransfer(req.Direction, req.Resource)
	case "transfers":
		return d.transferList(), nil
	case "transfer-command":
		return nil, d.transferCommand(req.ID, req.Command)
	case "preview":
		return d.preview(ctx, req)
	case "open-file":
		return nil, d.openPDF(ctx, req.Resource)
	default:
		return nil, local.Invalid()
	}
}

// allowedPublicURL validates the parsed host rather than a URL prefix.
func allowedPublicURL(value string) bool {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "disk.yandex.ru", "disk.yandex.com", "yadi.sk":
		return true
	default:
		return false
	}
}
