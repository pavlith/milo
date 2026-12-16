package backend

import (
    "encoding/json"
    "fmt"
    "strings"
    "testing"

    "github.com/pavlith/milo/sdk/go/local"
)

func TestEmbedLocationLifecycle(t *testing.T) {
    ctx:=t.Context()
    dir:=t.TempDir()
    s,err:=Open(ctx,dir)
    must(t,err)
    collection,other,view,doc,first,second:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32),strings.Repeat("e",32),strings.Repeat("f",32)
    must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:collection},Title:"Projects"}))
    must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:Ref{ID:other},Title:"Other"}))
    must(t,s.SaveView(ctx,ViewSaveRequest{ViewReadRequest:ViewReadRequest{Ref:Ref{ID:collection,Revision:1},ViewID:view},Title:"Active",Config:CollectionViewConfig{Version:1}}))
    embed:=func(block,target,view string) string { return fmt.Sprintf(`{"type":"collectionEmbed","attrs":{"blockId":%q,"collectionId":%q,"viewId":%s}}`,block,target,view) }
    body:=func(nodes ...string) json.RawMessage { return json.RawMessage(`{"version":1,"content":{"type":"doc","content":[`+strings.Join(nodes,",")+`]}}`) }
    original:=body(embed(first,collection,fmt.Sprintf("%q",view)),embed(second,collection,"null"))
    must(t,s.Save(ctx,SaveRequest{Ref:Ref{ID:doc},Title:"Document",Content:original}))
    read:=func(id string) []EmbedLocation {
        t.Helper()
        page,err:=s.CollectionEmbeds(ctx,CollectionEmbedRequest{CollectionID:id})
        must(t,err)
        return page.Items
    }
    got:=read(collection)
    if len(got)!=2 || got[0].BlockID!=first || got[0].ViewTitle!="Active" || got[1].ViewID!="" || got[1].Position!=1 { t.Fatalf("locations: %+v",got) }
    must(t,s.DeleteView(ctx,ViewDeleteRequest{ViewReadRequest:ViewReadRequest{Ref:Ref{ID:collection,Revision:2},ViewID:view},ViewRevision:1}))
    got=read(collection)
    if got[0].ViewID!=view || got[0].ViewTitle!="" { t.Fatalf("deleted view: %+v",got) }
    updated:=body(embed(first,other,fmt.Sprintf("%q",view)))
    if err:=s.Save(ctx,SaveRequest{Ref:Ref{ID:doc},Title:"Stale",Content:updated});err==nil { t.Fatal("stale write accepted") }
    if len(read(collection))!=2 { t.Fatal("stale save changed projection") }
    must(t,s.Save(ctx,SaveRequest{Ref:Ref{ID:doc,Revision:1},Title:"Renamed",Content:updated}))
    if len(read(collection))!=0 { t.Fatal("stale locations") }
    got=read(other)
    if len(got)!=1 || got[0].ViewTitle!="" || got[0].DocumentTitle!="Renamed" || got[0].DocumentRevision!=2 { t.Fatalf("retarget: %+v",got) }
    old,err:=s.CollectionEmbedLocation(ctx,CollectionEmbedLocationRequest{CollectionID:collection,BlockID:first})
    must(t,err)
    if old!=nil { t.Fatal("retargeted block still resolves") }
    current,err:=s.CollectionEmbedLocation(ctx,CollectionEmbedLocationRequest{CollectionID:other,BlockID:first})
    must(t,err)
    if current==nil || current.DocumentID!=doc { t.Fatalf("location: %+v",current) }
    must(t,s.Close())
    s,err=Open(ctx,dir)
    must(t,err)
    defer s.Close()
    if len(read(other))!=1 { t.Fatal("location lost on reopen") }
    must(t,s.Delete(ctx,Ref{ID:doc,Revision:2}))
    if len(read(other))!=0 { t.Fatal("deleted document still indexed") }
}

func TestEmbedLocationsPaginationAndMigration(t *testing.T) {
    ctx:=t.Context()
    dir:=t.TempDir()
    db,err:=local.OpenSQLite(ctx,dir,"documents.sqlite",[]string{schema,blockSchema,collectionSchema,recordSchema,collectionViewSchema,collectionLinkSchema,collectionRollupSchema,embeddedBlockSchema})
    must(t,err)
    collection,doc:=strings.Repeat("a",32),strings.Repeat("b",32)
    _,err=db.ExecContext(ctx,"INSERT INTO collections(id,title,title_key,revision,created,updated) VALUES(?,?,?,1,1,1)",collection,"Projects","projects")
    must(t,err)
    nodes:=[]string{}
    for i:=1;i<=pageSize+1;i++ {
        nodes=append(nodes,fmt.Sprintf(`{"type":"collectionEmbed","attrs":{"collectionId":%q,"blockId":"%032x"}}`,collection,i))
    }
    raw:=`{"version":1,"content":{"type":"doc","content":[`+strings.Join(nodes,",")+`]}}`
    _,err=db.ExecContext(ctx,"INSERT INTO documents(id,title,title_key,content,revision,created,updated,blocks_indexed) VALUES(?,?,?,?,7,1,2,1)",doc,"Old","old",raw)
    must(t,err)
    for i:=1;i<=pageSize+1;i++ {
        _,err=db.ExecContext(ctx,"INSERT INTO document_blocks(id,document_id,kind,position,active) VALUES(?,?,'collectionEmbed',?,1)",fmt.Sprintf("%032x",i),doc,i-1)
        must(t,err)
    }
    must(t,db.Close())
    s,err:=Open(ctx,dir)
    must(t,err)
    defer s.Close()
    stored,err:=s.Get(ctx,doc)
    must(t,err)
    if string(stored.Content)!=raw || stored.Revision!=7 || stored.Updated!=2 { t.Fatal("migration changed body") }
    page,err:=s.CollectionEmbeds(ctx,CollectionEmbedRequest{CollectionID:collection})
    must(t,err)
    if len(page.Items)!=pageSize || page.Next!=fmt.Sprintf("%032x",pageSize) { t.Fatalf("first page: %+v",page) }
    page,err=s.CollectionEmbeds(ctx,CollectionEmbedRequest{CollectionID:collection,After:page.Next})
    must(t,err)
    if len(page.Items)!=1 || page.Next!="" || page.Items[0].Position!=pageSize { t.Fatalf("last page: %+v",page) }
    if _,err:=s.CollectionEmbeds(ctx,CollectionEmbedRequest{CollectionID:collection,After:"bad"});err==nil { t.Fatal("invalid cursor accepted") }
}
