package backend

import (
    "encoding/json"
    "fmt"
    "strings"
    "testing"
)

func TestRecordViewQuery(t *testing.T) {
    ctx := t.Context()
    s, err := Open(ctx,t.TempDir())
    must(t,err)
    defer s.Close()
    id, score, done := strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32)
    ref := Ref{ID:id}
    must(t,s.SaveCollection(ctx,CollectionSaveRequest{Ref:ref,Title:"View"}))
    ref.Revision=1
    must(t,s.SaveProperty(ctx,PropertySaveRequest{Ref:ref,PropertyID:score,Name:"Score",Kind:"number",Create:true}))
    ref.Revision++
    must(t,s.SaveProperty(ctx,PropertySaveRequest{Ref:ref,PropertyID:done,Name:"Done",Kind:"checkbox",Create:true}))
    ref.Revision++
    // Reverse title ordering relative to score and span multiple record pages.
    for i:=0;i<30;i++ {
        changes:=[]CellChange{{PropertyID:score,Value:json.RawMessage(fmt.Sprint(i))}}
        if i%2==0 { changes=append(changes,CellChange{PropertyID:done,Value:json.RawMessage("false")}) }
        must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:ref,RecordID:fmt.Sprintf("%032x",i+1),Title:fmt.Sprintf("Row %02d",30-i),Changes:changes}))
        ref.Revision++
    }
    missing:=strings.Repeat("d",32)
    must(t,s.SaveRecord(ctx,RecordSaveRequest{Ref:ref,RecordID:missing,Title:"Missing"}))
    ref.Revision++
    req:=RecordViewRequest{Ref:ref,View:RecordViewSpec{Sort:[]ViewSort{{Field:score,Direction:"descending"}}}}
    page,err:=s.ListRecordView(ctx,req)
    must(t,err)
    if len(page.Items)!=24 || page.Items[0].ID!=fmt.Sprintf("%032x",30) || page.Next=="" { t.Fatalf("first page: %+v",page) }
    req.After=page.Next
    page,err=s.ListRecordView(ctx,req)
    must(t,err)
    if len(page.Items)!=7 || page.Items[6].ID!=missing || page.Next!="" { t.Fatalf("second page: %+v",page) }
    req.View.Sort[0].Direction="ascending"
    if _,err=s.ListRecordView(ctx,req);err==nil { t.Fatal("cursor reused across views") }
    req.After=""
    req.View=RecordViewSpec{Filter:&ViewFilter{Field:done,Operator:"eq",Value:json.RawMessage("false")},Sort:[]ViewSort{{Field:score,Direction:"ascending"}}}
    page,err=s.ListRecordView(ctx,req)
    must(t,err)
    if len(page.Items)!=15 || page.Items[0].ID!=fmt.Sprintf("%032x",1) { t.Fatalf("false filter: %+v",page) }
    req.View.Filter=&ViewFilter{Field:score,Operator:"eq",Value:json.RawMessage("0")}
    page,err=s.ListRecordView(ctx,req)
    must(t,err)
    if len(page.Items)!=1 || page.Items[0].ID!=fmt.Sprintf("%032x",1) { t.Fatalf("zero filter: %+v",page) }
    req.View.Filter=&ViewFilter{Field:score,Operator:"empty"}
    page,err=s.ListRecordView(ctx,req)
    must(t,err)
    if len(page.Items)!=1 || page.Items[0].ID!=missing { t.Fatalf("empty filter: %+v",page) }
    req.View=RecordViewSpec{Group:done,Sort:[]ViewSort{{Field:score,Direction:"descending"}}}
    page,err=s.ListRecordView(ctx,req)
    must(t,err)
    if len(page.Items)!=24 || page.Items[0].ID!=fmt.Sprintf("%032x",29) || page.Items[14].ID!=fmt.Sprintf("%032x",1) || page.Items[15].ID!=fmt.Sprintf("%032x",30) { t.Fatalf("group ordering: %+v",page) }
    req.View.Filter=&ViewFilter{Field:done,Operator:"eq",Value:json.RawMessage("0")}
    if _,err=s.ListRecordView(ctx,req);err==nil { t.Fatal("invalid boolean accepted") }
    req.View.Filter=nil
    req.View.Group="foreign"
    if _,err=s.ListRecordView(ctx,req);err==nil { t.Fatal("unknown field accepted") }
    req.View.Group=""
    req.Revision--
    if _,err=s.ListRecordView(ctx,req);err==nil { t.Fatal("stale revision accepted") }
}
