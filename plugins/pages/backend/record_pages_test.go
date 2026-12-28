package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestRecordPageLifecycle(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := openTest(t,ctx,dir)
	must(t, err)
	collection, record, document, other := strings.Repeat("a",32), strings.Repeat("b",32), strings.Repeat("c",32), strings.Repeat("d",32)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref:Ref{ID:collection},Title:"Collection"}))
	must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref:Ref{ID:collection,Revision:1},RecordID:record,Title:"Record"}))
	req := EnsureRecordPageRequest{Ref:Ref{ID:collection,Revision:1},RecordID:record,RecordRevision:1,DocumentID:document}
	if s.EnsureRecordPage(ctx,req)==nil { t.Fatal("stale collection accepted") }
	req.Revision=2
	must(t,s.EnsureRecordPage(ctx,req))
	req.DocumentID=other
	must(t,s.EnsureRecordPage(ctx,req))
	got,err:=s.RecordPageDocument(ctx,documentID{ID:record});must(t,err)
	if got==nil||got.ID!=document||got.Title!="Record"||got.Revision!=1 { t.Fatalf("page: %+v",got) }
	missing,err:=s.Get(ctx,other);must(t,err)
	if missing!=nil { t.Fatal("retry created another body") }
	root,err:=s.ListTree(ctx,TreeListRequest{});must(t,err)
	if len(root.Items)!=0 { t.Fatal("record body leaked into workspace tree") }
	context,err:=s.PageContext(ctx,PageContextRequest{ID:document});must(t,err)
	if context==nil||context.RecordID!=record { t.Fatalf("page context: %+v",context) }
	if s.MoveTreeEntry(ctx,TreeMoveRequest{Ref:Ref{ID:document,Revision:context.TreeRevision}})==nil { t.Fatal("record body moved independently") }

	ref:=protocol.ResourceRef{Owner:ID,Type:"record",ID:record}
	relations,revision,err:=s.relationSnapshot(ctx,ref,64);must(t,err)
	if revision!="3:1:p3"||len(relations.Edges)!=1||relations.Edges[0].Target.Type!="block"||relations.Edges[0].Kind!="contains" { t.Fatalf("relations: %+v %s",relations,revision) }
	must(t,s.Save(ctx,SaveRequest{Ref:Ref{ID:document,Revision:1},Title:"Renamed from page",Content:json.RawMessage(empty)}))
	row,err:=s.RecordMetadata(ctx,record);must(t,err)
	if row.Title!="Renamed from page"||row.Revision!=2||row.CollectionRevision!=4 { t.Fatalf("row: %+v",row) }
	must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:collection,Revision:4},RecordID:record,RecordRevision:2,Title:"Renamed from row"}))
	got,err=s.RecordPageDocument(ctx,documentID{ID:record});must(t,err)
	if got.Title!="Renamed from row"||got.Revision!=3 { t.Fatalf("page: %+v",got) }
	if s.Delete(ctx,Ref{ID:document,Revision:3})==nil { t.Fatal("independent deletion accepted") }
	must(t,s.Close())
	s,err=openTest(t,ctx,dir);must(t,err);defer s.Close()
	must(t,s.DeleteRecord(ctx,RecordDeleteRequest{Ref:Ref{ID:collection,Revision:5},RecordID:record,RecordRevision:3}))
	got,err=s.RecordPageDocument(ctx,documentID{ID:record});must(t,err)
	if got!=nil { t.Fatal("deleted record retains live body") }
	body,err:=s.Get(ctx,document);must(t,err)
	if body!=nil { t.Fatal("orphaned body") }
	var active int
	must(t,s.QueryRowContext(ctx,"SELECT count(*) FROM document_blocks WHERE document_id=? AND active=1",document).Scan(&active))
	if active!=0 { t.Fatal("orphaned live blocks") }
}

