package plugins

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const driveOwner = "pavlith.drive"
const driveExportGrant = "drive.export"
const maxDriveExportBytes = 16 * 1024 * 1024

type driveSaver func(context.Context, string, func(io.Writer) error) (bool, error)

// NewWorkbenchWithDriveExport keeps the native destination chooser in the
// desktop composition. An isolated frame never supplies a local path.
func NewWorkbenchWithDriveExport(host *Host, save driveSaver) *Workbench {
	return &Workbench{host: host, saveDrive: save}
}

// ExportDrive is called by the trusted Workbench for the requesting Drive tab.
func (w *Workbench) ExportDrive(ctx context.Context, id, token, resource string, version int) (bool, error) {
	session := w.host.find(id, token)
	if w.saveDrive == nil || id != driveOwner || session == nil || !session.ready.Load() ||
		!session.grant(driveExportGrant) || session.backend == nil || !session.backend.available() {
		return false, unavailable()
	}
	if !local.ValidID(resource) || version < 1 {
		return false, invalid()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(session.ctx, cancel)
	defer stop()

	read := func(op string, offset int, out any) error {
		payload, err := json.Marshal(struct {
			ID      string `json:"id"`
			Version int    `json:"version"`
			Offset  int    `json:"offset"`
		}{resource, version, offset})
		if err != nil {
			return err
		}
		request, done := context.WithTimeout(ctx, time.Second)
		defer done()
		raw, err := session.backend.queryData(request, protocol.DataRequest{ID: driveOwner + "." + op, Input: payload})
		if err != nil || len(raw) > protocol.MaxDataReply {
			return unavailable()
		}
		return protocol.Decode(raw, out)
	}
	var info struct {
		Name string `json:"name"`
		Size int    `json:"size"`
		MIME string `json:"mime"`
	}
	if err := read("file-info", 0, &info); err != nil {
		return false, err
	}
	if !local.TextOK(info.Name, 240) || info.Name == "" || info.Name == "." || info.Name == ".." ||
		strings.ContainsAny(info.Name, "/\\:") || strings.ContainsFunc(info.Name, unicode.IsControl) ||
		info.Size < 0 || info.Size > maxDriveExportBytes {
		return false, invalid()
	}
	filtered := func(writer io.Writer) error {
		for offset := 0; offset < info.Size; {
			if err := ctx.Err(); err != nil {
				return err
			}
			var block struct {
				Data string `json:"data"`
				Next int    `json:"next"`
			}
			if err := read("read", offset, &block); err != nil {
				return err
			}
			bytes, err := base64.StdEncoding.DecodeString(block.Data)
			if err != nil || len(bytes) == 0 || block.Next != offset+len(bytes) || block.Next > info.Size {
				return errors.New("invalid Drive file data")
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
	return w.saveDrive(ctx, info.Name, filtered)
}
