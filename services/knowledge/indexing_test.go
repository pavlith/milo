package knowledge

import (
	"context"
	"errors"
	"testing"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestIndexPageCheckpointRetryAndDelete(t *testing.T) {
	s, _ := startService(t,t.TempDir())
	ctx := t.Context()
	ref := protocol.ResourceRef{Owner:"example.notes",Type:"document",ID:"one"}
	resource := Resource{Ref:ref,Title:"Index fixture",Revision:"1"}
	var missing, failed bool
	owner, err := s.AttachOwner(&lifecycle.Scope{},ref.Owner,func(context.Context,protocol.ResourceRef)(Resource,error){
		if missing { return Resource{},ErrNotFound }
		return resource,nil
	})
	if err != nil { t.Fatal(err) }
	if err := owner.AttachSearchContent(func(_ context.Context,req protocol.ResourceSearchContentRequest)(protocol.ResourceSearchContent,error){
		if failed { return protocol.ResourceSearchContent{},ErrUnavailable }
		return protocol.ResourceSearchContent{Ref:req.Ref,Revision:req.Revision,Supported:true,Text:"indexed body"},nil
	});err!=nil { t.Fatal(err) }
	epoch := "0123456789abcdef0123456789abcdef"
	var sequence int64 = 1
	var observed protocol.IndexChangesRequest
	feed := func(_ context.Context,req protocol.IndexChangesRequest)(protocol.IndexChangesPage,error){
		observed=req
		p:=protocol.IndexChangesPage{Epoch:epoch,Items:[]protocol.IndexChange{}}
		if req.Epoch!=epoch || req.After<sequence {p.Items=append(p.Items,protocol.IndexChange{Sequence:sequence,Ref:ref})}
		return p,nil
	}
	failed=true
	if err:=owner.indexPage(ctx,feed);!errors.Is(err,ErrUnavailable){t.Fatalf("failure: %v",err)}
	failed=false
	if err:=owner.indexPage(ctx,feed);err!=nil || observed.After!=0 {t.Fatalf("retry: %+v %v",observed,err)}
	if err:=owner.indexPage(ctx,feed);err!=nil || observed.After!=1 {t.Fatalf("checkpoint: %+v %v",observed,err)}
	got,err:=s.SearchFullText(ctx,"indexed body",25,func(protocol.ResourceRef)bool{return true})
	if err!=nil || len(got.Items)!=1 {t.Fatalf("indexed: %+v %v",got,err)}
	missing=true
	sequence=2
	if err:=owner.indexPage(ctx,feed);err!=nil {t.Fatal(err)}
	if _,err:=owner.Projection(ctx,ref);!errors.Is(err,ErrNotFound){t.Fatalf("deletion: %v",err)}
	if err:=owner.indexPage(ctx,feed);err!=nil || observed.After!=2 {t.Fatalf("delete checkpoint: %+v %v",observed,err)}
}
