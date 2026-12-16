package backend

import (
	"bytes"
	"context"
	"io"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
)

// Copy between providers is deliberately non-destructive. The local size
// limit bounds memory, even when the source reports an incorrect length.
func validCopyID(id string) bool {
	return mutableResource(id) && local.ValidID(strings.TrimPrefix(id, "yd:"))
}

func (d *desktopDrive) beginProviderCopy(op fileOperation) error {
	if op.Operation != "copy" || len(op.Entries) == 0 || len(op.Entries) > pageSize ||
		(op.Parent != "root" && op.Parent != cloudRoot && !validCopyID(op.Parent)) {
		return local.Invalid()
	}
	seen := map[string]bool{}
	for _, ref := range op.Entries {
		if !validCopyID(ref.ID) || seen[ref.ID] || ref.Revision < 0 ||
			cloudResource(ref.ID) == cloudResource(op.Parent) {
			return local.Invalid()
		}
		seen[ref.ID] = true
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || d.choosing {
		return errRate
	}
	d.makeRoomLocked(len(op.Entries))
	if len(d.transfers)+len(op.Entries) > transferLimit {
		return errRate
	}
	for _, ref := range op.Entries {
		d.transfers = append(d.transfers, &transfer{
			ID: randomID(), Name: ref.ID, Direction: "copy", State: "queued",
			resource: ref.ID, revision: ref.Revision, destination: op.Parent,
		})
	}
	d.scheduleLocked()
	return nil
}

func (d *desktopDrive) runProviderCopy(ctx context.Context, job *transfer) error {
	source, err := d.provider(ctx, job.resource)
	if err != nil {
		return err
	}
	destination, err := d.provider(ctx, job.destination)
	if err != nil {
		return err
	}
	item, err := source.entry(ctx, job.resource)
	if err != nil {
		return err
	}
	d.mu.Lock()
	job.Name, job.Total = item.Name, int64(item.Size)
	d.mu.Unlock()
	ref := Ref{ID: job.resource, Revision: job.revision}
	report := func(n int64) {
		d.mu.Lock()
		job.Done = n
		d.mu.Unlock()
	}
	if item.Kind != "folder" {
		return copyProviderFile(ctx, source, destination, item, ref, job.destination, report)
	}
	if item.ID != ref.ID || item.Revision != ref.Revision {
		return failure("fileChanged")
	}
	plan, total, err := planProviderTree(ctx, source, item)
	if err != nil {
		return err
	}
	d.mu.Lock()
	job.Total = total
	d.mu.Unlock()
	return copyProviderTree(ctx, source, destination, plan, job.destination, report)
}

func copyProviderFile(ctx context.Context, source, destination fileProvider, item Entry, ref Ref, parent string, report func(int64)) error {
	if item.ID != ref.ID || item.Revision != ref.Revision {
		return failure("fileChanged")
	}
	if item.Trashed || item.Kind != "file" || !nameOK(item.Name) || strings.TrimSpace(item.Name) != item.Name {
		return errUnsupported
	}
	if item.Size < 0 || item.Size > MaxFileBytes {
		return failure("tooLarge")
	}
	folder, err := destination.entry(ctx, parent)
	if err != nil {
		return err
	}
	if folder.Kind != "folder" || folder.Trashed {
		return errUnsupported
	}
	stream, err := source.downloadEntry(ctx, item)
	if err != nil {
		return err
	}
	defer stream.Close()
	data, err := io.ReadAll(io.LimitReader(stream, int64(item.Size)+1))
	if err != nil {
		return err
	}
	if len(data) != item.Size {
		return failure("fileChanged")
	}
	current, err := source.entry(ctx, item.ID)
	if err != nil {
		return err
	}
	if current.ID != item.ID || current.Trashed || current.Revision != item.Revision ||
		current.Version != item.Version || current.Size != item.Size || current.Updated != item.Updated ||
		current.Name != item.Name || current.Path != item.Path {
		return failure("fileChanged")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Both implementations create a new destination; neither overwrites an
	// existing file. Never trash the source, including on an upload error.
	reader := &progressReader{source: bytes.NewReader(data), ctx: ctx, report: report}
	if err := destination.uploadEntry(ctx, parent, item.Name, reader, int64(len(data))); err != nil {
		return err
	}
	if reader.done != int64(len(data)) {
		return failure("fileChanged")
	}
	return nil
}
