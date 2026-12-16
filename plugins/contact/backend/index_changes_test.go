package backend

import (
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestContactIndexMergeRetiresSource(t *testing.T) {
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());must(t,err);defer s.Close()
	a,b:=newID(),newID()
	must(t,s.Save(ctx,Contact{ID:a,Kind:Person,Name:"First"}))
	must(t,s.Save(ctx,Contact{ID:b,Kind:Person,Name:"Second"}))
	read:=func(req protocol.IndexChangesRequest)protocol.IndexChangesPage{
		t.Helper()
		raw,err:=json.Marshal(req);must(t,err)
		reply,err:=knowledgeIndexChanges(s,ctx,raw);must(t,err)
		var page protocol.IndexChangesPage
		must(t,protocol.Decode(reply.Value,&page))
		if !page.ValidFor(ID,req){t.Fatalf("invalid page %+v",page)}
		return page
	}
	page:=read(protocol.IndexChangesRequest{})
	if len(page.Items)!=2{t.Fatalf("create %+v",page)}
	req:=protocol.IndexChangesRequest{Epoch:page.Epoch,After:page.Items[1].Sequence}
	must(t,s.Merge(ctx,EntryRef{a,1},EntryRef{b,1}))
	page=read(req)
	seen:=map[string]bool{}
	for _,item:=range page.Items{seen[item.Ref.ID]=true}
	if !seen[a]||!seen[b]{t.Fatalf("merge feed %+v",page)}
	raw,err:=json.Marshal(protocol.ResourceRef{Owner:ID,Type:"contact",ID:b});must(t,err)
	reply,err:=resolveKnowledge(s,ctx,raw);must(t,err)
	var lookup protocol.ResourceLookup
	must(t,protocol.Decode(reply.Value,&lookup))
	if lookup.Status!="missing"||lookup.Resource!=nil{t.Fatalf("retired identity %+v",lookup)}
	contact,err:=s.Contact(ctx,b);must(t,err)
	if contact==nil||contact.ID!=a{t.Fatalf("domain alias %+v",contact)}
}
