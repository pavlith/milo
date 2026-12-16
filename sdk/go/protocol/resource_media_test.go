package protocol

import (
	"encoding/base64"
	"testing"
)

func TestResourceMediaBlockValidation(t *testing.T) {
	ref := ResourceRef{Owner: "example.drive", Type: "entry", ID: "file"}
	data := []byte{137, 80, 78, 71, 13, 10, 26, 10}
	q := ResourceMediaRequest{ID: ref.ID}
	block := ResourceMediaBlock{Ref: ref, Revision: "1", MIME: "image/png", Size: len(data),
		Data: base64.StdEncoding.EncodeToString(data), Next: len(data)}
	if !block.ValidFor(ref, q) {
		t.Fatal("valid raster block rejected")
	}
	for name, modify := range map[string]func(*ResourceMediaBlock){
		"wrong owner":      func(b *ResourceMediaBlock) { b.Ref.Owner = "example.other" },
		"svg":              func(b *ResourceMediaBlock) { b.MIME = "image/svg+xml" },
		"wrong signature":  func(b *ResourceMediaBlock) { b.MIME = "image/jpeg" },
		"oversized":        func(b *ResourceMediaBlock) { b.Size = MaxResourceMediaBytes + 1 },
		"bad base64":       func(b *ResourceMediaBlock) { b.Data = "invalid!" },
		"no progress":      func(b *ResourceMediaBlock) { b.Next = 0 },
		"missing revision": func(b *ResourceMediaBlock) { b.Revision = "" },
	} {
		t.Run(name, func(t *testing.T) {
			b := block
			modify(&b)
			if b.ValidFor(ref, q) {
				t.Fatal("invalid block accepted")
			}
		})
	}
	if block.ValidFor(ref, ResourceMediaRequest{ID: ref.ID, Revision: "2"}) ||
		(ResourceMediaRequest{ID: ref.ID, Offset: 1}).ValidFor(ref.Owner, ref.Type) {
		t.Fatal("unversioned or stale continuation accepted")
	}
}