func TestDeleteCollectionRetiresRecordPage(t *testing.T) {
	ctx := t.Context()
	s,err:=openTest(t,ctx,t.TempDir());must(t,err);defer s.Close()
	collection,record,document:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32)
	must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:collection},Title:"Collection"}))
	must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:collection,Revision:1},RecordID:record,Title:"Record"}))
	must(t,s.EnsureRecordPage(ctx,EnsureRecordPageRequest{Ref:Ref{ID:collection,Revision:2},RecordID:record,RecordRevision:1,DocumentID:document}))
	must(t,s.DeleteCollection(ctx,Ref{ID:collection,Revision:3}))
	page,err:=s.Get(ctx,document);must(t,err)
	if page!=nil { t.Fatal("deleted collection retains record page") }
	if s.EnsureRecordPage(ctx,EnsureRecordPageRequest{Ref:Ref{ID:collection,Revision:3},RecordID:record,RecordRevision:1,DocumentID:document})==nil { t.Fatal("deleted record materialized") }
}

func TestRecordPagePropertyEditsKeepBodyRevision(t *testing.T) {
	ctx := t.Context()
	s,err:=openTest(t,ctx,t.TempDir());must(t,err);defer s.Close()
	collection,record,document,property:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32)
	must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:collection},Title:"Collection"}))
	must(t,s.SaveProperty(ctx,PropertySaveRequest{Ref:Ref{ID:collection,Revision:1},PropertyID:property,Name:"Score",Kind:"number",Create:true}))
	must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:collection,Revision:2},RecordID:record,Title:"Record"}))
	must(t,s.EnsureRecordPage(ctx,EnsureRecordPageRequest{Ref:Ref{ID:collection,Revision:3},RecordID:record,RecordRevision:1,DocumentID:document}))
	before,err:=s.Get(ctx,document);must(t,err)
	req:=RecordSaveRequest{Ref:Ref{ID:collection,Revision:4},RecordID:record,RecordRevision:1,Title:"Record",Changes:[]CellChange{{PropertyID:property,Value:json.RawMessage("0")}}}
	must(t,s.SaveRecord(ctx,req))
	if s.SaveRecord(ctx,req)==nil { t.Fatal("stale property edit accepted") }
	after,err:=s.Get(ctx,document);must(t,err)
	if after.Revision!=before.Revision||string(after.Content)!=string(before.Content) { t.Fatal("property-only edit rewrote page content") }
	cells,err:=s.ReadCells(ctx,CellReadRequest{Ref:Ref{ID:collection,Revision:5},RecordID:record});must(t,err)
	if len(cells.Items)!=1||string(cells.Items[0].Value)!="0" { t.Fatalf("cell patch: %+v",cells) }
	req.Revision=5;req.RecordRevision=2;req.Changes[0].Value=json.RawMessage("null")
	must(t,s.SaveRecord(ctx,req))
	cells,err=s.ReadCells(ctx,CellReadRequest{Ref:Ref{ID:collection,Revision:6},RecordID:record});must(t,err)
	if len(cells.Items)!=0 { t.Fatal("clear did not remove cell") }
}


func TestRecordNavigationCanonicalAndReadOnly(t *testing.T) {
	ctx:=t.Context()
	s,err:=openTest(t,ctx,t.TempDir());must(t,err);defer s.Close()
	collection,first,second,third,body:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32),strings.Repeat("e",32)
	must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:collection},Title:"Projects"}))
	for i,id:=range []string{first,second,third}{
		must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:collection,Revision:i+1},RecordID:id,Title:"Same"}))
	}
	_,action,err:=s.referenceTarget(ctx,"record",second);must(t,err)
	if action==nil||action.ID!=ID+".open"||action.Args["resource"]!=recordEditorResource(second){t.Fatalf("route: %+v",action)}
	page,err:=s.RecordPageDocument(ctx,documentID{ID:second});must(t,err)
	if page!=nil{t.Fatal("reference resolution allocated a body")}
	nav,err:=s.RecordNavigation(ctx,second,"");must(t,err)
	if nav.CollectionID!=collection||nav.CollectionRevision!=4||nav.Previous.ID!=first||nav.Next.ID!=third {t.Fatalf("navigation: %+v",nav)}
	must(t,s.EnsureRecordPage(ctx,EnsureRecordPageRequest{Ref:Ref{ID:collection,Revision:4},RecordID:second,RecordRevision:1,DocumentID:body}))
	_,action,err=s.referenceTarget(ctx,"document",body);must(t,err)
	if action.Args["resource"]!=recordEditorResource(second){t.Fatalf("document route: %+v",action)}
	var block string
	must(t,s.QueryRowContext(ctx,"SELECT id FROM document_blocks WHERE document_id=? AND active=1 LIMIT 1",body).Scan(&block))
	_,action,err=s.referenceTarget(ctx,"block",block);must(t,err)
	if action.Args["resource"]!=recordEditorResource(second)||action.Args["anchor"]!=block{t.Fatalf("block route: %+v",action)}
	context,err:=s.PageContext(ctx,PageContextRequest{ID:body});must(t,err)
	if context.RecordNavigation==nil||context.RecordNavigation.Next.ID!=third{t.Fatalf("context: %+v",context)}
	must(t,s.DeleteRecord(ctx,RecordDeleteRequest{Ref:Ref{ID:collection,Revision:5},RecordID:third,RecordRevision:1}))
	nav,err=s.RecordNavigation(ctx,second,"");must(t,err)
	if nav.Next!=nil||nav.Previous.ID!=first {t.Fatalf("deleted neighbor: %+v",nav)}
}

