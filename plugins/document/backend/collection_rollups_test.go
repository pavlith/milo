package backend

import (
    "encoding/json"
    "math"
    "strings"
    "testing"

    "github.com/pavlith/milo/sdk/go/local"
)

func TestRollupLifecycle(t *testing.T) {
    ctx:=t.Context()
    dir:=t.TempDir()
    db,err:=local.OpenSQLite(ctx,dir,"documents.sqlite",[]string{schema,blockSchema,collectionSchema,recordSchema,collectionViewSchema,collectionLinkSchema})
    must(t,err)
    must(t,db.Close())
    s,err:=Open(ctx,dir)
    must(t,err)
    defer func(){ _=s.Close() }()
    id:=func(c string)string{return strings.Repeat(c,32)}
    src,dst:=Ref{ID:id("a")},Ref{ID:id("b")}
    must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:src,Title:"Projects"}))
    must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:dst,Title:"Tasks"}))
    src.Revision=1;dst.Revision=1
    hours,done,relation:=id("c"),id("d"),id("e")
    // Property kind and stable identity are checked within the write transaction.
    must(t,s.SaveProperty(ctx,PropertySaveRequest{Ref:dst,PropertyID:hours,Name:"Hours",Kind:"number",Create:true}))
    dst.Revision++
    must(t,s.SaveProperty(ctx,PropertySaveRequest{Ref:dst,PropertyID:done,Name:"Done",Kind:"checkbox",Create:true}))
    dst.Revision++
    row,empty:=id("1"),id("2")
    for _,r:=range []string{row,empty}{
        must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:src,RecordID:r,Title:r}))
        src.Revision++
    }
    a,b,c:=id("3"),id("4"),id("5")
    for i,r:=range []string{a,b,c}{
        patch:=[]CellChange{}
        if i<2 {
            patch=append(patch,CellChange{PropertyID:hours,Value:json.RawMessage([]string{"0","6"}[i])})
            patch=append(patch,CellChange{PropertyID:done,Value:json.RawMessage([]string{"false","true"}[i])})
        }
        must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:dst,RecordID:r,Title:r,Changes:patch}))
        dst.Revision++
    }
    must(t,s.SaveRelation(ctx,RelationSaveRequest{Ref:src,RelationID:relation,Name:"Tasks",TargetCollectionID:dst.ID,Cardinality:"many"}))
    src.Revision++
    must(t,s.SaveRelationLinks(ctx,RelationLinksWrite{RelationLinksRequest:RelationLinksRequest{Ref:src,RelationID:relation,RecordID:row},RecordRevision:1,TargetIDs:[]string{a,b,c}}))
    src.Revision++
    ops:=[]string{"count","sum","avg","min","max","count_true","percent_true","count_unique"}
    ids:=[]string{"6","7","8","9","0","f","a","b"}
    defs:=[]CollectionRollup{}
    for i,op:=range ops {
        property:=hours
        if op=="count" {property=""}
        if op=="count_true"||op=="percent_true" {property=done}
        def:=CollectionRollup{Ref:Ref{ID:id(ids[i])},Name:op,RelationID:relation,PropertyID:property,Operation:op}
        must(t,s.SaveRollup(ctx,RollupSaveRequest{Ref:src,Rollup:def}))
        src.Revision++
        def.Revision=1
        defs=append(defs,def)
    }
    read:=func()RollupPage{
        t.Helper()
        p,err:=s.ReadRollups(ctx,RelationCountRequest{Ref:src,RecordIDs:[]string{row,empty}})
        must(t,err)
        return p
    }
    value:=func(p RollupPage,record,rollup string)*float64{
        t.Helper()
        for _,v:=range p.Values {if v.RecordID==record&&v.RollupID==rollup{return v.Value}}
        t.Fatalf("missing value %s %s",record,rollup)
        return nil
    }
    check:=func(p RollupPage,record,rollup string,want float64){
        t.Helper()
        got:=value(p,record,rollup)
        if got==nil||math.Abs(*got-want)>1e-8{t.Fatalf("value %s: %v want %v",rollup,got,want)}
    }
    page:=read()
    if len(page.Definitions)!=8||len(page.Values)!=16{t.Fatalf("page %+v",page)}
    for i,want:=range []float64{3,6,3,0,6,1,100.0/3,2}{check(page,row,defs[i].ID,want)}
    for _,i:=range []int{0,1,5,7}{check(page,empty,defs[i].ID,0)}
    for _,i:=range []int{2,3,4,6}{if value(page,empty,defs[i].ID)!=nil{t.Fatal("empty aggregate not null")}}
    invalid:=defs[1];invalid.PropertyID=done
    if err:=s.SaveRollup(ctx,RollupSaveRequest{Ref:src,Rollup:invalid});err==nil{t.Fatal("numeric rollup on checkbox accepted")}
    stale:=defs[1];stale.Revision=0
    if err:=s.SaveRollup(ctx,RollupSaveRequest{Ref:src,Rollup:stale});err==nil{t.Fatal("existing ID reused")}
    if _,err:=s.ReadRollups(ctx,RelationCountRequest{Ref:src,RecordIDs:[]string{a}});err==nil{t.Fatal("foreign record accepted")}
    // Target edits are reflected by a fresh read without a source write.
    must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:dst,RecordID:b,RecordRevision:1,Title:b,Changes:[]CellChange{{PropertyID:hours,Value:json.RawMessage("10")}}}))
    dst.Revision++
    check(read(),row,defs[1].ID,10)
    must(t,s.Close())
    s,err=Open(ctx,dir);must(t,err)
    check(read(),row,defs[1].ID,10)
    must(t,s.DeleteProperty(ctx,PropertyDeleteRequest{Ref:dst,PropertyID:hours}))
    dst.Revision++
    page=read()
    for _,def:=range page.Definitions{
        if def.PropertyID==hours&&def.Valid{t.Fatal("deleted dependency reported valid")}
    }
    check(page,row,defs[0].ID,3)
    // Repair a broken definition explicitly.
    repair:=defs[1];repair.Operation="count";repair.PropertyID=""
    must(t,s.SaveRollup(ctx,RollupSaveRequest{Ref:src,Rollup:repair}))
    src.Revision++
    check(read(),row,repair.ID,3)
    must(t,s.DeleteRollup(ctx,RollupDeleteRequest{Ref:src,RollupID:repair.ID,RollupRevision:2}))
    src.Revision++
    repair.Revision=0
    if err:=s.SaveRollup(ctx,RollupSaveRequest{Ref:src,Rollup:repair});err==nil{t.Fatal("tombstone reused")}
    must(t,s.DeleteRelation(ctx,RelationDeleteRequest{Ref:src,RelationID:relation,RelationRevision:1}))
    src.Revision++
    page=read()
    if len(page.Values)!=0{t.Fatal("broken relation returned computed value")}
    for _,def:=range page.Definitions{if def.Valid{t.Fatal("deleted relation valid")}}
}
