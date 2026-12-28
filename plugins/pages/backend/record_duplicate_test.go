package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestDuplicateRecordCopiesCommittedContentAndLinks(t *testing.T){
	ctx:=t.Context()
	s,err:=openTest(t,ctx,t.TempDir());must(t,err);defer s.Close()
	collection,record,body,block,target,relation,property,copyID,copyBody,external:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32),strings.Repeat("e",32),strings.Repeat("f",32),strings.Repeat("1",32),strings.Repeat("2",32),strings.Repeat("3",32),strings.Repeat("4",32)
	must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:collection},Title:"Projects"}))
	must(t,s.SaveProperty(ctx,PropertySaveRequest{Ref:Ref{ID:collection,Revision:1},PropertyID:property,Name:"Reference",Kind:"reference",Create:true}))
	blockURI:=protocol.ResourceRef{Owner:ID,Type:"block",ID:block}.URI()
	externalURI:=protocol.ResourceRef{Owner:"pavlith.contact",Type:"contact",ID:external}.URI()
	refJSON,_:=json.Marshal(blockURI)
	must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:collection,Revision:2},RecordID:record,Title:"Original",Changes:[]CellChange{{PropertyID:property,Value:refJSON}}}))
	must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:collection,Revision:3},RecordID:target,Title:"Target"}))
	must(t,s.SaveRelation(ctx,RelationSaveRequest{Ref:Ref{ID:collection,Revision:4},RelationID:relation,Name:"Related",TargetCollectionID:collection,Cardinality:"many"}))
	must(t,s.SaveRelationLinks(ctx,RelationLinksWrite{RelationLinksRequest:RelationLinksRequest{Ref:Ref{ID:collection,Revision:5},RelationID:relation,RecordID:record},RecordRevision:1,TargetIDs:[]string{target}}))
	must(t,s.EnsureRecordPage(ctx,EnsureRecordPageRequest{Ref:Ref{ID:collection,Revision:6},RecordID:record,RecordRevision:2,DocumentID:body}))
	raw:=json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"`+block+`"},"content":[{"type":"resourceReference","attrs":{"uri":"`+blockURI+`","label":"Internal"}},{"type":"resourceReference","attrs":{"uri":"`+externalURI+`","label":"External"}}]}]}}`)
	must(t,s.Save(ctx,SaveRequest{Ref:Ref{ID:body,Revision:1},Title:"Original",Content:raw}))
	rollup:=strings.Repeat("5",32)
	must(t,s.SaveRelationLinks(ctx,RelationLinksWrite{RelationLinksRequest:RelationLinksRequest{Ref:Ref{ID:collection,Revision:7},RelationID:relation,RecordID:target},RecordRevision:1,TargetIDs:[]string{record}}))
	must(t,s.SaveRollup(ctx,RollupSaveRequest{Ref:Ref{ID:collection,Revision:8},Rollup:CollectionRollup{Ref:Ref{ID:rollup},Name:"Count",RelationID:relation,Operation:"count"}}))
	must(t,s.SetPageOptions(ctx,SetPageOptionsRequest{ID:body,PageOptions:PageOptions{Icon:"📄",Wide:true,Small:true,Locked:true,Favorite:true}}))
	req:=DuplicateRecordRequest{Ref:Ref{ID:collection,Revision:9},RecordID:record,RecordRevision:2,DocumentRevision:2,NewRecordID:copyID,NewDocumentID:copyBody,Title:"Original (copy)"}
	bad:=req;bad.NewDocumentID=body
	if s.DuplicateRecord(ctx,bad)==nil{t.Fatal("existing body ID reused")}
	meta,err:=s.RecordMetadata(ctx,record);must(t,err)
	if meta.CollectionRevision!=9{t.Fatal("failed copy bumped collection")}
	missing,err:=s.RecordMetadata(ctx,copyID);must(t,err)
	if missing!=nil{t.Fatal("partial record")}
	bad=req;bad.NewRecordID=target
	if s.DuplicateRecord(ctx,bad)==nil{t.Fatal("existing record ID reused")}
	orphan,err:=s.Get(ctx,copyBody);must(t,err)
	if orphan!=nil{t.Fatal("record conflict left an orphan body")}
	var orphanBlocks int
	must(t,s.QueryRowContext(ctx,"SELECT count(*) FROM document_blocks WHERE document_id=?",copyBody).Scan(&orphanBlocks))
	if orphanBlocks!=0{t.Fatal("record conflict left block reservations")}
	must(t,s.DuplicateRecord(ctx,req))
	if s.DuplicateRecord(ctx,req)==nil{t.Fatal("stale copy request accepted")}
	copied,err:=s.RecordMetadata(ctx,copyID);must(t,err)
	if copied==nil||copied.Title!=req.Title||copied.Revision!=1||copied.CollectionRevision!=10{t.Fatalf("copy: %+v",copied)}
	page,err:=s.RecordPageDocument(ctx,documentID{ID:copyID});must(t,err)
	if page==nil||page.ID!=copyBody||page.Revision!=1{t.Fatalf("body: %+v",page)}
	content,err:=s.Get(ctx,copyBody);must(t,err)
	var newBlock string
	must(t,s.QueryRowContext(ctx,"SELECT id FROM document_blocks WHERE document_id=? AND active=1",copyBody).Scan(&newBlock))
	newURI:=protocol.ResourceRef{Owner:ID,Type:"block",ID:newBlock}.URI()
	if newBlock==block||strings.Contains(string(content.Content),blockURI)||!strings.Contains(string(content.Content),newURI)||!strings.Contains(string(content.Content),externalURI){t.Fatalf("copied references: %s",content.Content)}
	cells,err:=s.ReadCells(ctx,CellReadRequest{Ref:Ref{ID:collection,Revision:10},RecordID:copyID});must(t,err)
	var uri string
	if len(cells.Items)!=1{t.Fatal("copy lost cells")}
	must(t,json.Unmarshal(cells.Items[0].Value,&uri))
	if uri!=newURI{t.Fatalf("cell reference %s",uri)}
	links,err:=s.ReadRelationLinks(ctx,RelationLinksRequest{Ref:Ref{ID:collection,Revision:10},RelationID:relation,RecordID:copyID});must(t,err)
	if len(links)!=1||links[0]!=target{t.Fatalf("links: %v",links)}
	pageContext,err:=s.PageContext(ctx,PageContextRequest{ID:copyBody});must(t,err)
	if !pageContext.Options.Wide||!pageContext.Options.Small||pageContext.Options.Icon!="📄"||pageContext.Options.Favorite||pageContext.Options.Locked{t.Fatalf("copied options: %+v",pageContext.Options)}
	incoming,err:=s.ReadRelationLinks(ctx,RelationLinksRequest{Ref:Ref{ID:collection,Revision:10},RelationID:relation,RecordID:target});must(t,err)
	if len(incoming)!=1||incoming[0]!=record{t.Fatalf("incoming relation was rewritten: %v",incoming)}
	aggregates,err:=s.ReadRollups(ctx,RelationCountRequest{Ref:Ref{ID:collection,Revision:10},RecordIDs:[]string{copyID}});must(t,err)
	if len(aggregates.Values)!=1||aggregates.Values[0].RollupID!=rollup||aggregates.Values[0].Value==nil||*aggregates.Values[0].Value!=1{t.Fatalf("copied rollup: %+v",aggregates)}
	original,err:=s.Get(ctx,body);must(t,err)
	if !strings.Contains(string(original.Content),blockURI)||original.Revision!=2{t.Fatal("source body modified")}
	if s.DuplicatePage(ctx,DuplicatePageRequest{Ref:Ref{ID:body,Revision:2},NewID:external,Title:"Orphan"})==nil{t.Fatal("record body independently duplicated")}
}

func TestDuplicateLazyRecordAndBodyCAS(t *testing.T){
	ctx:=t.Context()
	s,err:=openTest(t,ctx,t.TempDir());must(t,err);defer s.Close()
	collection,record,copyID,copyBody,body:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32),strings.Repeat("e",32)
	must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:collection},Title:"Collection"}))
	must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:Ref{ID:collection,Revision:1},RecordID:record,Title:"Source"}))
	req:=DuplicateRecordRequest{Ref:Ref{ID:collection,Revision:2},RecordID:record,RecordRevision:1,NewRecordID:copyID,NewDocumentID:copyBody,Title:"Copy"}
	must(t,s.DuplicateRecord(ctx,req))
	page,err:=s.RecordPageDocument(ctx,documentID{ID:copyID});must(t,err)
	if page!=nil{t.Fatal("lazy copy allocated body")}
	must(t,s.EnsureRecordPage(ctx,EnsureRecordPageRequest{Ref:Ref{ID:collection,Revision:3},RecordID:record,RecordRevision:1,DocumentID:body}))
	req.Revision=4;req.NewRecordID=strings.Repeat("f",32)
	if s.DuplicateRecord(ctx,req)==nil{t.Fatal("stale body revision accepted")}
	meta,err:=s.RecordMetadata(ctx,record);must(t,err)
	if meta.CollectionRevision!=4{t.Fatal("stale copy did not rollback")}
}
