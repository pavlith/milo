package backend

import (
    "strings"
    "testing"

    "github.com/pavlith/milo/sdk/go/local"
)

func TestCollectionLinkLifecycle(t *testing.T) {
    ctx:=t.Context()
    dir:=t.TempDir()
    db,err:=local.OpenSQLite(ctx,dir,"documents.sqlite",[]string{schema,blockSchema,collectionSchema,recordSchema,collectionViewSchema})
    must(t,err)
    source,target,foreign:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32)
    for _,id:=range []string{source,target,foreign} {
        _,err=db.ExecContext(ctx,"INSERT INTO collections(id,title,title_key,revision,created,updated) VALUES(?,?,?,1,1,1)",id,id,id)
        must(t,err)
    }
    must(t,db.Close())
    s,err:=Open(ctx,dir)
    must(t,err)
    src,dst,other:=Ref{ID:source,Revision:1},Ref{ID:target,Revision:1},Ref{ID:foreign,Revision:1}
    row,a,b,c:=strings.Repeat("1",32),strings.Repeat("2",32),strings.Repeat("3",32),strings.Repeat("4",32)
    add:=func(ref *Ref,id string) {
        t.Helper()
        must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:*ref,RecordID:id,Title:id}))
        ref.Revision++
    }
    add(&src,row)
    add(&dst,a)
    add(&dst,b)
    add(&other,c)
    rel,one:=strings.Repeat("d",32),strings.Repeat("e",32)
    req:=RelationSaveRequest{Ref:src,RelationID:rel,Name:"Tasks",TargetCollectionID:target,Cardinality:"many"}
    must(t,s.SaveRelation(ctx,req))
    src.Revision++
    req.Ref=src
    req.RelationID=one
    req.Name="Primary task"
    req.Cardinality="one"
    must(t,s.SaveRelation(ctx,req))
    src.Revision++
    read:=RelationLinksRequest{Ref:src,RelationID:rel,RecordID:row}
    write:=RelationLinksWrite{RelationLinksRequest:read,RecordRevision:1,TargetIDs:[]string{a,b}}
    must(t,s.SaveRelationLinks(ctx,write))
    src.Revision++
    if err:=s.SaveRelationLinks(ctx,write);err==nil { t.Fatal("stale collection accepted") }
    write.Ref=src
    if err:=s.SaveRelationLinks(ctx,write);err==nil { t.Fatal("stale record accepted") }
    write.RecordRevision=2
    for _,ids:=range [][]string{nil,{a,a},{a,c},{row}} {
        write.TargetIDs=ids
        if err:=s.SaveRelationLinks(ctx,write);err==nil { t.Fatalf("invalid targets accepted: %v",ids) }
    }
    write.RelationID=one
    write.TargetIDs=[]string{a,b}
    if err:=s.SaveRelationLinks(ctx,write);err==nil { t.Fatal("one relation accepted multiple targets") }
    write.RelationID=rel
    read.Ref=src
    got,err:=s.ReadRelationLinks(ctx,read)
    must(t,err)
    if len(got)!=2 || got[0]!=a || got[1]!=b { t.Fatalf("links: %v",got) }
    must(t,s.Close())
    s,err=Open(ctx,dir)
    must(t,err)
    defer s.Close()
    defs,err:=s.ListRelations(ctx,src)
    must(t,err)
    if len(defs)!=2 { t.Fatalf("definitions: %+v",defs) }
    got,err=s.ReadRelationLinks(ctx,read)
    must(t,err)
    if len(got)!=2 { t.Fatal("links lost after restart") }
    must(t,s.DeleteRecord(ctx,RecordDeleteRequest{Ref:dst,RecordID:a,RecordRevision:1}))
    dst.Revision++
    if _,err=s.ReadRelationLinks(ctx,read);err==nil { t.Fatal("incoming deletion did not invalidate source revision") }
    src.Revision++
    read.Ref=src
    got,err=s.ReadRelationLinks(ctx,read)
    must(t,err)
    if len(got)!=1 || got[0]!=b { t.Fatalf("target deletion: %v",got) }
    metadata,err:=s.RecordMetadata(ctx,row)
    must(t,err)
    if metadata==nil || metadata.Revision!=3 { t.Fatalf("source record revision: %+v",metadata) }
    write.Ref=src
    write.RecordRevision=3
    write.TargetIDs=[]string{a}
    if err:=s.SaveRelationLinks(ctx,write);err==nil { t.Fatal("deleted target accepted") }
    write.TargetIDs=[]string{}
    must(t,s.SaveRelationLinks(ctx,write))
    src.Revision++
    read.Ref=src
    got,err=s.ReadRelationLinks(ctx,read)
    must(t,err)
    if len(got)!=0 { t.Fatal("clear did not clear links") }
    must(t,s.DeleteRelation(ctx,RelationDeleteRequest{Ref:src,RelationID:one,RelationRevision:1}))
    src.Revision++
    req.Ref=src
    if err:=s.SaveRelation(ctx,req);err==nil { t.Fatal("deleted relation identity reused") }
    must(t,s.DeleteCollection(ctx,dst))
    src.Revision++
    defs,err=s.ListRelations(ctx,src)
    must(t,err)
    if len(defs)!=0 { t.Fatal("target collection deletion left active relations") }
    metadata,err=s.RecordMetadata(ctx,row)
    must(t,err)
    if metadata==nil { t.Fatal("target collection deletion cascaded to source record") }
}
