package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestRecordLifecycle(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := openTest(t,ctx,dir)
	must(t, err)
	id, row, property, reference, block, doc := strings.Repeat("a",32), strings.Repeat("b",32), strings.Repeat("c",32), strings.Repeat("d",32), strings.Repeat("e",32), strings.Repeat("f",32)
	must(t, s.Save(ctx, SaveRequest{Ref:Ref{ID:doc}, Title:"Document", Content:json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"`+block+`"}}]}}`)}))
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref:Ref{ID:id},Title:"Collection"}))
	must(t, s.SaveProperty(ctx, PropertySaveRequest{Ref:Ref{ID:id,Revision:1},PropertyID:property,Name:"Score",Kind:"number",Create:true}))
	must(t, s.SaveProperty(ctx, PropertySaveRequest{Ref:Ref{ID:id,Revision:2},PropertyID:reference,Name:"Link",Kind:"reference",Create:true}))
	req := RecordSaveRequest{Ref:Ref{ID:id,Revision:3},RecordID:row,Title:"Row",BlockID:block,Changes:[]CellChange{
		{PropertyID:property,Value:json.RawMessage("0")},
		{PropertyID:reference,Value:json.RawMessage(`"milo://pavlith.task/task/abc"`)},
	}}
	must(t, s.SaveRecord(ctx, req))
	check := func(collectionRevision, recordRevision, cells int) {
		t.Helper()
		got, err := s.RecordMetadata(ctx,row)
		must(t,err)
		if got == nil || got.Revision != recordRevision || got.CollectionRevision != collectionRevision || got.BlockID != block {
			t.Fatalf("record: %+v",got)
		}
		page, err := s.ReadCells(ctx, CellReadRequest{Ref:Ref{ID:id,Revision:collectionRevision},RecordID:row})
		must(t,err)
		if len(page.Items)!=cells { t.Fatalf("cells: %+v",page) }
	}
	check(4,1,2)
	if err := s.SaveRecord(ctx,req); err == nil { t.Fatal("stale collection revision accepted") }
	req.Revision,req.RecordRevision = 4,1
	req.Changes = []CellChange{{PropertyID:property,Value:json.RawMessage("null")},{PropertyID:reference,Value:json.RawMessage("false")}}
	if err := s.SaveRecord(ctx,req); err == nil { t.Fatal("invalid patch accepted") }
	check(4,1,2)
	req.Changes = req.Changes[:1]
	must(t,s.SaveRecord(ctx,req))
	check(5,2,1)
	// Duplicate live binding in the same collection must roll back.
	duplicate := RecordSaveRequest{Ref:Ref{ID:id,Revision:5},RecordID:strings.Repeat("1",32),Title:"Duplicate",BlockID:block}
	if err := s.SaveRecord(ctx,duplicate); err == nil { t.Fatal("duplicate binding accepted") }
	check(5,2,1)
	// Foreign schema and row cannot be edited through another collection.
	other := strings.Repeat("2",32)
	must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:other},Title:"Other"}))
	foreign := req
	foreign.Ref = Ref{ID:other,Revision:1}
	foreign.RecordRevision = 2
	foreign.Changes = nil
	if err := s.SaveRecord(ctx,foreign); err == nil { t.Fatal("foreign row accepted") }
	col,err := s.Collection(ctx,other)
	must(t,err)
	if col.Revision != 1 { t.Fatal("foreign collection modified") }
	page,err := s.ListRecords(ctx,RecordListRequest{Ref:Ref{ID:id,Revision:5},Search:"ROW"})
	must(t,err)
	if len(page.Items)!=1 || page.Items[0].ID!=row { t.Fatalf("list: %+v",page) }
	must(t,s.Close())
	s,err=openTest(t,ctx,dir)
	must(t,err)
	defer s.Close()
	check(5,2,1)
	source := protocol.ResourceRef{Owner:ID,Type:"record",ID:row}
	snapshot,revision,err := s.relationSnapshot(ctx,source,64)
	must(t,err)
	if revision!="5:p3" || len(snapshot.Edges)!=2 || snapshot.Edges[0].Kind!="bound-to" || snapshot.Edges[1].Target.Owner!="pavlith.task" {
		t.Fatalf("record relations: %+v %s",snapshot,revision)
	}
	snapshot,revision,err=s.relationSnapshot(ctx,protocol.ResourceRef{Owner:ID,Type:"collection",ID:id},64)
	must(t,err)
	if revision!="5" || len(snapshot.Edges)!=1 || snapshot.Edges[0].Target!=source { t.Fatalf("containment: %+v",snapshot) }
	must(t,s.Delete(ctx,Ref{ID:doc,Revision:1}))
	check(5,2,1)
	req.Revision,req.RecordRevision,req.Title,req.Changes=5,2,"Renamed",nil
	must(t,s.SaveRecord(ctx,req))
	check(6,3,1)
	must(t,s.DeleteProperty(ctx,PropertyDeleteRequest{Ref:Ref{ID:id,Revision:6},PropertyID:reference}))
	check(7,3,0)
	snapshot,revision,err=s.relationSnapshot(ctx,source,64)
	must(t,err)
	if revision!="7:p3" || len(snapshot.Edges)!=1 { t.Fatalf("schema removal: %+v",snapshot) }
	if _,err:=s.ReadCells(ctx,CellReadRequest{Ref:Ref{ID:id,Revision:6},RecordID:row});err==nil { t.Fatal("stale cell page accepted") }
	must(t,s.DeleteRecord(ctx,RecordDeleteRequest{Ref:Ref{ID:id,Revision:7},RecordID:row,RecordRevision:3}))
	got,err:=s.RecordMetadata(ctx,row)
	must(t,err)
	if got!=nil { t.Fatal("deleted row visible") }
	req.Revision,req.RecordRevision,req.BlockID=8,0,""
	if err:=s.SaveRecord(ctx,req);err==nil { t.Fatal("tombstone reused") }
	must(t,s.DeleteCollection(ctx,Ref{ID:id,Revision:8}))
	if _,_,err:=s.relationSnapshot(ctx,source,64);err==nil { t.Fatal("deleted record resolved") }
}

func TestRecordMutationCanPreserveBinding(t *testing.T){
 ctx:=t.Context();s,err:=openTest(t,ctx,t.TempDir());must(t,err);defer s.Close()
 c,r,d,b:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32)
 must(t,s.Save(ctx,SaveRequest{Ref:Ref{ID:d},Title:"External page",Content:json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"`+b+`"}}]}}`)}))
 must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:c},Title:"Collection"}))
 must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:c,Revision:1},RecordID:r,Title:"Record",BlockID:b}))
 must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:c,Revision:2},RecordID:r,RecordRevision:1,Title:"Updated",PreserveBinding:true}))
 row,err:=s.RecordMetadata(ctx,r);must(t,err);if row.BlockID!=b||row.Title!="Updated"{t.Fatal("binding lost")}
 if s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:c,Revision:3},RecordID:r,RecordRevision:2,Title:"Ambiguous",BlockID:b,PreserveBinding:true})==nil{t.Fatal("ambiguous binding request accepted")}
}
