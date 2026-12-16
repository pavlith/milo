package backend

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestReferenceFileSearchFiltersBeforePagination(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	must(t, s.Folder(ctx, Location{Ref: Ref{ID: folderID}, Name: "Media folder"}))
	data := []byte{137, 80, 78, 71, 13, 10, 26, 10}
	must(t, s.BeginUpload(ctx, Upload{ID: stageID, Entry: fileID, Parent: folderID, Name: "Media.png", Size: len(data), MIME: "image/png"}))
	must(t, s.WriteBlock(ctx, UploadBlock{stageID, 0, base64.StdEncoding.EncodeToString(data)}))
	must(t, s.FinishUpload(ctx, EntryID{stageID}))
	must(t, s.BeginUpload(ctx, Upload{ID: stageID, Entry: nextID, Parent: folderID, Name: "Media.txt", Size: 1, MIME: "text/plain"}))
	must(t, s.WriteBlock(ctx, UploadBlock{stageID, 0, base64.StdEncoding.EncodeToString([]byte("x"))}))
	must(t, s.FinishUpload(ctx, EntryID{stageID}))
	search := func(kind string) protocol.ResourceFileSearchPage {
		raw, err := json.Marshal(protocol.ResourceFileSearchRequest{Kind: kind, Search: "media"})
		must(t, err)
		reply, err := searchReferenceFiles(s, ctx, raw)
		must(t, err)
		var page protocol.ResourceFileSearchPage
		must(t, protocol.Decode(reply.Value, &page))
		return page
	}
	if got := search("image"); len(got.Items) != 1 || got.Items[0].ID != fileID {
		t.Fatalf("image search: %+v", got)
	}
	if got := search("file"); len(got.Items) != 2 {
		t.Fatalf("file search: %+v", got)
	}
	must(t, s.Trash(ctx, TrashRequest{Ref: Ref{ID: folderID, Revision: 1}}))
	if got := search("file"); len(got.Items) != 0 {
		t.Fatalf("trashed descendants leaked: %+v", got)
	}
}
