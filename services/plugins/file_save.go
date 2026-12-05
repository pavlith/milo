package plugins

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const fileSaveGrant = "file.save"
const maxFileExportBytes = 16 * 1024 * 1024

type fileSaver func(context.Context, string, func(io.Writer) error) (bool, error)

// NewWorkbenchWithFileSave keeps the destination path inside native composition.
func NewWorkbenchWithFileSave(host *Host, save fileSaver) *Workbench {
	return &Workbench{host: host, saveFile: save}
}

func validateFileSources(m protocol.Manifest, grants map[string]bool, backend, frontend bool) error {
	if len(m.FileSources) > 16 || (len(m.FileSources) > 0 && (!grants[fileSaveGrant] || !backend || !frontend)) {
		return errors.New("invalid plugin file source declarations or grants")
	}
	seen := make(map[string]bool)
	for _, source := range m.FileSources {
		if !owns(m.ID, source.ID) || seen[source.ID] || !owns(m.ID, source.Info) || !owns(m.ID, source.Read) || source.Info == source.Read {
			return fmt.Errorf("invalid plugin file source: %s", source.ID)
		}
		seen[source.ID] = true
	}
	return nil
}

// SaveFile is called by the trusted Workbench for the requesting editor resource.
func (w *Workbench) SaveFile(ctx context.Context, id, token, resource, sourceID, options string) (bool, error) {
	session := w.host.find(id, token)
	if w.saveFile == nil || session == nil || !session.ready.Load() || session.ctx.Err() != nil ||
		!session.grant(fileSaveGrant) || session.backend == nil || !session.backend.available() {
		return false, unavailable()
	}
	params := json.RawMessage(options)
	if len(resource) == 0 || len(resource) > 512 || strings.ContainsFunc(resource, unicode.IsControl) ||
		len(params) > 4096 || !protocol.ValidObject(params) {
		return false, invalid()
	}
	index := slices.IndexFunc(session.Manifest.FileSources, func(source protocol.FileSource) bool { return source.ID == sourceID })
	if index < 0 {
		return false, denied()
	}
	source := session.Manifest.FileSources[index]
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	stop := context.AfterFunc(session.ctx, cancel)
	defer stop()
	if session.ctx.Err() != nil {
		return false, cancelled()
	}

	read := func(op string, offset int, out any) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		payload, err := json.Marshal(protocol.FileRequest{Resource: resource, Options: params, Offset: offset})
		if err != nil {
			return err
		}
		request, done := context.WithTimeout(ctx, time.Second)
		defer done()
		raw, err := session.backend.queryData(request, protocol.DataRequest{ID: op, Input: payload})
		if err != nil || len(raw) > protocol.MaxDataReply {
			return unavailable()
		}
		if err := request.Err(); err != nil {
			return err
		}
		return protocol.Decode(raw, out)
	}
	var info protocol.FileInfo
	if err := read(source.Info, 0, &info); err != nil {
		return false, err
	}
	if len(info.Name) > 240 || strings.TrimSpace(info.Name) == "" || info.Name == "." || info.Name == ".." ||
		strings.ContainsAny(info.Name, "/\\:") || strings.ContainsFunc(info.Name, unicode.IsControl) ||
		info.Size < 0 || info.Size > maxFileExportBytes {
		return false, invalid()
	}
	filtered := func(writer io.Writer) error {
		for offset := 0; offset < info.Size; {
			if err := ctx.Err(); err != nil {
				return err
			}
			var block protocol.FileBlock
			if err := read(source.Read, offset, &block); err != nil {
				return err
			}
			bytes, err := base64.StdEncoding.DecodeString(block.Data)
			if err != nil || len(bytes) == 0 || block.Next != offset+len(bytes) || block.Next > info.Size {
				return errors.New("invalid file block")
			}
			n, err := writer.Write(bytes)
			if err != nil {
				return err
			}
			if n != len(bytes) {
				return io.ErrShortWrite
			}
			offset = block.Next
		}
		return ctx.Err()
	}
	return w.saveFile(ctx, info.Name, filtered)
}
