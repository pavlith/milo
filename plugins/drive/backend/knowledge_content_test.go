package backend

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestDriveKnowledgeContent(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	backend := handler(func(context.Context, string) (*Store, error) { return store, nil }, false)
	read := backend.Integrations[ID+".knowledge-resource-content"]
	if read == nil {
		t.Fatal("resource-content handler is missing")
	}
	must(t, backend.Activate(ctx, nil, protocol.Init{ID: ID}))
	must(t, store.Folder(ctx, Location{Ref: Ref{ID: folderID}, Name: "Проекты"}))
	body := "PRIVATE BODY"
	must(t, store.BeginUpload(ctx, Upload{ID: stageID, Entry: fileID, Parent: folderID, Name: "Notes.txt", Size: len(body), MIME: `text/plain; name="hidden"`}))
	must(t, store.WriteBlock(ctx, UploadBlock{stageID, 0, base64.StdEncoding.EncodeToString([]byte(body))}))
	must(t, store.FinishUpload(ctx, EntryID{stageID}))
	request := protocol.ResourceContentRequest{
		Version:  protocol.ResourceContentVersion,
		Ref:      protocol.ResourceRef{Owner: ID, Type: "entry", ID: fileID},
		Revision: "1",
		MaxBytes: protocol.MaxResourceContentBytes,
	}
	readContent := func(request protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
		t.Helper()
		payload, err := json.Marshal(request)
		must(t, err)
		response, err := read(ctx, payload)
		if err != nil {
			return protocol.ResourceContent{}, err
		}
		var content protocol.ResourceContent
		must(t, protocol.Decode(response.Value, &content))
		if !content.ValidFor(request) {
			t.Fatalf("invalid resource content: %+v", content)
		}
		return content, nil
	}
	assertCode := func(request protocol.ResourceContentRequest, code int) {
		t.Helper()
		_, err := readContent(request)
		var wire *protocol.Error
		if !errors.As(err, &wire) || wire.Code != code {
			t.Fatalf("got %v, want protocol error %d", err, code)
		}
	}

	file, err := readContent(request)
	must(t, err)
	want := "body: unsupported\nname: Notes.txt\nkind: file\nsize: 12 bytes\nMIME: text/plain"
	if !file.Supported || file.FragmentID != "entry-metadata" || !file.Partial || file.Text != want {
		t.Fatalf("unexpected file projection: %+v", file)
	}
	must(t, store.Move(ctx, Location{Ref: Ref{ID: fileID, Revision: 1}, Parent: folderID, Name: "Moved.txt"}))
	assertCode(request, protocol.Unavailable)
	request.Revision = "2"
	file, err = readContent(request)
	must(t, err)
	if !strings.Contains(file.Text, "Moved.txt") {
		t.Fatalf("current revision missing: %+v", file)
	}

	folderRequest := request
	folderRequest.Ref.ID = folderID
	folderRequest.Revision = "1"
	folder, err := readContent(folderRequest)
	must(t, err)
	if !folder.Supported || folder.FragmentID != "entry-metadata" || folder.Partial || folder.Text != "name: Проекты\nkind: folder" {
		t.Fatalf("unexpected folder projection: %+v", folder)
	}
	folderRequest.MaxBytes = len("name: П") + 1
	folder, err = readContent(folderRequest)
	must(t, err)
	if !folder.Partial || !utf8.ValidString(folder.Text) || folder.Text != "name: П" {
		t.Fatalf("invalid truncated folder: %+v", folder)
	}

	wrongOwner := request
	wrongOwner.Ref.Owner = "pavlith.other"
	assertCode(wrongOwner, protocol.InvalidArguments)
	must(t, store.Trash(ctx, TrashRequest{Ref: Ref{ID: folderID, Revision: 1}}))
	assertCode(request, protocol.Unavailable)
	must(t, backend.Deactivate(ctx))
	assertCode(request, protocol.Unavailable)
}
