package backend

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const previewLimit = 1024 * 1024
const previewChunk = 36 * 1024
const pdfPreviewLimit = 64 * 1024 * 1024

type previewCache struct {
	resource, media, ticket string
	thumbnail               bool
	bytes                   []byte
	expires                 time.Time
}

type previewReply struct {
	MIME   string `json:"mime"`
	Data   string `json:"data"`
	Next   int    `json:"next"`
	Size   int    `json:"size"`
	Ticket string `json:"ticket,omitempty"`
}

func (p previewCache) block(offset int) (previewReply, error) {
	if offset < 0 || offset > len(p.bytes) {
		return previewReply{}, errNotFound
	}
	end := min(offset+previewChunk, len(p.bytes))
	return previewReply{p.media, base64.StdEncoding.EncodeToString(p.bytes[offset:end]), end, len(p.bytes), p.ticket}, nil
}

func (d *desktopDrive) preview(ctx context.Context, req desktopRequest) (previewReply, error) {
	d.mu.Lock()
	account := d.accountContext
	for _, item := range d.previews {
		if item.resource == req.Resource && item.thumbnail == req.Thumbnail && item.expires.After(time.Now()) &&
			(req.Ticket == item.ticket || (req.Ticket == "" && req.Thumbnail && req.Offset == 0)) {
			d.mu.Unlock()
			return item.block(req.Offset)
		}
	}
	d.mu.Unlock()
	if req.Ticket != "" || req.Offset != 0 {
		return previewReply{}, errNotFound
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(account, cancel)
	defer stop()
	select {
	case d.previewSlots <- struct{}{}:
		defer func() { <-d.previewSlots }()
	case <-ctx.Done():
		return previewReply{}, ctx.Err()
	}
	provider, err := d.provider(ctx, req.Resource)
	if err != nil {
		return previewReply{}, err
	}
	entry, err := provider.entry(ctx, req.Resource)
	if err != nil {
		return previewReply{}, err
	}
	media, _, _ := mime.ParseMediaType(entry.MIME)
	if entry.Kind != "file" || entry.Trashed || (!imageMedia(media) && !textMedia(media)) {
		return previewReply{}, errUnsupported
	}
	p := previewCache{resource: req.Resource, thumbnail: req.Thumbnail, media: media, ticket: randomID(),
		expires: time.Now().Add(2 * time.Minute)}
	var input io.ReadCloser
	if req.Thumbnail {
		if !imageMedia(media) {
			return previewReply{}, errUnsupported
		}
		if y, ok := provider.(*yandexProvider); ok {
			value, err := y.resolve(ctx, req.Resource)
			if err != nil {
				return previewReply{}, err
			}
			meta, err := y.metadata(ctx, value)
			if err != nil {
				return previewReply{}, err
			}
			if meta.Preview != "" {
				resp, err := y.signed(ctx, http.MethodGet, meta.Preview, nil, 0)
				if err != nil {
					return previewReply{}, err
				}
				input = resp.Body
			}
		}
	}
	if input == nil {
		if entry.Size > previewLimit {
			return previewReply{}, errUnsupported
		}
		input, err = provider.downloadEntry(ctx, entry)
		if err != nil {
			return previewReply{}, err
		}
	}
	defer input.Close()
	p.bytes, err = io.ReadAll(io.LimitReader(input, previewLimit+1))
	if err != nil {
		return previewReply{}, err
	}
	if len(p.bytes) > previewLimit {
		return previewReply{}, errUnsupported
	}
	if imageMedia(media) {
		p.media = http.DetectContentType(p.bytes)
		if !imageMedia(p.media) {
			return previewReply{}, errUnsupported
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.accountContext != account || ctx.Err() != nil {
		return previewReply{}, context.Canceled
	}
	if len(d.previews) >= 16 {
		d.previews = d.previews[1:]
	}
	d.previews = append(d.previews, p)
	return p.block(0)
}

func imageMedia(media string) bool {
	switch media {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp":
		return true
	default:
		return false
	}
}

func textMedia(media string) bool {
	return strings.HasPrefix(media, "text/") || media == "application/json" || media == "application/xml"
}

func (d *desktopDrive) clearCache() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.previews = nil
	return os.RemoveAll(filepath.Join(d.dir, "previews"))
}

func (d *desktopDrive) openPDF(ctx context.Context, resource string) error {
	provider, err := d.provider(ctx, resource)
	if err != nil {
		return err
	}
	entry, err := provider.entry(ctx, resource)
	if err != nil {
		return err
	}
	if entry.MIME != "application/pdf" || entry.Kind != "file" || entry.Trashed || entry.Size > pdfPreviewLimit {
		return errUnsupported
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || len(d.transfers) >= transferLimit {
		return errRate
	}
	path := filepath.Join(d.dir, "previews", randomID()+".pdf")
	job := &transfer{ID: randomID(), Name: entry.Name, Total: int64(entry.Size), Direction: "pdf", State: "queued", resource: resource, file: path}
	d.transfers = append(d.transfers, job)
	d.scheduleLocked()
	return nil
}

func pdfStream(input io.Reader) (io.Reader, error) {
	var header [5]byte
	if _, err := io.ReadFull(input, header[:]); err != nil || string(header[:]) != "%PDF-" {
		return nil, errUnsupported
	}
	return io.MultiReader(bytes.NewReader(header[:]), input), nil
}
