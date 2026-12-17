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
	s, err := Open(ctx, dir)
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
	ref:=protocol.ResourceRef{Owner:ID,Type:"record",ID:record}
	relations,revision,err:=s.relationSnapshot(ctx,ref,64);must(t,err)
	if revision!="3"||len(relations.Edges)!=1||relations.Edges[0].Target.ID!=document||relations.Edges[0].Kind!="contains" { t.Fatalf("relations: %+v %s",relations,revision) }
	must(t,s.Save(ctx,SaveRequest{Ref:Ref{ID:document,Revision:1},Title:"Renamed from page",Content:json.RawMessage(empty)}))
	row,err:=s.RecordMetadata(ctx,record);must(t,err)
	if row.Title!="Renamed from page"||row.Revision!=2||row.CollectionRevision!=4 { t.Fatalf("row: %+v",row) }
	must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:collection,Revision:4},RecordID:record,RecordRevision:2,Title:"Renamed from row"}))
	got,err=s.RecordPageDocument(ctx,documentID{ID:record});must(t,err)
	if got.Title!="Renamed from row"||got.Revision!=3 { t.Fatalf("page: %+v",got) }
	if s.Delete(ctx,Ref{ID:document,Revision:3})==nil { t.Fatal("independent deletion accepted") }
	must(t,s.Close())
	s,err=Open(ctx,dir);must(t,err);defer s.Close()
	must(t,s.DeleteRecord(ctx,RecordDeleteRequest{Ref:Ref{ID:collection,Revision:5},RecordID:record,RecordRevision:3}))
	got,err=s.RecordPageDocument(ctx,documentID{ID:record});must(t,err)
	if got!=nil { t.Fatal("deleted record retains live body") }
	body,err:=s.Get(ctx,document);must(t,err)
	if body!=nil { t.Fatal("orphaned body") }
	var active int
	must(t,s.QueryRowContext(ctx,"SELECT count(*) FROM document_blocks WHERE document_id=? AND active=1",document).Scan(&active))
	if active!=0 { t.Fatal("orphaned live blocks") }
}
