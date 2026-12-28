package backend

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
)

func sidebarStore(t *testing.T) *Store {
	t.Helper()
	s, err := openTest(t,t.Context(),t.TempDir())
	must(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return s
}
func sidebarID(n int) string { return fmt.Sprintf("%032x", n) }
func createSidebarPage(t *testing.T, s *Store, n int, parent string) string {
	t.Helper()
	id := sidebarID(n)
	must(t, s.CreateTreeEntry(t.Context(), TreeCreateRequest{ID: id, Parent: parent, Kind: "page", Title: fmt.Sprintf("Page %03d", n)}))
	return id
}
func treeRef(t *testing.T, s *Store, id string) Ref {
	t.Helper()
	var revision int
	must(t, s.QueryRowContext(t.Context(), "SELECT revision FROM page_tree WHERE id=?", id).Scan(&revision))
	return Ref{ID: id, Revision: revision}
}
func treeIDs(t *testing.T, s *Store, parent string) []string {
	t.Helper()
	p, err := s.ListTree(t.Context(), TreeListRequest{Parent: parent})
	must(t, err)
	ids := []string{}
	for _, e := range p.Items {
		ids = append(ids, e.ID)
	}
	return ids
}
func TestSidebarV9MigrationPreservesContentAndDeterministicOrder(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", schema+blockSchema+collectionSchema+recordSchema+collectionViewSchema+collectionLinkSchema+collectionRollupSchema+indexChangesSchema, treeSchema, blockKindSchema, pageExperienceSchema, recordPageSchema, recordKnowledgeSchema, templateSchema, recordProjectionSchema, canonicalRecordIndexSchema)
	must(t, err)
	old := &Store{NativeRepository: testRepository{db}}
	for _, id := range []string{sidebarID(1), sidebarID(2)} {
		must(t, old.Save(ctx, SaveRequest{Ref: Ref{ID: id}, Title: map[bool]string{true: "Zulu", false: "Alpha"}[id == sidebarID(1)], Content: json.RawMessage(empty)}))
	}
	must(t, old.Close())
	s, err := openTest(t,ctx,dir)
	must(t, err)
	defer s.Close()
	if got := treeIDs(t, s, ""); !reflect.DeepEqual(got, []string{sidebarID(2), sidebarID(1)}) {
		t.Fatal(got)
	}
	must(t, s.RenamePage(ctx, TreeRenameRequest{Ref: Ref{ID: sidebarID(1), Revision: 1}, Title: "AAA"}))
	if got := treeIDs(t, s, ""); !reflect.DeepEqual(got, []string{sidebarID(2), sidebarID(1)}) {
		t.Fatal("rename changed manual order", got)
	}
	doc, err := s.Get(ctx, sidebarID(1))
	must(t, err)
	if doc.Revision != 2 || doc.Title != "AAA" {
		t.Fatal(doc)
	}
	var integrity string
	must(t, s.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity))
	if integrity != "ok" {
		t.Fatal(integrity)
	}
}
func TestSidebarStableNeighborsPaginationAndConcurrentEdits(t *testing.T) {
	s := sidebarStore(t)
	ctx := t.Context()
	for n := 1; n <= 30; n++ {
		createSidebarPage(t, s, n, "")
	}
	first, err := s.ListTree(ctx, TreeListRequest{})
	must(t, err)
	if len(first.Items) != 24 || first.Next == "" {
		t.Fatal(first)
	}
	a, b := sidebarID(30), sidebarID(2)
	anchor := treeRef(t, s, b)
	must(t, s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: treeRef(t, s, a), BeforeID: b, NeighborRevision: anchor.Revision}))
	if _, err := s.ListTree(ctx, TreeListRequest{After: first.Next}); err == nil {
		t.Fatal("stale pagination accepted")
	}
	got := treeIDs(t, s, "")
	if got[1] != a || got[2] != b {
		t.Fatal(got)
	}
	if s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: Ref{ID: a, Revision: 1}, AfterID: b, NeighborRevision: anchor.Revision}) == nil {
		t.Fatal("stale move accepted")
	}
	if s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: treeRef(t, s, a), BeforeID: sidebarID(999), NeighborRevision: 1}) == nil {
		t.Fatal("missing neighbor accepted")
	}
	folder := sidebarID(99)
	must(t, s.CreateTreeEntry(ctx, TreeCreateRequest{ID: folder, Kind: "folder", Title: "Folder"}))
	must(t, s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: treeRef(t, s, a), Parent: folder}))
	if s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: treeRef(t, s, folder), Parent: a}) == nil {
		t.Fatal("cycle accepted")
	}
	if s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: treeRef(t, s, b), Parent: folder, BeforeID: sidebarID(3), NeighborRevision: 1}) == nil {
		t.Fatal("foreign neighbor accepted")
	}
}
func TestSidebarRenameUsesDocumentRevisionAndPreservesBody(t *testing.T) {
	s := sidebarStore(t)
	ctx := t.Context()
	id := createSidebarPage(t, s, 1, "")
	other := createSidebarPage(t, s, 2, "")
	must(t, s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: treeRef(t, s, id), Parent: other}))
	before, err := s.Get(ctx, id)
	must(t, err)
	if s.RenamePage(ctx, TreeRenameRequest{Ref: treeRef(t, s, id), Title: "Wrong revision"}) == nil {
		t.Fatal("tree revision used for content rename")
	}
	must(t, s.RenamePage(ctx, TreeRenameRequest{Ref: before.Ref, Title: "  Renamed  "}))
	after, err := s.Get(ctx, id)
	must(t, err)
	if after.Title != "Renamed" || string(after.Content) != string(before.Content) {
		t.Fatal(after)
	}
	for _, title := range []string{"", " ", "bad\nname", strings.Repeat("é", 111)} {
		if s.RenamePage(ctx, TreeRenameRequest{Ref: after.Ref, Title: title}) == nil {
			t.Fatal("invalid title", title)
		}
	}
	must(t, s.SetPageOptions(ctx, SetPageOptionsRequest{ID: id, PageOptions: PageOptions{Locked: true}}))
	if s.RenamePage(ctx, TreeRenameRequest{Ref: after.Ref, Title: "Locked"}) == nil {
		t.Fatal("locked rename")
	}
	if s.Delete(ctx, after.Ref) == nil {
		t.Fatal("locked trash")
	}
}
func TestSidebarFavoritePaginationOrderingAndMetadataCAS(t *testing.T) {
	s := sidebarStore(t)
	ctx := t.Context()
	for n := 1; n <= 55; n++ {
		id := createSidebarPage(t, s, n, "")
		must(t, s.SetPageOptions(ctx, SetPageOptionsRequest{ID: id, PageOptions: PageOptions{Favorite: true}}))
	}
	ids := []string{}
	cursor := ""
	for {
		p, err := s.FavoriteList(ctx, FavoriteListRequest{After: cursor})
		must(t, err)
		for _, e := range p.Items {
			ids = append(ids, e.ID)
		}
		if p.Next == "" {
			break
		}
		cursor = p.Next
	}
	if len(ids) != 55 {
		t.Fatal(len(ids))
	}
	p, err := s.FavoriteList(ctx, FavoriteListRequest{})
	must(t, err)
	ref := Ref{ID: sidebarID(55), Revision: 1}
	must(t, s.MoveFavorite(ctx, FavoriteMoveRequest{Ref: ref, BeforeID: sidebarID(1)}))
	if s.MoveFavorite(ctx, FavoriteMoveRequest{Ref: ref, AfterID: sidebarID(2)}) == nil {
		t.Fatal("stale favorite order accepted")
	}
	if _, err := s.FavoriteList(ctx, FavoriteListRequest{After: p.Next}); err == nil {
		t.Fatal("stale favorites cursor accepted")
	}
	p, err = s.FavoriteList(ctx, FavoriteListRequest{})
	must(t, err)
	if p.Items[0].ID != ref.ID {
		t.Fatal(p.Items[0])
	}
	context, err := s.PageContext(ctx, PageContextRequest{ID: ref.ID})
	must(t, err)
	must(t, s.SetPageOptions(ctx, SetPageOptionsRequest{ID: ref.ID, PageOptions: PageOptions{Revision: context.Options.Revision, Favorite: true, Icon: "📘"}}))
	p, err = s.FavoriteList(ctx, FavoriteListRequest{})
	must(t, err)
	if p.Items[0].Icon != "📘" {
		t.Fatal(p.Items[0])
	}
}
func TestSidebarTrashRestoresIdentityHierarchyAndFavorites(t *testing.T) {
	s := sidebarStore(t)
	ctx := t.Context()
	id := createSidebarPage(t, s, 1, "")
	child := createSidebarPage(t, s, 2, id)
	before, err := s.Get(ctx, id)
	must(t, err)
	var envelope map[string]any
	must(t, json.Unmarshal(before.Content, &envelope))
	blocks, _, err := collectBlocks(envelope, false)
	must(t, err)
	must(t, s.SetPageOptions(ctx, SetPageOptionsRequest{ID: id, PageOptions: PageOptions{Favorite: true, Icon: "📘"}}))
	must(t, s.Delete(ctx, before.Ref))
	doc, err := s.Get(ctx, id)
	must(t, err)
	if doc != nil {
		t.Fatal("trash visible")
	}
	block, err := s.BlockMetadata(ctx, blocks[0].id)
	must(t, err)
	if block != nil {
		t.Fatal("trashed block visible")
	}
	path, err := s.TreePath(ctx, documentID{ID: child})
	must(t, err)
	if !reflect.DeepEqual(path, []string{child}) {
		t.Fatal(path)
	}
	p, err := s.TrashList(ctx, FavoriteListRequest{})
	must(t, err)
	if len(p.Items) != 1 || p.Items[0].Title != before.Title {
		t.Fatal(p)
	}
	must(t, s.RestoreTrash(ctx, p.Items[0].Ref))
	doc, err = s.Get(ctx, id)
	must(t, err)
	if doc.Revision != 3 || string(doc.Content) != string(before.Content) {
		t.Fatal(doc)
	}
	path, err = s.TreePath(ctx, documentID{ID: child})
	must(t, err)
	if !reflect.DeepEqual(path, []string{id, child}) {
		t.Fatal(path)
	}
	block, err = s.BlockMetadata(ctx, blocks[0].id)
	must(t, err)
	if block == nil || block.DocumentID != id {
		t.Fatal(block)
	}
	favorites, err := s.FavoriteList(ctx, FavoriteListRequest{})
	must(t, err)
	if len(favorites.Items) != 1 || favorites.Items[0].Icon != "📘" {
		t.Fatal(favorites)
	}
	if s.RestoreTrash(ctx, p.Items[0].Ref) == nil {
		t.Fatal("replay restore")
	}
}
func TestSidebarTrashMissingParentPurgeAndChangedChildren(t *testing.T) {
	s := sidebarStore(t)
	ctx := t.Context()
	parent := createSidebarPage(t, s, 1, "")
	id := createSidebarPage(t, s, 2, parent)
	child := createSidebarPage(t, s, 3, id)
	must(t, s.Delete(ctx, Ref{ID: id, Revision: 1}))
	must(t, s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: treeRef(t, s, child)}))
	must(t, s.Delete(ctx, Ref{ID: parent, Revision: 1}))
	must(t, s.RestoreTrash(ctx, Ref{ID: id, Revision: 2}))
	if got := treeIDs(t, s, ""); len(got) != 2 {
		t.Fatal(got)
	}
	must(t, s.Delete(ctx, Ref{ID: id, Revision: 3}))
	must(t, s.PurgeTrash(ctx, Ref{ID: id, Revision: 4}))
	if s.RestoreTrash(ctx, Ref{ID: id, Revision: 4}) == nil {
		t.Fatal("purged restore")
	}
	if s.CreateTreeEntry(ctx, TreeCreateRequest{ID: id, Kind: "page", Title: "Reuse"}) == nil {
		t.Fatal("purged identity reused")
	}
	doc, err := s.Get(ctx, child)
	must(t, err)
	if doc == nil {
		t.Fatal("child lost")
	}
	var count int
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM pragma_foreign_key_check").Scan(&count))
	if count != 0 {
		t.Fatal(count)
	}
}

