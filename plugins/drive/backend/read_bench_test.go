package backend

import (
	"encoding/base64"
	"strings"
	"testing"
)

func BenchmarkReadKnownFile(b *testing.B) {
	ctx := b.Context()
	store, err := Open(ctx, b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()

	_, err = store.ExecContext(ctx, `WITH RECURSIVE n(i) AS (
		SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i<10000
	)
	INSERT INTO entries(id,kind,name,name_key,revision,updated)
	SELECT printf('%032x',i),'folder',printf('Folder %05d',i),printf('folder %05d',i),1,0 FROM n`)
	if err != nil {
		b.Fatal(err)
	}
	const id = "10000000000000000000000000000000"
	const upload = "20000000000000000000000000000000"
	if err := store.BeginUpload(ctx, Upload{ID: upload, Entry: id, Parent: folderID, Name: "note.txt", Size: ChunkBytes}); err != nil {
		b.Fatal(err)
	}
	block := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", ChunkBytes)))
	if err := store.WriteBlock(ctx, UploadBlock{ID: upload, Data: block}); err != nil {
		b.Fatal(err)
	}
	if err := store.FinishUpload(ctx, EntryID{upload}); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := store.Read(ctx, ReadRequest{ID: id, Version: 1}); err != nil {
			b.Fatal(err)
		}
	}
}
