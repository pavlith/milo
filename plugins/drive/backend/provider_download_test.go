package backend

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"testing"
)

func TestLocalProviderDownloadPinsVersion(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()

	data := bytes.Repeat([]byte("milo"), 11*ChunkBytes/4+1)
	must(t, store.BeginUpload(ctx, Upload{ID: stageID, Entry: fileID, Name: "file.txt", Size: len(data), MIME: "text/plain"}))
	for offset := 0; offset < len(data); offset += ChunkBytes {
		must(t, store.WriteBlock(ctx, UploadBlock{
			ID: stageID, Offset: offset,
			Data: base64.StdEncoding.EncodeToString(data[offset:min(offset+ChunkBytes, len(data))]),
		}))
	}
	must(t, store.FinishUpload(ctx, EntryID{ID: stageID}))

	provider := localProvider{store: store}
	original, err := provider.entry(ctx, fileID)
	must(t, err)
	must(t, store.BeginUpload(ctx, Upload{ID: nextID, Entry: fileID, Name: original.Name, Revision: original.Revision}))
	must(t, store.FinishUpload(ctx, EntryID{ID: nextID}))

	stream, err := provider.downloadEntry(ctx, original)
	must(t, err)
	defer stream.Close()
	var downloaded bytes.Buffer
	_, err = io.CopyBuffer(&downloaded, stream, make([]byte, 17))
	must(t, err)
	if !bytes.Equal(downloaded.Bytes(), data) {
		t.Fatal("download did not preserve the selected version")
	}

	current, err := provider.entry(ctx, fileID)
	must(t, err)
	empty, err := provider.downloadEntry(ctx, current)
	must(t, err)
	defer empty.Close()
	content, err := io.ReadAll(empty)
	must(t, err)
	if len(content) != 0 {
		t.Fatal("empty version returned content")
	}

	current.Size++
	if _, err := provider.downloadEntry(ctx, current); !errors.Is(err, failure("fileChanged")) {
		t.Fatalf("changed size: got %v", err)
	}
}

func TestLocalProviderRejectsFolderDownload(t *testing.T) {
	provider := localProvider{}
	if _, err := provider.downloadEntry(t.Context(), Entry{Kind: "folder"}); !errors.Is(err, errUnsupported) {
		t.Fatalf("folder download: got %v", err)
	}
}