func TestSidebarTrashFolderIdentityAndLateCheckpoint(t *testing.T) {
	s := sidebarStore(t)
	ctx := t.Context()
	folder := sidebarID(1)
	must(t, s.CreateTreeEntry(ctx, TreeCreateRequest{ID: folder, Kind: "folder", Title: "Folder"}))
	id := createSidebarPage(t, s, 2, folder)
	must(t, s.TrashEntry(ctx, TrashRequest{Ref: treeRef(t, s, folder), Kind: "folder"}))
	must(t, s.RestoreTrash(ctx, Ref{ID: folder, Revision: 2}))
	must(t, s.TrashEntry(ctx, TrashRequest{Ref: treeRef(t, s, folder), Kind: "folder"}))
	p, err := s.TrashList(ctx, FavoriteListRequest{})
	must(t, err)
	must(t, s.PurgeTrash(ctx, p.Items[0].Ref))
	if s.CreateTreeEntry(ctx, TreeCreateRequest{ID: folder, Kind: "folder", Title: "Reuse"}) == nil {
		t.Fatal("purged folder ID reused")
	}
	if s.CreateTreeEntry(ctx, TreeCreateRequest{ID: folder, Kind: "page", Title: "Reuse"}) == nil {
		t.Fatal("purged folder reused as page")
	}
	req := beginRequest(id, sidebarID(99), 1, []byte(empty))
	req.Recovery = true
	writeAll(t, s, req, []byte(empty))
	must(t, s.Delete(ctx, Ref{ID: id, Revision: 1}))
	must(t, s.PurgeTrash(ctx, Ref{ID: id, Revision: 2}))
	if s.Commit(ctx, TransferID{Transfer: req.Transfer}) == nil {
		t.Fatal("late checkpoint resurrected purged draft")
	}
	draft, err := s.RecoveryHeader(ctx, documentID{ID: id})
	must(t, err)
	if draft != nil {
		t.Fatal("purged draft returned")
	}
}

