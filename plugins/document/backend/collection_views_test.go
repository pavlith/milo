package backend

import (
    "encoding/json"
    "strings"
    "testing"

    "github.com/pavlith/milo/sdk/go/local"
)

func TestSavedViewLifecycle(t *testing.T) {
    ctx:=t.Context()
    dir:=t.TempDir()
    // Upgrade an existing schema-4 database, not just a fresh database.
    db,err:=local.OpenSQLite(ctx,dir,"documents.sqlite",[]string{schema,blockSchema,collectionSchema,recordSchema})
    must(t,err)
    id,property,viewID,other:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32)
    _,err=db.ExecContext(ctx,"INSERT INTO collections(id,title,title_key,revision,created,updated) VALUES(?,?,?,1,1,1)",id,"Projects","projects")
    must(t,err)
    must(t,db.Close())
    s,err:=Open(ctx,dir)
    must(t,err)
    ref:=Ref{ID:id,Revision:1}
    must(t,s.SaveProperty(ctx,PropertySaveRequest{Ref:ref,PropertyID:property,Name:"Done",Kind:"checkbox",Create:true}))
    ref.Revision++
    cfg:=CollectionViewConfig{Version:1,Query:RecordViewSpec{Filter:&ViewFilter{Field:property,Operator:"eq",Value:json.RawMessage("false")},Sort:[]ViewSort{{Field:"title",Direction:"ascending"}},Group:property},Columns:[]string{property},Hidden:[]string{property}}
    req:=ViewSaveRequest{ViewReadRequest:ViewReadRequest{Ref:ref,ViewID:viewID},Title:"Active",Config:cfg}
    must(t,s.SaveView(ctx,req))
    ref.Revision++
    if err:=s.SaveView(ctx,req);err==nil { t.Fatal("stale collection revision accepted") }
    req.Ref=ref
    req.ViewRevision=2
    if err:=s.SaveView(ctx,req);err==nil { t.Fatal("stale view revision accepted") }
    req.ViewRevision=1
    req.Config.Query.Filter.Value=json.RawMessage("0")
    if err:=s.SaveView(ctx,req);err==nil { t.Fatal("invalid checkbox filter accepted") }
    req.Config.Query.Filter.Value=json.RawMessage("false")
    req.Config.Hidden=[]string{"title"}
    if err:=s.SaveView(ctx,req);err==nil { t.Fatal("title hidden") }
    req.Config.Hidden=[]string{property}
    must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:other},Title:"Other"}))
    foreign:=req
    foreign.Ref=Ref{ID:other,Revision:1}
    foreign.Config=CollectionViewConfig{Version:1}
    if err:=s.SaveView(ctx,foreign);err==nil { t.Fatal("cross-collection update accepted") }
    got,err:=s.GetView(ctx,ViewReadRequest{Ref:foreign.Ref,ViewID:viewID})
    must(t,err)
    if got!=nil { t.Fatal("foreign view leaked") }
    must(t,s.Close())
    s,err=Open(ctx,dir)
    must(t,err)
    defer s.Close()
    items,err:=s.ListViews(ctx,ref)
    must(t,err)
    if len(items)!=1 || items[0].ID!=viewID || items[0].Revision!=1 { t.Fatalf("views: %+v",items) }
    got,err=s.GetView(ctx,ViewReadRequest{Ref:ref,ViewID:viewID})
    must(t,err)
    if got==nil || !got.Valid || got.Config.Query.Filter==nil || string(got.Config.Query.Filter.Value)!="false" || len(got.Config.Hidden)!=1 || got.Config.Hidden[0]!=property { t.Fatalf("view: %+v",got) }
    duplicate:=req
    duplicate.ViewID=strings.Repeat("e",32)
    duplicate.ViewRevision=0
    duplicate.Title="ACTIVE"
    if err:=s.SaveView(ctx,duplicate);err==nil { t.Fatal("duplicate view name accepted") }
    must(t,s.DeleteProperty(ctx,PropertyDeleteRequest{Ref:ref,PropertyID:property}))
    ref.Revision++
    got,err=s.GetView(ctx,ViewReadRequest{Ref:ref,ViewID:viewID})
    must(t,err)
    if got==nil || got.Valid || got.Config.Query.Filter.Field!=property { t.Fatal("deleted property silently broadened view") }
    req.Ref=ref
    req.Config=CollectionViewConfig{Version:1}
    req.Title="Repaired"
    must(t,s.SaveView(ctx,req))
    ref.Revision++
    got,err=s.GetView(ctx,ViewReadRequest{Ref:ref,ViewID:viewID})
    must(t,err)
    if got==nil || !got.Valid || got.Revision!=2 || got.Title!="Repaired" { t.Fatalf("repair: %+v",got) }
    must(t,s.DeleteView(ctx,ViewDeleteRequest{ViewReadRequest:ViewReadRequest{Ref:ref,ViewID:viewID},ViewRevision:2}))
    ref.Revision++
    req.Ref=ref
    req.ViewRevision=0
    if err:=s.SaveView(ctx,req);err==nil { t.Fatal("deleted view identity reused") }
    req.ViewID=strings.Repeat("f",32)
    must(t,s.SaveView(ctx,req))
    ref.Revision++
    must(t,s.DeleteCollection(ctx,ref))
    var deleted int
    var raw string
    must(t,s.QueryRowContext(ctx,"SELECT deleted,config FROM collection_views WHERE id=?",req.ViewID).Scan(&deleted,&raw))
    if deleted!=1 || raw!="{}" { t.Fatal("collection deletion retained active view data") }
}
