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
	body := "Approved text"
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
	want := "name: Notes.txt\nkind: file\nsize: 13 bytes\nMIME: text/plain\n\n" + body
	if !file.Supported || file.Fragments[0].FragmentID != "file-text" || file.Fragments[0].Partial || file.Fragments[0].Text != want {
		t.Fatalf("unexpected file projection: %+v", file)
	}
	boundedRequest := request
	boundedRequest.MaxBytes = 16
	bounded, err := readContent(boundedRequest)
	must(t, err)
	if !bounded.Fragments[0].Partial || len(bounded.Fragments[0].Text) > boundedRequest.MaxBytes {
		t.Fatalf("unbounded file excerpt: %+v", bounded)
	}
	must(t, store.Move(ctx, Location{Ref: Ref{ID: fileID, Revision: 1}, Parent: folderID, Name: "Moved.txt"}))
	assertCode(request, protocol.Unavailable)
	request.Revision = "2"
	file, err = readContent(request)
	must(t, err)
	if !strings.Contains(file.Fragments[0].Text, "Moved.txt") {
		t.Fatalf("current revision missing: %+v", file)
	}

	folderRequest := request
	folderRequest.Ref.ID = folderID
	folderRequest.Revision = "1"
	folder, err := readContent(folderRequest)
	must(t, err)
	if !folder.Supported || folder.Fragments[0].FragmentID != "entry-metadata" || folder.Fragments[0].Partial || folder.Fragments[0].Text != "name: Проекты\nkind: folder" {
		t.Fatalf("unexpected folder projection: %+v", folder)
	}
	folderRequest.MaxBytes = len("name: П") + 1
	folder, err = readContent(folderRequest)
	must(t, err)
	if !folder.Fragments[0].Partial || !utf8.ValidString(folder.Fragments[0].Text) || folder.Fragments[0].Text != "name: П" {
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

func TestKnowledgeTextMediaAndEncoding(t *testing.T) {
	for _, tc := range []struct {
		media, raw, want string
		supported bool
	}{
		{"text/plain", "\ufeffИтог\r\nготов", "Итог\nготов", true},
		{"text/markdown", "# Heading", "# Heading", true},
		{"text/csv", "a,b\n1,2", "a,b\n1,2", true},
		{"application/json", "{\"a\":1}", "{\"a\":1}", true},
		{"application/xml", "<a>text</a>", "<a>text</a>", true},
		{"text/x-go", "package main", "package main", true},
		{"text/html", "<html><head><title>hidden</title></head><body><p>visible &amp; text</p><script>hidden</script><style>hidden</style></body></html>", "visible & text", true},
		{"application/octet-stream", "pretend text", "", false},
		{"application/pdf", "%PDF-1.7", "", false},
		{"text/plain", "\x00binary", "", false},
		{"text/plain", "\xff", "", false},
	} {
		got, ok := decodeKnowledgeText([]byte(tc.raw), knowledgeTextMedia(tc.media))
		if ok != tc.supported || got != tc.want {
			t.Errorf("%s: got %q %t, want %q %t", tc.media, got, ok, tc.want, tc.supported)
		}
	}
}
