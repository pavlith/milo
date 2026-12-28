package backend

import (
 "encoding/json"
 "strings"
 "testing"

 "github.com/pavlith/milo/sdk/go/protocol"
)

func TestTypedIndexChangesAndBlockText(t *testing.T) {
 ctx:=t.Context()
 s,err:=openTest(t,ctx,t.TempDir());must(t,err);defer s.Close()
 doc,a,b:=strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32)
 raw:=json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"`+a+`"},"content":[{"type":"text","text":"First paragraph"}]},{"type":"paragraph","attrs":{"blockId":"`+b+`"},"content":[{"type":"text","text":"Second paragraph"}]}]}}`)
 must(t,s.Save(ctx,SaveRequest{Ref:Ref{ID:doc},Title:"Doc",Content:raw}))
 read:=func(req protocol.IndexChangesRequest)protocol.IndexChangesPage{
  t.Helper()
  input,err:=json.Marshal(req);must(t,err)
  reply,err:=s.KnowledgeIndexChanges(ctx,input);must(t,err)
  var page protocol.IndexChangesPage;must(t,protocol.Decode(reply.Value,&page))
  if !page.ValidFor(ID,req){t.Fatalf("invalid page %+v",page)}
  return page
 }
 page:=read(protocol.IndexChangesRequest{})
 seen:=map[string]bool{}
 for _,item:=range page.Items{seen[item.Ref.Type+"/"+item.Ref.ID]=true}
 if len(seen)!=3||!seen["document/"+doc]||!seen["block/"+a]||!seen["block/"+b]{t.Fatalf("feed %+v",page)}
 req:=protocol.ResourceSearchContentRequest{Ref:protocol.ResourceRef{Owner:ID,Type:"block",ID:a},Revision:"1"}
 input,err:=json.Marshal(req);must(t,err)
 reply,err:=s.KnowledgeSearchContent(ctx,input);must(t,err)
 var result protocol.ResourceSearchContent;must(t,protocol.Decode(reply.Value,&result))
 if !result.Supported||result.Text!="First paragraph"{t.Fatalf("block content %+v",result)}
 checkpoint:=protocol.IndexChangesRequest{Epoch:page.Epoch,After:page.Items[len(page.Items)-1].Sequence}
 must(t,s.Delete(ctx,Ref{ID:doc,Revision:1}))
 page=read(checkpoint)
 if len(page.Items)!=3{t.Fatalf("deletion feed %+v",page)}
}
