package backend

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestResourceMediaVersionAndVisibility(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	must(t, s.Folder(ctx, Location{Ref: Ref{ID: folderID}, Name: "Images"}))
	data := make([]byte, 11*ChunkBytes)
	copy(data, []byte{137, 80, 78, 71, 13, 10, 26, 10})
	must(t, s.BeginUpload(ctx, Upload{ID: stageID, Entry: fileID, Parent: folderID, Name: "Image.png", Size: len(data), MIME: "image/png"}))
	for offset := 0; offset < len(data); offset += ChunkBytes {
		must(t, s.WriteBlock(ctx, UploadBlock{stageID, offset, base64.StdEncoding.EncodeToString(data[offset:offset+ChunkBytes])}))
	}
	must(t, s.FinishUpload(ctx, EntryID{stageID}))
	read := func(req protocol.ResourceMediaRequest) (protocol.ResourceMediaBlock, error) {
		raw, err := json.Marshal(req)
		must(t, err)
		reply, err := readReferenceMedia(s, ctx, raw)
		var block protocol.ResourceMediaBlock
		if err == nil {
			must(t, protocol.Decode(reply.Value, &block))
		}
		return block, err
	}
	first, err := read(protocol.ResourceMediaRequest{ID: fileID})
	must(t, err)
	if first.Next != 10*ChunkBytes || first.MIME != "image/png" || first.Size != len(data) {
		t.Fatalf("unexpected first block: %d %s %d", first.Next, first.MIME, first.Size)
	}
	last, err := read(protocol.ResourceMediaRequest{ID: fileID, Revision: first.Revision, Offset: first.Next})
	must(t, err)
	if last.Next != len(data) || last.Revision != first.Revision {
		t.Fatal("invalid continuation")
	}
	if _, err := read(protocol.ResourceMediaRequest{ID: folderID}); err == nil {
		t.Fatal("folder media accepted")
	}
	must(t, s.Move(ctx, Location{Ref: Ref{ID: fileID, Revision: 1}, Parent: folderID, Name: "Renamed.png"}))
	if _, err := read(protocol.ResourceMediaRequest{ID: fileID, Revision: first.Revision, Offset: first.Next}); err == nil {
		t.Fatal("stale revision accepted")
	}
	must(t, s.Trash(ctx, TrashRequest{Ref: Ref{ID: folderID, Revision: 1}}))
	if _, err := read(protocol.ResourceMediaRequest{ID: fileID}); err == nil {
		t.Fatal("trashed descendant media accepted")
	}
}
