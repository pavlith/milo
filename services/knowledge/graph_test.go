package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestGraphTraversalAuthorizationAndBounds(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	ref := func(id string) protocol.ResourceRef {
		return protocol.ResourceRef{Owner:"example.notes",Type:"block",ID:id}
	}
	a,b,c,denied,missing := ref("a"),ref("b"),ref("c"),ref("denied"),ref("missing")
	calls := map[protocol.ResourceRef]int{}
	links := map[protocol.ResourceRef][]protocol.ResourceEdge{
		a: {{Target:c,Kind:"references"},{Target:b,Kind:"contains"},{Target:denied,Kind:"references"},{Target:missing,Kind:"references"}},
		b: {{Target:c,Kind:"references"},{Target:a,Kind:"references"}},
		c: {},
	}
	_,err := s.AttachProvider(&lifecycle.Scope{},a.Owner,
		func(_ context.Context,r protocol.ResourceRef)(Resource,error) {
			calls[r]++
			if r==missing { return Resource{},ErrNotFound }
			return Resource{Ref:r,Title:r.ID,Revision:"1"},nil
		},func(_ context.Context,r protocol.ResourceRef)(protocol.ResourceRelations,error) {
			return protocol.ResourceRelations{Source:r,Edges:links[r]},nil
		})
	if err!=nil { t.Fatal(err) }
	allow:=func(r protocol.ResourceRef)bool { return r!=denied }
	req:=GraphRequest{Seed:a,Depth:2,Direction:Outgoing,MaxNodes:8,MaxEdges:8}
	got,err:=s.Graph(ctx,req,allow)
	if err!=nil || len(got.Nodes)!=3 || len(got.Edges)!=4 || !got.Incomplete || got.Truncated || got.IncomingIndexed {
		t.Fatalf("graph: %+v %v",got,err)
	}
	if got.Nodes[0].Resource.Ref!=a || got.Nodes[1].Resource.Ref!=b || got.Nodes[2].Resource.Ref!=c ||
		got.Nodes[0].Depth!=0 || got.Nodes[1].Depth!=1 || got.Nodes[2].Depth!=1 || calls[denied]!=0 {
		t.Fatalf("BFS or authorization: %+v, calls=%+v",got,calls)
	}
	page,err:=s.Relations(ctx,a,Outgoing,0,10)
	if err!=nil || len(page.Items)!=0 { t.Fatalf("graph wrote index: %+v %v",page,err) }
	req.Depth=0
	got,err=s.Graph(ctx,req,allow)
	if err!=nil || len(got.Nodes)!=1 || len(got.Edges)!=0 || got.Truncated || got.Incomplete { t.Fatalf("depth zero: %+v %v",got,err) }
	req.Depth=2
	req.MaxNodes=2
	got,err=s.Graph(ctx,req,allow)
	if err!=nil || len(got.Nodes)!=2 || !got.Truncated { t.Fatalf("node limit: %+v %v",got,err) }
	req.MaxNodes=8
	req.MaxEdges=1
	got,err=s.Graph(ctx,req,allow)
	if err!=nil || len(got.Edges)!=1 || !got.Truncated { t.Fatalf("edge limit: %+v %v",got,err) }
	req.Depth=MaxGraphDepth+1
	if _,err:=s.Graph(ctx,req,allow);!errors.Is(err,ErrInvalid) { t.Fatalf("invalid limit: %v",err) }
	req.Depth=1
	if _,err:=s.Graph(ctx,req,func(protocol.ResourceRef)bool{return false});!errors.Is(err,ErrOwner) { t.Fatalf("denied seed: %v",err) }
	canceled,cancel:=context.WithCancel(ctx)
	cancel()
	if _,err:=s.Graph(canceled,req,allow);!errors.Is(err,context.Canceled) { t.Fatalf("cancellation: %v",err) }
}

func TestGraphIncomingVerifiesIndexedCandidates(t *testing.T) {
	s,_:=startService(t,t.TempDir())
	ctx:=t.Context()
	a:=protocol.ResourceRef{Owner:"example.notes",Type:"block",ID:"a"}
	b:=protocol.ResourceRef{Owner:"example.files",Type:"entry",ID:"b"}
	publishResource(t,s,b)
	links:=[]protocol.ResourceEdge{{Target:b,Kind:"references"}}
	scope:=&lifecycle.Scope{}
	_,err:=s.AttachProvider(scope,a.Owner,func(context.Context,protocol.ResourceRef)(Resource,error){
		return Resource{Ref:a,Title:"Live source",Revision:"1"},nil
	},func(context.Context,protocol.ResourceRef)(protocol.ResourceRelations,error){
		return protocol.ResourceRelations{Source:a,Edges:links},nil
	})
	if err!=nil { t.Fatal(err) }
	allow:=func(protocol.ResourceRef)bool{return true}
	req:=GraphRequest{Seed:b,Depth:2,Direction:Both,MaxNodes:8,MaxEdges:8}
	got,err:=s.Graph(ctx,req,allow)
	if err!=nil || len(got.Nodes)!=1 || !got.IncomingIndexed { t.Fatalf("unindexed: %+v %v",got,err) }
	if err:=s.RefreshRelations(ctx,a,allow);err!=nil { t.Fatal(err) }
	got,err=s.Graph(ctx,req,allow)
	if err!=nil || len(got.Nodes)!=2 || len(got.Edges)!=1 || got.Edges[0]!=(Relation{Source:a,Target:b,Kind:"references"}) || got.Incomplete {
		t.Fatalf("verified incoming: %+v %v",got,err)
	}
	links=[]protocol.ResourceEdge{}
	got,err=s.Graph(ctx,req,allow)
	if err!=nil || len(got.Nodes)!=1 || len(got.Edges)!=0 { t.Fatalf("stale edge: %+v %v",got,err) }
	if err:=scope.Close(ctx);err!=nil { t.Fatal(err) }
	got,err=s.Graph(ctx,req,allow)
	if err!=nil || len(got.Nodes)!=1 || !got.Incomplete { t.Fatalf("disabled provider: %+v %v",got,err) }
}
