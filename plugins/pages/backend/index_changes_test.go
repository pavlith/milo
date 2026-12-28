package backend

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestDocumentIndexChangesCoalesceAndPersist(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := openTest(t,ctx,dir)
	must(t, err)
	id := strings.Repeat("a",32)
	read := func(req protocol.IndexChangesRequest) protocol.IndexChangesPage {
		t.Helper()
		raw,err:=json.Marshal(req)
		must(t,err)
		reply,err:=s.KnowledgeIndexChanges(ctx,raw)
		must(t,err)
		var page protocol.IndexChangesPage
		must(t,protocol.Decode(reply.Value,&page))
		if !page.ValidFor(ID,req) {t.Fatalf("invalid page: %+v",page)}
		return page
	}
	req:=SaveRequest{Ref:Ref{ID:id},Title:"Initial",Content:json.RawMessage(`{"version":1,"content":{"type":"doc"}}`)}
	must(t,s.Save(ctx,req))
	first:=read(protocol.IndexChangesRequest{})
	if len(first.Items)!=1 || first.Items[0].Ref.ID!=id {t.Fatalf("create: %+v",first)}
	checkpoint:=protocol.IndexChangesRequest{Epoch:first.Epoch,After:first.Items[0].Sequence}
	req.Revision,req.Title=1,"Second"
	must(t,s.Save(ctx,req))
	req.Revision,req.Title=2,"Third"
	must(t,s.Save(ctx,req))
	if err:=s.Save(ctx,req);err==nil{t.Fatal("stale save accepted")}
	next:=read(checkpoint)
	if len(next.Items)!=1 || next.Items[0].Sequence<=checkpoint.After {t.Fatalf("coalesced: %+v",next)}
	checkpoint.After=next.Items[0].Sequence
	must(t,s.Close())
	s,err=openTest(t,ctx,dir)
	must(t,err)
	defer s.Close()
	if p:=read(checkpoint);p.Epoch!=checkpoint.Epoch||len(p.Items)!=0{t.Fatalf("reopened: %+v",p)}
	must(t,s.Delete(ctx,Ref{ID:id,Revision:3}))
	last:=read(checkpoint)
	if len(last.Items)!=1||last.Items[0].Sequence<=checkpoint.After||last.Items[0].Ref.ID!=id {t.Fatalf("delete: %+v",last)}
}
