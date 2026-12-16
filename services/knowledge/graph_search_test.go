package knowledge

import (
	"context"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestGraphSearchProvenanceAndAuthorization(t *testing.T){
	s,_:=startService(t,t.TempDir())
	ctx:=t.Context()
	ref:=func(id string)protocol.ResourceRef{return protocol.ResourceRef{Owner:"example.notes",Type:"block",ID:id}}
	a,b,c,denied:=ref("a"),ref("b"),ref("c"),ref("denied")
	calls:=map[protocol.ResourceRef]int{}
	resources:=map[protocol.ResourceRef]Resource{
		a:{Ref:a,Title:"Alpha project",Revision:"1"},
		b:{Ref:b,Title:"Related task",Revision:"1"},
		c:{Ref:c,Title:"Incoming source",Revision:"1"},
		denied:{Ref:denied,Title:"Private",Revision:"1"},
	}
	links:=map[protocol.ResourceRef][]protocol.ResourceEdge{
		a:{{Target:b,Kind:"references"},{Target:denied,Kind:"references"}},
		c:{{Target:a,Kind:"contains"}},
	}
	owner,err:=s.AttachProvider(&lifecycle.Scope{},a.Owner,func(_ context.Context,r protocol.ResourceRef)(Resource,error){
		calls[r]++
		resource,ok:=resources[r];if !ok{return Resource{},ErrNotFound};return resource,nil
	},func(_ context.Context,r protocol.ResourceRef)(protocol.ResourceRelations,error){
		edges:=links[r];if edges==nil{edges=[]protocol.ResourceEdge{}}
		return protocol.ResourceRelations{Source:r,Edges:edges},nil
	})
	if err!=nil{t.Fatal(err)}
	if err:=owner.Publish(ctx,resources[a]);err!=nil{t.Fatal(err)}
	allow:=func(r protocol.ResourceRef)bool{return r!=denied}
	if err:=s.RefreshRelations(ctx,c,allow);err!=nil{t.Fatal(err)}
	got,err:=s.SearchGraph(ctx,"Alpha",25,allow)
	if err!=nil||len(got.Items)!=3||got.Items[0].Resource.Ref!=a||got.Items[0].Via!=nil||!got.Incomplete||calls[denied]!=0{t.Fatalf("search %+v %v",got,err)}
	for _,hit:=range got.Items[1:]{
		if hit.Match!="relation"||hit.Snippet!=""||hit.Via==nil||hit.Via.Seed!=a{t.Fatalf("provenance %+v",hit)}
		if hit.Resource.Ref==b&&hit.Via.Edge!=(Relation{Source:a,Target:b,Kind:"references"}){t.Fatal(hit)}
		if hit.Resource.Ref==c&&hit.Via.Edge!=(Relation{Source:c,Target:a,Kind:"contains"}){t.Fatal(hit)}
	}
	links[c]=nil
	got,err=s.SearchGraph(ctx,"Alpha",25,allow)
	if err!=nil||len(got.Items)!=2{t.Fatalf("stale backlink %+v %v",got,err)}
	got,err=s.SearchGraph(ctx,"Alpha",1,allow)
	if err!=nil||len(got.Items)!=1||!got.Truncated{t.Fatalf("limit %+v %v",got,err)}
}
