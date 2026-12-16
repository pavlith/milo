package backend

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

const (
	cloudRoot   = "yandex"
	cloudTrash  = "yandex-trash"
	cloudShared = "yandex-shared"
	cloudRecent = "yandex-recent"
)

type browseRequest struct {
	Resource string `json:"resource"`
	After    string `json:"after"`
	Sort     string `json:"sort"`
	Folders  bool   `json:"folders"`
	Mixed    bool   `json:"mixed"`
	Search   string `json:"search"`
	Global   bool   `json:"global"`
}

type fileOperation struct {
	Operation string `json:"operation"`
	Entries   []Ref  `json:"entries"`
	Parent    string `json:"parent"`
	Name      string `json:"name"`
}

type fileProvider interface {
	list(context.Context, browseRequest) (Directory, error)
	entry(context.Context, string) (Entry, error)
	apply(context.Context, fileOperation, Ref) (*Entry, error)
	downloadEntry(context.Context, Entry) (io.ReadCloser, error)
	uploadEntry(context.Context, string, string, io.Reader, int64) error
}

type streamProvider interface {
	fileProvider
	download(context.Context, string) (io.ReadCloser, error)
	upload(context.Context, string, io.Reader, int64) error
}

type failure string

func (e failure) Error() string { return string(e) }

const (
	errConflict     failure = "conflict"
	errAuth         failure = "authorization"
	errDisconnected failure = "disconnected"
	errNetwork      failure = "network"
	errRate         failure = "rateLimit"
	errAccess       failure = "access"
	errKeyring      failure = "keyring"
	errNotFound     failure = "notFound"
	errUnsupported  failure = "unsupported"
	errPicker       failure = "pickerUnavailable"
)

