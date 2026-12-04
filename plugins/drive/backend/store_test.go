package backend

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

const (
	folderID = "00000000000000000000000000000001"
	childID  = "00000000000000000000000000000002"
	fileID   = "00000000000000000000000000000003"
	stageID  = "00000000000000000000000000000004"
	nextID   = "00000000000000000000000000000005"
)

func TestVersionsAndFolderVisibility(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	must(t, s.Folder(ctx, Location{Ref: Ref{ID: folderID}, Name: "Проекты"}))
	must(t, s.Folder(ctx, Location{Ref: Ref{ID: childID}, Parent: folderID, Name: "Notes"}))
	if s.Move(ctx, Location{Ref: Ref{folderID, 1}, Parent: childID, Name: "Cycle"}) == nil {
		t.Fatal("folder cycle accepted")
	}
	data := []byte(strings.Repeat("x", ChunkBytes*11) + "tail")
	must(t, s.BeginUpload(ctx, Upload{ID: stageID, Entry: fileID, Parent: childID, Name: "Notes.txt", Size: len(data), MIME: "text/plain"}))
	if s.FinishUpload(ctx, EntryID{stageID}) == nil {
		t.Fatal("partial upload is visible")
	}
	retry := base64.StdEncoding.EncodeToString(data[:ChunkBytes])
	must(t, s.WriteBlock(ctx, UploadBlock{stageID, 0, retry}))
	must(t, s.WriteBlock(ctx, UploadBlock{stageID, 0, retry}))
	changed := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, ChunkBytes))
	if s.WriteBlock(ctx, UploadBlock{stageID, 0, changed}) == nil {
		t.Fatal("conflicting retry accepted")
	}
	for offset := ChunkBytes; offset < len(data); offset += ChunkBytes {
		must(t, s.WriteBlock(ctx, UploadBlock{stageID, offset, base64.StdEncoding.EncodeToString(data[offset:min(offset+ChunkBytes, len(data))])}))
	}
	must(t, s.FinishUpload(ctx, EntryID{stageID}))
	entry, err := s.Get(ctx, fileID)
	must(t, err)
	if entry.Version != 1 || entry.Size != len(data) || entry.Revision != 1 {
		t.Fatalf("entry: %+v", entry)
	}
	directory, err := s.List(ctx, ListRequest{Parent: childID})
	must(t, err)
	if len(directory.Path) != 2 || directory.Path[0].ID != folderID || len(directory.Items) != 1 {
		t.Fatalf("directory: %+v", directory)
	}
	var result []byte
	for start := 0; start < len(data); {
		block, err := s.Read(ctx, ReadRequest{fileID, 1, start})
		must(t, err)
		decoded, err := base64.StdEncoding.DecodeString(block.Data)
		must(t, err)
		result = append(result, decoded...)
		if block.Next <= start {
			t.Fatal("read did not advance")
		}
		start = block.Next
	}
	if !bytes.Equal(result, data) {
		t.Fatal("original content changed")
	}
	must(t, s.BeginUpload(ctx, Upload{ID: nextID, Entry: fileID, Name: entry.Name, Size: 0, Revision: entry.Revision}))
	must(t, s.FinishUpload(ctx, EntryID{nextID}))
	versions, err := s.Versions(ctx, VersionsRequest{ID: fileID})
	must(t, err)
	if len(versions.Items) != 2 || versions.Items[0].Version != 2 || versions.Items[1].Size != len(data) {
		t.Fatalf("versions: %+v", versions)
	}
	must(t, s.RestoreVersion(ctx, VersionRestore{Ref: Ref{fileID, 2}, Version: 1}))
	must(t, s.Trash(ctx, TrashRequest{Ref: Ref{ID: folderID, Revision: 1}}))
	if _, err := s.Get(ctx, fileID); err == nil {
		t.Fatal("trashed descendant is readable")
	}
	if _, err := s.Read(ctx, ReadRequest{fileID, 1, 0}); err == nil {
		t.Fatal("trashed descendant content is readable")
	}
	if _, err := s.List(ctx, ListRequest{Parent: childID}); err == nil {
		t.Fatal("trashed descendants appear in a known directory")
	}
	search, err := s.List(ctx, ListRequest{Global: true, Search: "notes"})
	must(t, err)
	if len(search.Items) != 0 {
		t.Fatal("trashed items in search")
	}
	must(t, s.Trash(ctx, TrashRequest{Ref: Ref{folderID, 2}, Restore: true}))
	must(t, s.Move(ctx, Location{Ref: Ref{fileID, 3}, Parent: "", Name: "Moved.txt"}))
	entry, err = s.Get(ctx, fileID)
	must(t, err)
	if entry.Version != 1 || entry.Name != "Moved.txt" || entry.Parent != "" {
		t.Fatalf("move and restore: %+v", entry)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
