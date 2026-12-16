package backend

import (
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestMailIndexChangesCascade(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)};defer s.Close()
	for _,stmt:=range []string{
		"INSERT INTO accounts VALUES ('a','a@example.invalid')",
		"INSERT INTO folders VALUES ('f','a','INBOX',1)",
		"INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body) VALUES ('f',1,'Subject','sender@example.invalid',1,1,'Private body')",
	}{if _,err:=s.db.ExecContext(ctx,stmt);err!=nil{t.Fatal(err)}}
	read:=func(req protocol.IndexChangesRequest)protocol.IndexChangesPage{
		t.Helper()
		raw,err:=json.Marshal(req);if err!=nil{t.Fatal(err)}
		reply,err:=knowledgeIndexChanges(func()(*Store,error){return s,nil})(ctx,raw);if err!=nil{t.Fatal(err)}
		var page protocol.IndexChangesPage
		if err:=protocol.Decode(reply.Value,&page);err!=nil||!page.ValidFor(ID,req){t.Fatalf("page %+v %v",page,err)}
		return page
	}
	page:=read(protocol.IndexChangesRequest{})
	if len(page.Items)!=1||page.Items[0].Ref.Type!="message"{t.Fatalf("create %+v",page)}
	req:=protocol.IndexChangesRequest{Epoch:page.Epoch,After:page.Items[0].Sequence}
	if _,err:=s.db.ExecContext(ctx,"UPDATE messages SET unread=0");err!=nil{t.Fatal(err)}
	if page:=read(req);len(page.Items)!=0{t.Fatalf("flag update %+v",page)}
	if _,err:=s.db.ExecContext(ctx,"DELETE FROM accounts WHERE id='a'");err!=nil{t.Fatal(err)}
	deleted:=read(req)
	if len(deleted.Items)!=1||deleted.Items[0].Ref!=page.Items[0].Ref{t.Fatalf("cascade %+v",deleted)}
}
