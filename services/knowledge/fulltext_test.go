package knowledge

import (
	"context"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestFullTextRevisionAndLifecycle(t *testing.T) {
	s,_:=startService(t,t.TempDir())
	ctx:=t.Context()
	ref:=protocol.ResourceRef{Owner:"example.notes",Type:"document",ID:"one"}
	resource:=Resource{Ref:ref,Title:"Проект Alpha",Revision:"1"}
	scope:=&lifecycle.Scope{}
	owner,err:=s.AttachOwner(scope,ref.Owner,func(context.Context,protocol.ResourceRef)(Resource,error){return resource,nil})
	if err!=nil{t.Fatal(err)}
	if err:=owner.Publish(ctx,resource);err!=nil{t.Fatal(err)}
	allow:=func(r protocol.ResourceRef)bool{return r==ref}
	check:=func(query string,n int) SearchResult {
		t.Helper()
		got,err:=s.SearchFullText(ctx,query,25,allow)
		if err!=nil || len(got.Items)!=n {t.Fatalf("%q: %+v %v",query,got,err)}
		return got
	}
	check("ПРОЕКТ",1)
	check("секрет",0)
	if err:=owner.AttachSearchContent(func(_ context.Context,req protocol.ResourceSearchContentRequest)(protocol.ResourceSearchContent,error){
		return protocol.ResourceSearchContent{Ref:req.Ref,Revision:req.Revision,Supported:true,Text:"Секрет планирования"},nil
	});err!=nil{t.Fatal(err)}
	if ok,err:=s.RefreshSearchContent(ctx,ref,allow);err!=nil||!ok{t.Fatalf("index: %v %v",ok,err)}
	got:=check("СЕКРЕТ",1)
	if got.Items[0].Match!="content" || got.Items[0].Snippet==""{t.Fatalf("content hit: %+v",got)}
	got=check("alpha",1)
	if got.Items[0].Match!="title"{t.Fatalf("title hit: %+v",got)}
	denied,err:=s.SearchFullText(ctx,"секрет",25,func(protocol.ResourceRef)bool{return false})
	if err!=nil||len(denied.Items)!=0||!denied.Incomplete{t.Fatalf("denied: %+v %v",denied,err)}
	resource.Revision="2"
	check("секрет",0)
	if err:=owner.Publish(ctx,resource);err!=nil{t.Fatal(err)}
	check("секрет",0)
	check("alpha",1)
	if err:=owner.Remove(ctx,ref);err!=nil{t.Fatal(err)}
	check("alpha",0)
}

func TestFullTextLiteralQuery(t *testing.T){
	if got:=fullTextQuery(`alpha OR "beta"*`);got!=`"alpha" AND "OR" AND "beta"`{t.Fatal(got)}
	if got:=fullTextQuery("***");got!=""{t.Fatal(got)}
}
