package backend

import (
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestMailContentRevision(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx,t.TempDir())
	if err != nil { t.Fatal(err) }; defer s.Close()
	for _,stmt:=range []string{
		"INSERT INTO accounts VALUES ('a','a@example.invalid')",
		"INSERT INTO folders VALUES ('f','a','INBOX',1)",
		"INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body) VALUES ('f',1,'Subject','sender@example.invalid',1,1,'Private body')",
	}{if _,err:=s.db.ExecContext(ctx,stmt);err!=nil{t.Fatal(err)}}
	current:=func()(*Store,error){return s,nil}
	ref:=protocol.ResourceRef{Owner:ID,Type:"message",ID:"1"}
	q:=protocol.ResourceContentRequest{Version:1,Ref:ref,Revision:"1",MaxBytes:7}
	raw,_:=json.Marshal(q)
	reply,err:=knowledgeContent(current)(ctx,raw)
	var content protocol.ResourceContent
	if err!=nil||protocol.Decode(reply.Value,&content)!=nil||!content.ValidFor(q)||content.Text!="Private"||!content.Partial{t.Fatalf("%s %v",reply.Value,err)}
	if _,err:=s.db.ExecContext(ctx,"UPDATE messages SET unread=0");err!=nil{t.Fatal(err)}
	if _,err:=knowledgeContent(current)(ctx,raw);err!=nil{t.Fatal(err)}
	if _,err:=s.db.ExecContext(ctx,"UPDATE messages SET text_body='Changed'");err!=nil{t.Fatal(err)}
	if _,err:=knowledgeContent(current)(ctx,raw);err==nil{t.Fatal("old content revision accepted")}
	refRaw,_:=json.Marshal(ref)
	proj,err:=resolveKnowledge(current)(ctx,refRaw)
	var lookup protocol.ResourceLookup
	if err!=nil||protocol.Decode(proj.Value,&lookup)!=nil||!lookup.ValidFor(ref)||lookup.Resource==nil||lookup.Resource.Revision!="2"{t.Fatalf("%s %v",proj.Value,err)}
}
