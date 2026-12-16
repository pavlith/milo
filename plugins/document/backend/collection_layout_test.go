package backend

import (
    "strings"
    "testing"
)

func TestCollectionViewLayoutCompatibility(t *testing.T) {
    ctx:=t.Context()
    s,err:=Open(ctx,t.TempDir())
    must(t,err)
    defer s.Close()
    id,viewID:=strings.Repeat("a",32),strings.Repeat("b",32)
    must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:id},Title:"Layouts"}))
    ref:=Ref{ID:id,Revision:1}
    // Simulate a saved version-1 view from before the layout field existed.
    _,err=s.ExecContext(ctx,"INSERT INTO collection_views(id,collection_id,title,title_key,revision,created,updated,config) VALUES(?,?,?,?,1,1,1,?)",viewID,id,"Old","old",`{"version":1,"query":{"sort":[],"group":""},"columns":[],"hidden":[]}`)
    must(t,err)
    req:=ViewReadRequest{Ref:ref,ViewID:viewID}
    got,err:=s.GetView(ctx,req)
    must(t,err)
    if got==nil || !got.Valid || got.Config.Layout!="table" { t.Fatalf("legacy layout: %+v",got) }
    for i,layout:=range []string{"table","board","list","grid"} {
        change:=ViewSaveRequest{ViewReadRequest:req,ViewRevision:i+1,Title:"Old",Config:CollectionViewConfig{Version:1,Layout:layout}}
        must(t,s.SaveView(ctx,change))
        req.Revision++
        got,err=s.GetView(ctx,req)
        must(t,err)
        if got==nil || !got.Valid || got.Config.Layout!=layout { t.Fatalf("layout %s: %+v",layout,got) }
    }
    if err:=s.SaveView(ctx,ViewSaveRequest{ViewReadRequest:req,ViewRevision:5,Title:"Old",Config:CollectionViewConfig{Version:1,Layout:"calendar"}});err==nil {
        t.Fatal("unknown layout accepted")
    }
    got,err=s.GetView(ctx,req)
    must(t,err)
    if got==nil || got.Config.Layout!="grid" || got.Revision!=5 { t.Fatal("invalid layout changed stored view") }
}
