package backend

import (
    "encoding/json"
    "strings"
    "testing"
)
func TestPageExperienceAndRecovery(t *testing.T){
    ctx:=t.Context();dir:=t.TempDir();s,err:=openTest(t,ctx,dir);must(t,err)
    id,folder,copyID,token:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32)
    must(t,s.CreateTreeEntry(ctx,TreeCreateRequest{ID:folder,Kind:"folder",Title:"Folder"}))
    must(t,s.CreateTreeEntry(ctx,TreeCreateRequest{ID:id,Parent:folder,Kind:"page",Title:"Page"}))
    p,err:=s.PageContext(ctx,PageContextRequest{ID:id});must(t,err)
    if len(p.Path)!=2||p.Path[0].ID!=folder||p.Options.Revision!=0{t.Fatalf("context: %+v",p)}
    must(t,s.SetPageOptions(ctx,SetPageOptionsRequest{ID:id,PageOptions:PageOptions{Favorite:true,Wide:true,Locked:true,Icon:"📄"}}))
    if s.Save(ctx,SaveRequest{Ref:Ref{ID:id,Revision:1},Title:"Blocked",Content:json.RawMessage(empty)})==nil{t.Fatal("locked save accepted")}
    must(t,s.VisitPage(ctx,documentID{ID:id}))
    root,err:=s.ListTree(ctx,TreeListRequest{Parent:folder});must(t,err)
    if len(root.Items)!=1||root.Items[0].Icon!="📄"{t.Fatalf("tree icon: %+v",root)}
    for _,kind:=range []string{"recent"}{items,err:=s.PageShortcuts(ctx,ShortcutRequest{Kind:kind});must(t,err);if len(items)!=1||items[0].ID!=id{t.Fatal(items)}}
    must(t,s.DuplicatePage(ctx,DuplicatePageRequest{Ref:Ref{ID:id,Revision:1},NewID:copyID,Title:"Copy"}))
    a,err:=s.Get(ctx,id);must(t,err);b,err:=s.Get(ctx,copyID);must(t,err)
    if string(a.Content)==string(b.Content){t.Fatal("copied block IDs")}
    p,err=s.PageContext(ctx,PageContextRequest{ID:copyID});must(t,err)
    if p.Parent!=folder||!p.Options.Wide||p.Options.Locked||p.Options.Favorite{t.Fatalf("duplicate: %+v",p)}
    if !validRecoveryHeader(Ref{ID:id,Revision:1},"") || validRecoveryHeader(Ref{ID:id,Revision:1},"bad\nname") {t.Fatal("draft title policy")}
    h:=BeginWrite{Ref:Ref{ID:id,Revision:1},Transfer:token,Title:"Draft",Recovery:true}
    must(t,s.saveRecovery(ctx,h,json.RawMessage(empty)))
    if s.saveRecovery(ctx,h,json.RawMessage(empty))==nil{t.Fatal("unconditional draft overwrite")}
    must(t,s.Close());s,err=openTest(t,ctx,dir);must(t,err);defer s.Close()
    draft,err:=s.RecoveryHeader(ctx,documentID{ID:id});must(t,err);if draft==nil||draft.Title!="Draft"||draft.Token!=token{t.Fatalf("draft: %+v",draft)}
    _,err=s.ReadRecovery(ctx,RecoveryReadRequest{RecoveryRef:draft.RecoveryRef});must(t,err)
    newer:=strings.Repeat("e",32);h.Previous=token;h.Transfer=newer;must(t,s.saveRecovery(ctx,h,json.RawMessage(empty)))
    must(t,s.DiscardRecovery(ctx,draft.RecoveryRef))
    draft,err=s.RecoveryHeader(ctx,documentID{ID:id});must(t,err);if draft==nil||draft.Token!=newer{t.Fatal("stale discard removed newer draft")}
    must(t,s.DiscardRecovery(ctx,draft.RecoveryRef))
    draft,err=s.RecoveryHeader(ctx,documentID{ID:id});must(t,err);if draft!=nil{t.Fatal("draft not discarded")}
}

func TestPageParentCandidatesAndRecoveryTransport(t *testing.T){
    ctx:=t.Context();s,err:=openTest(t,ctx,t.TempDir());must(t,err);defer s.Close()
    id,child,folder,token:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32)
    must(t,s.CreateTreeEntry(ctx,TreeCreateRequest{ID:id,Kind:"page",Title:"Page"}))
    must(t,s.CreateTreeEntry(ctx,TreeCreateRequest{ID:child,Parent:id,Kind:"page",Title:"Child"}))
    must(t,s.CreateTreeEntry(ctx,TreeCreateRequest{ID:folder,Kind:"folder",Title:"Folder"}))
    candidates,err:=s.PageParents(ctx,PageParentRequest{ID:id});must(t,err)
    if len(candidates.Items)!=1||candidates.Items[0].ID!=folder{t.Fatalf("candidate list: %+v",candidates)}
    body:=[]byte(empty);req:=beginRequest(id,token,1,body);req.Recovery=true;req.Title=""
    writeAll(t,s,req,body)
    before,err:=s.RecoveryHeader(ctx,documentID{ID:id});must(t,err);if before!=nil{t.Fatal("partial recovery visible")}
    must(t,s.Commit(ctx,TransferID{Transfer:token}))
    checkpoint,err:=s.RecoveryHeader(ctx,documentID{ID:id});must(t,err)
    if checkpoint==nil||checkpoint.Title!=""||checkpoint.Token!=token||checkpoint.Size!=len(body){t.Fatalf("checkpoint: %+v",checkpoint)}
    original,err:=s.Get(ctx,id);must(t,err);if original.Title!="Page"||original.Revision!=1{t.Fatal("checkpoint changed saved page")}
    reply,err:=s.ReadRecovery(ctx,RecoveryReadRequest{RecoveryRef:checkpoint.RecoveryRef});must(t,err)
    if reply.Size!=len(body)||reply.Token!=token{t.Fatalf("recovery chunk: %+v",reply)}
    if _,err:=s.ReadRecovery(ctx,RecoveryReadRequest{RecoveryRef:RecoveryRef{ID:id,Token:child}});err==nil{t.Fatal("stale recovery token read")}
}
