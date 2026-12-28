package backend

import (
    "strings"
    "testing"

    "github.com/pavlith/milo/sdk/go/protocol"
)

func TestRelationQueriesAndGraph(t *testing.T) {
    ctx:=t.Context()
    s,err:=openTest(t,ctx,t.TempDir())
    must(t,err)
    defer s.Close()
    source,target,relation,second:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32)
    row,linked:=strings.Repeat("1",32),strings.Repeat("2",32)
    for _,id:=range []string{source,target} {
        must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:id},Title:id}))
    }
    src,dst:=Ref{ID:source,Revision:1},Ref{ID:target,Revision:1}
    must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:src,RecordID:row,Title:"Source"}))
    src.Revision++
    must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:dst,RecordID:linked,Title:"Target"}))
    dst.Revision++
    for _,id:=range []string{relation,second} {
        must(t,s.SaveRelation(ctx,RelationSaveRequest{Ref:src,RelationID:id,Name:id,TargetCollectionID:target,Cardinality:"one"}))
        src.Revision++
    }
    for i,id:=range []string{relation,second} {
        must(t,s.SaveRelationLinks(ctx,RelationLinksWrite{RelationLinksRequest:RelationLinksRequest{Ref:src,RelationID:id,RecordID:row},RecordRevision:i+1,TargetIDs:[]string{linked}}))
        src.Revision++
    }
    counts,err:=s.RelationCounts(ctx,RelationCountRequest{Ref:src,RecordIDs:[]string{row}})
    must(t,err)
    if len(counts)!=2 || counts[0].RelationID!=relation || counts[0].Count!=1 { t.Fatalf("counts: %+v",counts) }
    if _,err:=s.RelationCounts(ctx,RelationCountRequest{Ref:src,RecordIDs:[]string{linked}});err==nil { t.Fatal("foreign row accepted") }
    back,err:=s.RecordBacklinks(ctx,BacklinkRequest{RecordID:linked})
    must(t,err)
    if len(back.Items)!=2 || back.Items[0].RecordID!=row || back.Items[0].RelationID!=relation { t.Fatalf("backlinks: %+v",back) }
    seed:=protocol.ResourceRef{Owner:ID,Type:"record",ID:row}
    snapshot,revision,err:=s.relationSnapshot(ctx,seed,protocol.MaxPagedResourceEdges)
    must(t,err)
    if revision!="6:p3" || len(snapshot.Edges)!=2 || snapshot.Edges[0].Kind!="relation-"+relation || snapshot.Edges[1].Kind!="relation-"+second || snapshot.Edges[0].Target.ID!=linked { t.Fatalf("graph: %+v %s",snapshot,revision) }
    must(t,s.SaveRelation(ctx,RelationSaveRequest{Ref:src,RelationID:relation,RelationRevision:1,Name:"Renamed",TargetCollectionID:target,Cardinality:"one"}))
    src.Revision++
    snapshot,_,err=s.relationSnapshot(ctx,seed,protocol.MaxPagedResourceEdges)
    must(t,err)
    if len(snapshot.Edges)!=2 || snapshot.Edges[0].Kind!="relation-"+relation { t.Fatal("rename changed edge identity") }
    must(t,s.DeleteRelation(ctx,RelationDeleteRequest{Ref:src,RelationID:second,RelationRevision:1}))
    src.Revision++
    back,err=s.RecordBacklinks(ctx,BacklinkRequest{RecordID:linked})
    must(t,err)
    if len(back.Items)!=1 || back.Items[0].RelationName!="Renamed" { t.Fatalf("reverse deletion: %+v",back) }
    must(t,s.DeleteRecord(ctx,RecordDeleteRequest{Ref:dst,RecordID:linked,RecordRevision:1}))
    if _,err:=s.RelationCounts(ctx,RelationCountRequest{Ref:src,RecordIDs:[]string{row}});err==nil { t.Fatal("stale source revision accepted") }
    snapshot,_,err=s.relationSnapshot(ctx,seed,protocol.MaxPagedResourceEdges)
    must(t,err)
    if len(snapshot.Edges)!=0 { t.Fatal("deleted target left graph edge") }
}
