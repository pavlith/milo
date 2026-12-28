package backend

import (
    "encoding/json"
    "fmt"
    "strings"
    "testing"

    "github.com/pavlith/milo/sdk/go/protocol"
)

func TestRecordViewQuery(t *testing.T) {
    ctx := t.Context()
    s, err := openTest(t,ctx,t.TempDir())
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

func TestSavedViewNavigationFiltersAndCrossesPages(t *testing.T) {
    ctx := t.Context()
    store, err := openTest(t,ctx,t.TempDir())
    must(t, err)
    defer store.Close()
    collection := Ref{ID: strings.Repeat("a", 32)}
    viewID := strings.Repeat("b", 32)
    must(t, store.SaveCollection(ctx, CollectionSaveRequest{Ref: collection, Title: "Projects"}))
    collection.Revision++
    for i := 1; i <= pageSize+2; i++ {
        must(t, store.SaveRecord(ctx, RecordSaveRequest{
            Ref: collection, RecordID: fmt.Sprintf("%032x", i), Title: fmt.Sprintf("Keep %02d", i),
        }))
        collection.Revision++
    }
    excluded := strings.Repeat("c", 32)
    must(t, store.SaveRecord(ctx, RecordSaveRequest{Ref: collection, RecordID: excluded, Title: "Hidden"}))
    collection.Revision++
    query := RecordViewSpec{
        Filter: &ViewFilter{Field: "title", Operator: "contains", Value: json.RawMessage(`"Keep"`)},
        Sort: []ViewSort{{Field: "title", Direction: "descending"}},
    }
    must(t, store.SaveView(ctx, ViewSaveRequest{
        ViewReadRequest: ViewReadRequest{Ref: collection, ViewID: viewID},
        Title: "Descending", Config: CollectionViewConfig{Version: 1, Layout: "grid", Query: query},
    }))
    collection.Revision++
    first, err := store.ListRecordView(ctx, RecordViewRequest{Ref: collection, View: query})
    must(t, err)
    second, err := store.ListRecordView(ctx, RecordViewRequest{Ref: collection, View: query, After: first.Next})
    must(t, err)
    selected := first.Items[len(first.Items)-1].ID
    nav, err := store.RecordNavigation(ctx, selected, viewID)
    must(t, err)
    if nav.ViewID != viewID || nav.Previous == nil || nav.Previous.ID != first.Items[len(first.Items)-2].ID ||
        nav.Next == nil || nav.Next.ID != second.Items[0].ID {
        t.Fatalf("view order at page boundary: %+v", nav)
    }
    nav, err = store.RecordNavigation(ctx, excluded, viewID)
    must(t, err)
    if nav.ViewID != viewID || nav.Previous != nil || nav.Next != nil {
        t.Fatalf("filtered out record has neighbors: %+v", nav)
    }
    args, err := json.Marshal(protocol.ResourceOpenRequest{
        ID: selected, Context: &protocol.ResourceRef{Owner: ID, Type: "view", ID: viewID},
    })
    must(t, err)
    opened, err := openReference("record")(store, ctx, args)
    must(t, err)
    if opened.Action.Args["anchor"] != "view:"+viewID || opened.Action.Args["resource"] != recordEditorResource(selected) {
        t.Fatalf("view handoff changed the canonical route: %+v", opened.Action)
    }
    body, err := store.RecordPageDocument(ctx, documentID{ID: selected})
    must(t, err)
    if body != nil {
        t.Fatal("navigation or reference resolution materialized a page")
    }
    must(t, store.DeleteView(ctx, ViewDeleteRequest{ViewReadRequest: ViewReadRequest{Ref: collection, ViewID: viewID}, ViewRevision: 1}))
    nav, err = store.RecordNavigation(ctx, selected, viewID)
    must(t, err)
    fallback, err := store.RecordNavigation(ctx, selected, "")
    must(t, err)
    if nav.ViewID != "" || nav.Previous == nil || nav.Next == nil || *nav.Previous != *fallback.Previous || *nav.Next != *fallback.Next {
        t.Fatalf("retired view did not restore default order: %+v", nav)
    }
}