func TestConcurrentRecordPageMaterialization(t *testing.T){
 ctx:=t.Context();s,err:=openTest(t,ctx,t.TempDir());must(t,err);defer s.Close()
 c,r:=strings.Repeat("a",32),strings.Repeat("b",32)
 must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:c},Title:"Collection"}))
 must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:c,Revision:1},RecordID:r,Title:"Record"}))
 start:=make(chan struct{});results:=make(chan error,2)
 for _,char:=range []string{"c","d"}{go func(document string){<-start;results<-s.EnsureRecordPage(ctx,EnsureRecordPageRequest{Ref:Ref{ID:c,Revision:2},RecordID:r,RecordRevision:1,DocumentID:document})}(strings.Repeat(char,32))}
 close(start);must(t,<-results);must(t,<-results)
 var count int;must(t,s.QueryRowContext(ctx,"SELECT count(*) FROM record_pages WHERE record_id=?",r).Scan(&count));if count!=1{t.Fatal("multiple record pages")}
 must(t,s.QueryRowContext(ctx,"SELECT count(*) FROM documents").Scan(&count));if count!=1{t.Fatal("orphan document after concurrent ensure")}
 must(t,s.QueryRowContext(ctx,"SELECT revision FROM collections WHERE id=?",c).Scan(&count));if count!=3{t.Fatal("idempotent ensure churned collection revision")}
}

func TestConcurrentRecordAndBodyTitleEdits(t *testing.T) {
	ctx := t.Context()
	store, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer store.Close()
	collection, record, document := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	must(t, store.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: collection}, Title: "Projects"}))
	must(t, store.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: collection, Revision: 1}, RecordID: record, Title: "Original"}))
	must(t, store.EnsureRecordPage(ctx, EnsureRecordPageRequest{Ref: Ref{ID: collection, Revision: 2},
		RecordID: record, RecordRevision: 1, DocumentID: document}))
	original, err := store.Get(ctx, document)
	must(t, err)
	start := make(chan struct{})
	results := make(chan error, 2)
	go func() {
		<-start
		results <- store.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: collection, Revision: 3},
			RecordID: record, RecordRevision: 1, Title: "Row edit"})
	}()
	go func() {
		<-start
		results <- store.Save(ctx, SaveRequest{Ref: original.Ref, Title: "Page edit", Content: original.Content})
	}()
	close(start)
	first, second := <-results, <-results
	if (first == nil) == (second == nil) {
		t.Fatalf("expected exactly one title edit to commit: %v, %v", first, second)
	}
	row, err := store.RecordMetadata(ctx, record)
	must(t, err)
	body, err := store.Get(ctx, document)
	must(t, err)
	if row.Revision != 2 || row.CollectionRevision != 4 || body.Revision != 2 ||
		row.Title != body.Title || (row.Title != "Row edit" && row.Title != "Page edit") {
		t.Fatalf("record and page diverged after concurrent edits: %+v %+v", row, body.Summary)
	}
}
