package backend

import (
 "encoding/json"
 "strings"
 "testing"

 "github.com/pavlith/milo/sdk/go/protocol"
)

func TestTaskIndexChanges(t *testing.T){
 ctx:=t.Context()
 s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)};defer s.Close()
 id:=strings.Repeat("a",32)
 if err:=s.Save(ctx,Task{Ref:Ref{ID:id},Title:"Task",Status:"todo",Priority:"normal"});err!=nil{t.Fatal(err)}
 read:=func(req protocol.IndexChangesRequest)protocol.IndexChangesPage{
  t.Helper()
  raw,err:=json.Marshal(req);if err!=nil{t.Fatal(err)}
  reply,err:=knowledgeIndexChanges(s,ctx,raw);if err!=nil{t.Fatal(err)}
  var page protocol.IndexChangesPage
  if err:=protocol.Decode(reply.Value,&page);err!=nil||!page.ValidFor(ID,req){t.Fatalf("page %+v %v",page,err)}
  return page
 }
 page:=read(protocol.IndexChangesRequest{})
 if len(page.Items)!=1||page.Items[0].Ref.ID!=id{t.Fatalf("create %+v",page)}
 req:=protocol.IndexChangesRequest{Epoch:page.Epoch,After:page.Items[0].Sequence}
 if err:=s.Delete(ctx,Ref{ID:id,Revision:1});err!=nil{t.Fatal(err)}
 page=read(req)
 if len(page.Items)!=1||page.Items[0].Ref.ID!=id||page.Items[0].Sequence<=req.After{t.Fatalf("delete %+v",page)}
}
