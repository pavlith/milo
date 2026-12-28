package backend

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
)

func TestPageTreeMigrationAndNestedPages(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	// Construct an actual v1 release profile, then exercise migrations through the current schema.
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", schema+blockSchema+collectionSchema+recordSchema+collectionViewSchema+collectionLinkSchema+collectionRollupSchema+indexChangesSchema)
	must(t, err)
	old := &Store{NativeRepository: testRepository{db}}
	original := strings.Repeat("a", 32)
	// Use the original write primitives rather than current Store.Save, which
	// now expects the v5 record-page mapping to exist.
	body, entries, err := prepareBlocks(json.RawMessage(empty), true)
	must(t, err)
	must(t, local.Transaction(ctx, db, func(tx *sql.Tx) error {
		if err := insertDocument(ctx, tx, original, "Existing", body); err != nil {
			return err
		}
		return replaceBlocks(ctx, tx, original, entries)
	}))
	must(t, old.Close())

	s, err := openTest(t,ctx,dir)
	must(t, err)
	defer func() { _ = s.Close() }()
	var version int
	must(t, s.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	if version != 14 {
		t.Fatalf("schema version: %d", version)
	}
	root, err := s.ListTree(ctx, TreeListRequest{})
	must(t, err)
	if len(root.Items) != 1 || root.Items[0].ID != original {
		t.Fatalf("migrated root: %+v", root)
	}

	folder := strings.Repeat("b", 32)
	page := strings.Repeat("c", 32)
	child := strings.Repeat("d", 32)
	must(t, s.CreateTreeEntry(ctx, TreeCreateRequest{ID: folder, Kind: "folder", Title: " Projects "}))
	must(t, s.CreateTreeEntry(ctx, TreeCreateRequest{ID: page, Parent: folder, Kind: "page", Title: "Milo"}))
	must(t, s.CreateTreeEntry(ctx, TreeCreateRequest{ID: child, Parent: page, Kind: "page", Title: "Roadmap"}))
	path, err := s.TreePath(ctx, documentID{ID: child})
	must(t, err)
	if !reflect.DeepEqual(path, []string{folder, page, child}) {
		t.Fatalf("path: %v", path)
	}
	doc, err := s.Get(ctx, page)
	must(t, err)
	if doc == nil || doc.Revision != 1 || doc.Title != "Milo" {
		t.Fatalf("page: %+v", doc)
	}
	if err := s.PurgeTrash(ctx, Ref{ID: folder, Revision: 1}); err == nil {
		t.Fatal("live folder purged")
	}
	if err := s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: Ref{ID: folder, Revision: 1}, Parent: child}); err == nil {
		t.Fatal("cycle accepted")
	}
	if err := s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: Ref{ID: page, Revision: 1}, Parent: strings.Repeat("e", 32)}); err == nil {
		t.Fatal("missing parent accepted")
	}
	must(t, s.RenameFolder(ctx, TreeRenameRequest{Ref: Ref{ID: folder, Revision: 1}, Title: "Work"}))
	if err := s.RenameFolder(ctx, TreeRenameRequest{Ref: Ref{ID: folder, Revision: 1}, Title: "Stale"}); err == nil {
		t.Fatal("stale rename accepted")
	}
	must(t, s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: Ref{ID: original, Revision: 1}, Parent: page}))
	must(t, s.Delete(ctx, Ref{ID: page, Revision: 1}))
	path, err = s.TreePath(ctx, documentID{ID: child})
	must(t, err)
	if !reflect.DeepEqual(path, []string{folder, child}) {
		t.Fatalf("children not preserved: %v", path)
	}
	path, err = s.TreePath(ctx, documentID{ID: original})
	must(t, err)
	if !reflect.DeepEqual(path, []string{folder, original}) {
		t.Fatalf("original not preserved: %v", path)
	}
	must(t, s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: Ref{ID: child, Revision: 2}}))
	must(t, s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: Ref{ID: original, Revision: 3}}))
	must(t, s.TrashEntry(ctx, TrashRequest{Ref: Ref{ID: folder, Revision: 3}, Kind: "folder"}))
	must(t, s.PurgeTrash(ctx, Ref{ID: folder, Revision: 4}))
	must(t, s.Close())
	s, err = openTest(t,ctx,dir)
	must(t, err)
	root, err = s.ListTree(ctx, TreeListRequest{})
	must(t, err)
	if len(root.Items) != 2 {
		t.Fatalf("reopened root: %+v", root)
	}
}

func TestPageTreePaginationAndDepth(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	for i := 1; i <= pageSize+2; i++ {
		must(t, s.CreateTreeEntry(ctx, TreeCreateRequest{ID: fmt.Sprintf("%032x", i), Kind: "folder", Title: "Folder"}))
	}
	first, err := s.ListTree(ctx, TreeListRequest{})
	must(t, err)
	if len(first.Items) != pageSize || first.Next == "" {
		t.Fatalf("first: %+v", first)
	}
	second, err := s.ListTree(ctx, TreeListRequest{After: first.Next})
	must(t, err)
	if len(second.Items) != 2 || second.Next != "" {
		t.Fatalf("second: %+v", second)
	}
	parent := ""
	for depth := 0; depth <= maxTreeDepth; depth++ {
		id := fmt.Sprintf("%032x", 100+depth)
		must(t, s.CreateTreeEntry(ctx, TreeCreateRequest{ID: id, Parent: parent, Kind: "folder", Title: "Nested"}))
		parent = id
	}
	if err := s.CreateTreeEntry(ctx, TreeCreateRequest{ID: strings.Repeat("f", 32), Parent: parent, Kind: "page", Title: "Too deep"}); err == nil {
		t.Fatal("unbounded tree accepted")
	}
}