func TestSidebarConcurrentMovesRejectStaleSource(t *testing.T) {
	s := sidebarStore(t)
	ctx := t.Context()
	a := createSidebarPage(t, s, 1, "")
	b := createSidebarPage(t, s, 2, "")
	c := createSidebarPage(t, s, 3, "")
	ref := treeRef(t, s, a)
	results := make(chan error, 2)
	for _, id := range []string{b, c} {
		anchor := treeRef(t, s, id)
		go func() {
			results <- s.MoveTreeEntry(ctx, TreeMoveRequest{Ref: ref, BeforeID: anchor.ID, NeighborRevision: anchor.Revision})
		}()
	}
	success := 0
	for range 2 {
		if <-results == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("concurrent stale moves succeeded %d times", success)
	}
}

func TestSidebarTrashKeepsSiblingOrderAndRestoresBetweenStableNeighbors(t *testing.T) {
	s := sidebarStore(t)
	ctx := t.Context()
	a := createSidebarPage(t, s, 1, "")
	parent := createSidebarPage(t, s, 2, "")
	z := createSidebarPage(t, s, 3, "")
	c := createSidebarPage(t, s, 4, parent)
	d := createSidebarPage(t, s, 5, parent)
	must(t, s.Delete(ctx, Ref{ID: parent, Revision: 1}))
	if ids := treeIDs(t, s, ""); !reflect.DeepEqual(ids, []string{a, c, d, z}) {
		t.Fatal("promotion reordered siblings", ids)
	}
	must(t, s.RestoreTrash(ctx, Ref{ID: parent, Revision: 2}))
	if ids := treeIDs(t, s, ""); !reflect.DeepEqual(ids, []string{a, parent, z}) {
		t.Fatal("restore lost original neighbors", ids)
	}
	if ids := treeIDs(t, s, parent); !reflect.DeepEqual(ids, []string{c, d}) {
		t.Fatal("restore reordered children", ids)
	}
}

