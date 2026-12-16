package backend

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const transferLimit = 50

type transfer struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Direction string `json:"direction"`
	State     string `json:"state"`
	Done      int64  `json:"done"`
	Total     int64  `json:"total"`
	Error     string `json:"error,omitempty"`

	resource string
	file     string
	cancel   context.CancelFunc
}

func (d *desktopDrive) activeTransfersLocked() bool {
	if d.choosing {
		return true
	}
	for _, job := range d.transfers {
		if job.State == "queued" || job.State == "running" {
			return true
		}
	}
	return false
}

func (d *desktopDrive) transferList() []transfer {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]transfer, 0, len(d.transfers))
	for i := len(d.transfers) - 1; i >= 0; i-- {
		out = append(out, *d.transfers[i])
	}
	return out
}

func (d *desktopDrive) beginTransfer(direction, resource string) error {
	if direction != "uploadFiles" && direction != "download" {
		return errUnsupported
	}
	if (direction == "download" && !mutableResource(resource)) || resource == "trash" {
		return errUnsupported
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || d.choosing {
		return errRate
	}
	if direction == "uploadFiles" && d.picker == "" {
		return errPicker
	}
	d.choosing = true
	d.live.Go(func() {
		ctx, cancel := context.WithTimeout(d.ctx, 5*time.Minute)
		defer cancel()
		jobs, err := d.prepareTransfers(ctx, direction, resource)
		d.mu.Lock()
		defer d.mu.Unlock()
		d.choosing = false
		if d.closed {
			return
		}
		if err != nil {
			jobs = []*transfer{{Name: resource, Direction: direction, State: "failed", Error: reason(err), resource: resource}}
		}
		if len(jobs) == 0 {
			return
		}
		d.makeRoomLocked(len(jobs))
		if len(d.transfers)+len(jobs) > transferLimit {
			d.makeRoomLocked(1)
			if len(d.transfers) < transferLimit {
				jobs = []*transfer{{Name: resource, Direction: direction, State: "failed", Error: string(errRate), resource: resource}}
			} else {
				return
			}
		}
		for _, job := range jobs {
			job.ID = randomID()
			d.transfers = append(d.transfers, job)
		}
		d.scheduleLocked()
	})
	return nil
}

func (d *desktopDrive) prepareTransfers(ctx context.Context, direction, resource string) ([]*transfer, error) {
	if direction == "uploadFiles" {
		if cloudResource(resource) {
			y, err := d.cloud(ctx)
			if err != nil {
				return nil, err
			}
			folder, err := y.resolve(ctx, resource)
			if err != nil {
				return nil, err
			}
			if !strings.HasPrefix(folder, "disk:/") {
				return nil, errUnsupported
			}
		}
		files, err := d.pick(ctx, "--multiple", "--separator=\n")
		if err != nil || len(files) == 0 {
			return nil, err
		}
		jobs := make([]*transfer, 0, len(files))
		for _, file := range files {
			jobs = append(jobs, &transfer{Name: filepath.Base(file), Direction: direction, resource: resource,
				file: file, State: "queued"})
		}
		return jobs, nil
	}

	provider, err := d.provider(ctx, resource)
	if err != nil {
		return nil, err
	}
	item, err := provider.entry(ctx, resource)
	if err != nil {
		return nil, err
	}
	if item.Kind != "file" || item.Trashed || !nameOK(item.Name) {
		return nil, errUnsupported
	}
	prefs, err := d.preferences(ctx, nil)
	if err != nil {
		return nil, err
	}
	dir := prefs.DownloadDir
	if prefs.AskDownload {
		selected, err := d.pick(ctx, "--directory", "--filename="+dir+string(filepath.Separator))
		if err != nil || len(selected) == 0 {
			return nil, err
		}
		if len(selected) != 1 {
			return nil, errPicker
		}
		dir = selected[0]
	}
	return []*transfer{{Name: item.Name, Direction: direction, resource: resource, file: filepath.Join(dir, item.Name),
		State: "queued", Total: int64(item.Size)}}, nil
}

func (d *desktopDrive) pick(ctx context.Context, options ...string) ([]string, error) {
	if d.picker == "" {
		return nil, errPicker
	}
	out, err := exec.CommandContext(ctx, d.picker, append([]string{"--file-selection"}, options...)...).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return nil, nil
		}
		return nil, errPicker
	}
	outString := strings.TrimSuffix(string(out), "\n")
	if outString == "" {
		return nil, nil
	}
	paths := strings.Split(outString, "\n")
	for _, value := range paths {
		if !filepath.IsAbs(value) || !nameOK(filepath.Base(value)) {
			return nil, errPicker
		}
	}
	return paths, nil
}

func (d *desktopDrive) makeRoomLocked(count int) {
	for index := 0; index < len(d.transfers) && len(d.transfers)+count > transferLimit; {
		job := d.transfers[index]
		if job.State == "running" || job.State == "queued" {
			index++
			continue
		}
		d.transfers = append(d.transfers[:index], d.transfers[index+1:]...)
	}
}

