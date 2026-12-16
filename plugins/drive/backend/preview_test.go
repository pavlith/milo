package backend

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestLocalDesktopPreview(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()

	provider := localProvider{store: store}
	data := bytes.Repeat([]byte("preview text "), 4000)
	must(t, provider.uploadEntry(ctx, "root", "note.txt", bytes.NewReader(data), int64(len(data))))
	page, err := provider.list(ctx, browseRequest{Resource: "root", Search: "note"})
	must(t, err)
	if len(page.Items) != 1 {
		t.Fatalf("unexpected search results: %+v", page.Items)
	}
	entry := page.Items[0]
	d := &desktopDrive{store: store, accountContext: ctx, previewSlots: make(chan struct{}, 1)}
	first, err := d.preview(ctx, desktopRequest{Resource: entry.ID})
	must(t, err)
	if first.MIME != "text/plain" || first.Size != len(data) || first.Ticket == "" || first.Next >= first.Size {
		t.Fatalf("unexpected preview: %+v", first)
	}
	block := first
	var output []byte
	for {
		decoded, err := base64.StdEncoding.DecodeString(block.Data)
		must(t, err)
		output = append(output, decoded...)
		if block.Next == block.Size {
			break
		}
		block, err = d.preview(ctx, desktopRequest{Resource: entry.ID, Ticket: first.Ticket, Offset: block.Next})
		must(t, err)
	}
	if !bytes.Equal(output, data) {
		t.Fatal("preview returned incorrect content")
	}
}
