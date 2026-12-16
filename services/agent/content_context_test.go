package agent

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/knowledge"
)

func contentCompletion(t *testing.T) completion {
	t.Helper()
	c:=contextCompletion(t)
	c.ResourceContext.Content=true
	c.Messages[3].ToolCalls[0].Function.Name="get_resource_content"
	c.Messages[4].Content=`{"ok":true,"status":"content_approved"}`
	return c
}

func TestContentApprovalDistinctFromMetadata(t *testing.T){
	c:=contentCompletion(t)
	if _,_,err:=approvedContext(c);err!=nil||!validHistory(c){t.Fatal("content approval rejected",err)}
	for _,mutate:=range []func(*completion){
		func(c *completion){c.ResourceContext.Content=false},
		func(c *completion){c.Messages[3].ToolCalls[0].Function.Name="get_resource_context"},
		func(c *completion){c.Messages[4].Content=`{"ok":true,"status":"context_approved"}`},
		func(c *completion){c.Messages[4].Content=`{"ok":true,"status":"content_read","context":{}}`},
	}{bad:=contentCompletion(t);mutate(&bad);if _,_,err:=approvedContext(bad);!errors.Is(err,errInvalid){t.Fatal("invalid approval accepted",err)}}
	c.ResourceContext=nil
	if _,_,err:=(&Workbench{}).prepareResourceContext(t.Context(),&c);!errors.Is(err,errInvalid){t.Fatal("unapproved content marker forwarded")}
}

func TestContentNativeEgressAndHistory(t *testing.T) {
	s:=knowledge.New(t.TempDir())
	m:=lifecycle.NewManager(slog.New(slog.DiscardHandler))
	if err:=m.Register(s.Definition());err!=nil{t.Fatal(err)}
	if err:=m.Start(t.Context());err!=nil{t.Fatal(err)}
	t.Cleanup(func(){if err:=m.Shutdown(context.Background());err!=nil{t.Error(err)}})
	ref:=protocol.ResourceRef{Owner:"example.notes",Type:"block",ID:"a"}
	owner,err:=s.AttachOwner(&lifecycle.Scope{},ref.Owner,func(_ context.Context,r protocol.ResourceRef)(knowledge.Resource,error){
		if r!=ref{return knowledge.Resource{},knowledge.ErrNotFound}
		return knowledge.Resource{Ref:r,Title:"Project",Revision:"r1"},nil
	})
	if err!=nil{t.Fatal(err)}
	reads:=0
	if err:=owner.AttachContent(func(_ context.Context,q protocol.ResourceContentRequest)(protocol.ResourceContent,error){
		reads++
		r,_:=protocol.BoundResourceContent(q,"PRIVATE-EXCERPT",false);return r,nil
	});err!=nil{t.Fatal(err)}
	var requests atomic.Int32
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		var payload struct{Messages []message `json:"messages"`}
		if err:=json.NewDecoder(r.Body).Decode(&payload);err!=nil{t.Error(err);http.Error(w,"bad",400);return}
		requestNumber:=requests.Add(1)
		last:=payload.Messages[len(payload.Messages)-1].Content
		if requestNumber==2{
			var tool struct{OK bool `json:"ok"`;Status string `json:"status"`;Context knowledge.ContentContext `json:"context"`}
			if err:=json.Unmarshal([]byte(last),&tool);err!=nil||!tool.OK||tool.Status!="content_read"||len(tool.Context.Contents)!=1||tool.Context.Contents[0].Text!="PRIVATE-EXCERPT"{t.Errorf("content output: %s %v",last,err)}
		}else{
			for _,msg:=range payload.Messages{if strings.Contains(msg.Content,"PRIVATE-EXCERPT"){t.Error("body disclosed without content approval")}}
		}
		_,_=w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"Hello"}}]}`))
	}))
	defer server.Close()
	w:=&Workbench{endpoint:server.URL,model:"test",client:server.Client(),knowledge:s}
	metadata:=contextCompletion(t)
	raw,_:=json.Marshal(metadata)
	if _,err:=w.Complete(t.Context(),string(raw));err!=nil||reads!=0{t.Fatal("metadata read body",err,reads)}
	c:=contentCompletion(t)
	raw,_=json.Marshal(c)
	reply,err:=w.Complete(t.Context(),string(raw))
	if err!=nil||!strings.Contains(reply,"PRIVATE-EXCERPT")||reads!=1{t.Fatal("content receipt",err,reads)}
	c.ResourceContext=nil
	c.Messages=append(c.Messages,message{Role:"assistant",Content:"Hello"},message{Role:"user",Content:"Next"})
	raw,_=json.Marshal(c)
	if reply,err=w.Complete(t.Context(),string(raw));err!=nil||strings.Contains(reply,"PRIVATE-EXCERPT")||reads!=1||requests.Load()!=3{t.Fatal("content replay",err,reads,requests.Load())}
}