func (d *desktopDrive) scheduleLocked() {
	if d.closed {
		return
	}
	var next *transfer
	for _, job := range d.transfers {
		if job.State == "running" {
			return
		}
		if next == nil && job.State == "queued" {
			next = job
		}
	}
	if next == nil {
		return
	}
	ctx, cancel := context.WithTimeout(d.ctx, 24*time.Hour)
	next.State, next.cancel = "running", cancel
	next.Done, next.Error = 0, ""
	d.live.Go(func() {
		defer cancel()
		err := d.runTransfer(ctx, next)
		d.mu.Lock()
		defer d.mu.Unlock()
		next.cancel = nil
		switch {
		case err == nil:
			next.State = "completed"
		case ctx.Err() == context.Canceled:
			next.State = "cancelled"
		default:
			next.State, next.Error = "failed", reason(err)
		}
		d.scheduleLocked()
	})
}

func (d *desktopDrive) transferCommand(id, command string) error {
	d.mu.Lock()
	for _, job := range d.transfers {
		if job.ID != id {
			continue
		}
		switch {
		case command == "cancel" && job.State == "running":
			job.cancel()
		case command == "cancel" && job.State == "queued":
			job.State = "cancelled"
		case command == "retry" && job.State == "failed":
			if job.file == "" || job.Error == string(errConflict) || job.Error == string(errPicker) {
				direction, resource := job.Direction, job.resource
				d.mu.Unlock()
				return d.beginTransfer(direction, resource)
			}
			job.State = "queued"
			d.scheduleLocked()
		default:
			d.mu.Unlock()
			return errUnsupported
		}
		d.mu.Unlock()
		return nil
	}
	d.mu.Unlock()
	return errNotFound
}

type progressReader struct {
	source io.Reader
	ctx    context.Context
	report func(int64)
	done   int64
}

func (r *progressReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	count, err := r.source.Read(buffer)
	r.done += int64(count)
	r.report(r.done)
	return count, err
}

func (d *desktopDrive) runTransfer(ctx context.Context, job *transfer) error {
	provider, err := d.provider(ctx, job.resource)
	if err != nil {
		return err
	}

	progress := func(source io.Reader, total int64) *progressReader {
		d.mu.Lock()
		job.Total = total
		d.mu.Unlock()
		return &progressReader{source: source, ctx: ctx, report: func(bytes int64) {
			d.mu.Lock()
			job.Done = bytes
			d.mu.Unlock()
		}}
	}
	if job.Direction == "uploadFiles" {
		file, err := os.Open(job.file)
		if err != nil {
			return err
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			return errUnsupported
		}
		y, cloud := provider.(*yandexProvider)
		if !cloud {
			return d.importLocal(ctx, job, progress(file, info.Size()), info.Size())
		}
		target, err := y.destination(ctx, job.resource, job.Name)
		if err != nil {
			return err
		}
		return y.upload(ctx, target, progress(file, info.Size()), info.Size())
	}

	item, err := provider.entry(ctx, job.resource)
	if err != nil {
		return err
	}
	if item.Trashed || item.Kind != "file" {
		return errUnsupported
	}
	if _, err := os.Lstat(job.file); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return err
		}
		return errConflict
	}
	// The default Downloads directory may not exist on a fresh profile.
	if err := os.MkdirAll(filepath.Dir(job.file), 0700); err != nil {
		return err
	}
	data, err := provider.downloadEntry(ctx, item)
	if err != nil {
		return err
	}
	defer data.Close()
	var source io.Reader = data
	if job.Direction == "pdf" {
		if item.MIME != "application/pdf" || item.Size > pdfPreviewLimit {
			return errUnsupported
		}
		source, err = pdfStream(data)
		if err != nil {
			return err
		}
	}
	if err := writeDownload(ctx, job.file, progress(source, int64(item.Size)), int64(item.Size)); err != nil {
		return err
	}
	if job.Direction == "pdf" {
		return d.open(job.file)
	}
	return nil
}

func writeDownload(ctx context.Context, destination string, source io.Reader, size int64) error {
	file, err := os.CreateTemp(filepath.Dir(destination), ".milo-drive-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	count, err := io.Copy(file, io.LimitReader(source, size+1))
	if err != nil {
		return err
	}
	if count != size {
		return failure("fileChanged")
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// The destination must still be free at commit time, including on retry.
	if err := os.Link(file.Name(), destination); errors.Is(err, os.ErrExist) {
		return errConflict
	} else {
		return err
	}
}

func (d *desktopDrive) importLocal(ctx context.Context, job *transfer, source io.Reader, size int64) error {
	if size > MaxFileBytes {
		return failure("tooLarge")
	}
	parent := job.resource
	if parent == "root" {
		parent = ""
	}
	id := randomID()
	media := mime.TypeByExtension(filepath.Ext(job.Name))
	if err := d.store.BeginUpload(ctx, Upload{ID: id, Entry: randomID(), Parent: parent, Name: job.Name, MIME: media, Size: int(size)}); err != nil {
		return localConflict(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = d.store.CancelUpload(cleanup, EntryID{ID: id})
	}()
	var buffer [ChunkBytes]byte
	for offset := 0; offset < int(size); {
		count, err := io.ReadFull(source, buffer[:min(ChunkBytes, int(size)-offset)])
		if err != nil {
			return err
		}
		if err := d.store.WriteBlock(ctx, UploadBlock{ID: id, Offset: offset, Data: base64.StdEncoding.EncodeToString(buffer[:count])}); err != nil {
			return err
		}
		offset += count
	}
	return localConflict(d.store.FinishUpload(ctx, EntryID{ID: id}))
}
