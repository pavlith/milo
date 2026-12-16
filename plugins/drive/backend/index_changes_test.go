package backend

import (
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestIndexChangesInheritedVisibility(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());must(t,err);defer s.Close()
	must(t,s.Folder(ctx,Location{Ref:Ref{ID:folderID},Name:"Parent"}))
	must(t,s.Folder(ctx,Location{Ref:Ref{ID:childID},Parent:folderID,Name:"Child"}))
	read:=func(req protocol.IndexChangesRequest)protocol.IndexChangesPage{
		t.Helper()
		raw,err:=json.Marshal(req);must(t,err)
		reply,err:=knowledgeIndexChanges(s,ctx,raw);must(t,err)
		var page protocol.IndexChangesPage;must(t,protocol.Decode(reply.Value,&page))
		if !page.ValidFor(ID,req){t.Fatalf("invalid page %+v",page)}
		return page
	}
	page:=read(protocol.IndexChangesRequest{})
	if len(page.Items)!=2{t.Fatalf("create %+v",page)}
	req:=protocol.IndexChangesRequest{Epoch:page.Epoch,After:page.Items[1].Sequence}
	must(t,s.Trash(ctx,TrashRequest{Ref:Ref{folderID,1}}))
	page=read(req)
	if len(page.Items)!=2{t.Fatalf("trash subtree %+v",page)}
	raw,err:=json.Marshal(protocol.ResourceRef{Owner:ID,Type:"entry",ID:childID});must(t,err)
	reply,err:=resolveKnowledge(s,ctx,raw);must(t,err)
	var lookup protocol.ResourceLookup;must(t,protocol.Decode(reply.Value,&lookup))
	if lookup.Status!="missing"{t.Fatalf("hidden child %+v",lookup)}
	req.After=page.Items[1].Sequence
	must(t,s.Trash(ctx,TrashRequest{Ref:Ref{folderID,2},Restore:true}))
	page=read(req)
	if len(page.Items)!=2{t.Fatalf("restore subtree %+v",page)}
	reply,err=resolveKnowledge(s,ctx,raw);must(t,err)
	lookup=protocol.ResourceLookup{};must(t,protocol.Decode(reply.Value,&lookup))
	if lookup.Status!="found"{t.Fatalf("restored child %+v",lookup)}
}