func TestSidebarFavoritesKeepCanonicalRecordOwnership(t *testing.T) {
	s := sidebarStore(t)
	ctx := t.Context()
	plain := createSidebarPage(t, s, 1, "")
	collection, record, document := sidebarID(10), sidebarID(11), sidebarID(12)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: collection}, Title: "Collection"}))
	must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: collection, Revision: 1}, RecordID: record, Title: "Record"}))
	must(t, s.EnsureRecordPage(ctx, EnsureRecordPageRequest{Ref: Ref{ID: collection, Revision: 2}, RecordID: record, RecordRevision: 1, DocumentID: document}))
	page, err := s.ListTree(ctx, TreeListRequest{})
	must(t, err)
	if len(page.Items) != 1 || page.Items[0].ID != plain {
		t.Fatal("record body leaked into standalone navigation", page)
	}
	must(t, s.SetPageOptions(ctx, SetPageOptionsRequest{ID: document, PageOptions: PageOptions{Favorite: true}}))
	favorites, err := s.FavoriteList(ctx, FavoriteListRequest{})
	must(t, err)
	if len(favorites.Items) != 1 || favorites.Items[0].RecordID != record {
		t.Fatal("favorite lost canonical record", favorites)
	}
	if s.TrashEntry(ctx, TrashRequest{Ref: Ref{ID: document, Revision: 1}, Kind: "page"}) == nil {
		t.Fatal("record body trashed independently")
	}
}