func reason(err error) string {
	if err == nil {
		return ""
	}
	var tagged failure
	if errors.As(err, &tagged) {
		return string(tagged)
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	return "actionFailed"
}

func cloudResource(id string) bool {
	return id == cloudRoot || id == cloudTrash || id == cloudShared || id == cloudRecent || strings.HasPrefix(id, "yd:")
}

func pageOffset(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	offset, err := strconv.Atoi(value)
	if err != nil || offset < 0 || offset > 1<<30 {
		return 0, local.Invalid()
	}
	return offset, nil
}

func localSort(sort string, mixed bool) (string, error) {
	columns := map[string]string{
		"": "e.name_key", "name": "e.name_key", "size": "coalesce(v.size,0)",
		"updated": "e.updated", "created": "e.created", "type": "v.mime",
	}
	column := columns[strings.TrimPrefix(sort, "-")]
	if column == "" {
		return "", local.Invalid()
	}
	order := " ASC"
	if strings.HasPrefix(sort, "-") {
		order = " DESC"
	}
	prefix := ""
	if !mixed {
		prefix = "e.kind DESC,"
	}
	return prefix + column + order + ",e.id", nil
}

type localProvider struct{ store *Store }

func (p localProvider) list(ctx context.Context, req browseRequest) (Directory, error) {
	parent := req.Resource
	if parent == "root" || parent == "trash" {
		parent = ""
	}
	return p.store.List(ctx, ListRequest{Parent: parent, Trash: req.Resource == "trash", After: req.After,
		Desktop: true, Sort: req.Sort, Folders: req.Folders, Mixed: req.Mixed, Search: req.Search, Global: req.Global})
}

func (p localProvider) entry(ctx context.Context, id string) (Entry, error) {
	if id == "root" {
		return Entry{ID: id, Kind: "folder", Path: "/"}, nil
	}
	entry, err := p.store.Get(ctx, id)
	if err != nil {
		return entry, err
	}
	parents, err := folderPath(ctx, p.store.DB, entry.Parent)
	if err != nil {
		return entry, err
	}
	for _, parent := range parents {
		entry.Path += "/" + parent.Name
	}
	entry.Path += "/" + entry.Name
	if entry.Parent == "" {
		entry.Parent = "root"
	}
	return entry, nil
}

// downloadEntry pins the local version selected by the caller.
func (p localProvider) downloadEntry(ctx context.Context, entry Entry) (io.ReadCloser, error) {
	if entry.Kind != "file" || entry.Trashed || entry.Size < 0 || entry.Version < 1 {
		return nil, errUnsupported
	}
	request := ReadRequest{ID: entry.ID, Version: entry.Version}
	info, err := p.store.FileInfo(ctx, request)
	if err != nil {
		return nil, err
	}
	if info.Size != entry.Size {
		return nil, failure("fileChanged")
	}
	return io.NopCloser(&localDownloadReader{ctx: ctx, store: p.store, request: request, size: info.Size}), nil
}

type localDownloadReader struct {
	ctx     context.Context
	store   *Store
	request ReadRequest
	size    int
	pending []byte
}

func (r *localDownloadReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	if len(buffer) == 0 {
		return 0, nil
	}
	if len(r.pending) == 0 {
		if r.request.Offset == r.size {
			return 0, io.EOF
		}
		block, err := r.store.Read(r.ctx, r.request)
		if err != nil {
			return 0, err
		}
		data, err := base64.StdEncoding.DecodeString(block.Data)
		if err != nil || len(data) == 0 || block.Next != r.request.Offset+len(data) || block.Next > r.size {
			return 0, failure("fileChanged")
		}
		r.request.Offset = block.Next
		r.pending = data
	}
	n := copy(buffer, r.pending)
	r.pending = r.pending[n:]
	return n, nil
}

func (y *yandexProvider) downloadEntry(ctx context.Context, entry Entry) (io.ReadCloser, error) {
	if entry.Kind != "file" || entry.Trashed {
		return nil, errUnsupported
	}
	return y.download(ctx, entry.ID)
}

func (p localProvider) uploadEntry(ctx context.Context, parent, name string, source io.Reader, size int64) error {
	if size < 0 || size > MaxFileBytes {
		return failure("tooLarge")
	}
	if parent == "root" {
		parent = ""
	}
	id := randomID()
	media := mime.TypeByExtension(filepath.Ext(name))
	if err := p.store.BeginUpload(ctx, Upload{ID: id, Entry: randomID(), Parent: parent, Name: name, MIME: media, Size: int(size)}); err != nil {
		return localConflict(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = p.store.CancelUpload(cleanup, EntryID{ID: id})
	}()
	var buffer [ChunkBytes]byte
	for offset := 0; offset < int(size); {
		count, err := io.ReadFull(source, buffer[:min(ChunkBytes, int(size)-offset)])
		if err != nil {
			return err
		}
		if err := p.store.WriteBlock(ctx, UploadBlock{ID: id, Offset: offset, Data: base64.StdEncoding.EncodeToString(buffer[:count])}); err != nil {
			return err
		}
		offset += count
	}
	return localConflict(p.store.FinishUpload(ctx, EntryID{ID: id}))
}

func (y *yandexProvider) uploadEntry(ctx context.Context, parent, name string, input io.Reader, size int64) error {
	target, err := y.destination(ctx, parent, name)
	if err != nil {
		return err
	}
	return y.upload(ctx, target, input, size)
}

var _ fileProvider = localProvider{}

func (p localProvider) apply(ctx context.Context, op fileOperation, ref Ref) (*Entry, error) {
	parent := op.Parent
	if parent == "root" {
		parent = ""
	}
	switch op.Operation {
	case "mkdir":
		id := randomID()
		if err := p.store.Folder(ctx, Location{Ref: Ref{ID: id}, Parent: parent, Name: op.Name}); err != nil {
			return nil, localConflict(err)
		}
		item, err := p.entry(ctx, id)
		return &item, err
	case "move", "rename", "copy":
		entry, err := p.store.Get(ctx, ref.ID)
		if err != nil {
			return nil, err
		}
		if entry.Revision != ref.Revision {
			return nil, local.Unavailable()
		}
		name := op.Name
		if op.Operation != "rename" {
			name = entry.Name
		}
		if op.Operation == "rename" {
			parent = entry.Parent
		}
		if op.Operation == "copy" {
			return nil, localConflict(p.store.copy(ctx, ref, parent))
		}
		if name == entry.Name && parent == entry.Parent {
			return nil, nil
		}
		return nil, localConflict(p.store.Move(ctx, Location{Ref: ref, Parent: parent, Name: name}))
	case "trash", "restore":
		return nil, localConflict(p.store.Trash(ctx, TrashRequest{Ref: ref, Restore: op.Operation == "restore"}))
	default:
		return nil, errUnsupported
	}
}

func localConflict(err error) error {
	if err != nil && err.Error() == local.Unavailable().Error() {
		return errConflict
	}
	return err
}
