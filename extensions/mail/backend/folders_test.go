package backend

import (
	"database/sql"
	"errors"
	"testing"
)

func TestUnifiedInboxAndLocalMove(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil { t.Fatal(err) }
	defer s.Close()
	if err := s.SeedDemo(ctx); err != nil { t.Fatal(err) }
	for _, statement := range []string{
		"INSERT INTO accounts VALUES ('second','second@example.invalid')",
		"INSERT INTO folders VALUES ('second-inbox','second','INBOX',1)",
		"INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body,flagged) VALUES ('second-inbox',1,'Second account','sender',1796301000,1,'preview',1)",
	} {
		if _, err := s.db.ExecContext(ctx,statement); err != nil { t.Fatal(err) }
	}
	first,err := s.filteredMailboxMessages(ctx,unifiedInboxID,0,1,"",false,false)
	if err != nil || len(first.Messages)!=1 || first.Messages[0].Subject!="Your first inbox" || first.NextBeforeID==0 {
		t.Fatalf("first: %+v, %v",first,err)
	}
	second,err := s.filteredMailboxMessages(ctx,unifiedInboxID,first.NextBeforeID,1,"",false,false)
	if err != nil || len(second.Messages)!=1 || second.Messages[0].FolderID!="second-inbox" || second.Messages[0].AccountAddress!="second@example.invalid" || second.NextBeforeID==0 {
		t.Fatalf("second: %+v, %v",second,err)
	}
	third,err := s.filteredMailboxMessages(ctx,unifiedInboxID,second.NextBeforeID,1,"",false,false)
	if err != nil || len(third.Messages)!=1 || third.Messages[0].Subject!="Welcome to Milo" || third.NextBeforeID!=0 {
		t.Fatalf("third: %+v, %v",third,err)
	}
	filtered,err := s.filteredMailboxMessages(ctx,unifiedInboxID,0,20,"Second",true,true)
	if err!=nil || len(filtered.Messages)!=1 || filtered.Messages[0].ID!=second.Messages[0].ID {
		t.Fatalf("filtered: %+v, %v",filtered,err)
	}
	unified,err:=s.readFolder(ctx,unifiedInboxID)
	if err!=nil || unified.Unread!=2 { t.Fatalf("unified count: %+v, %v",unified,err) }
	if _,err:=s.ReadMessage(ctx,unifiedInboxID,second.Messages[0].ID); !errors.Is(err,sql.ErrNoRows) { t.Fatalf("virtual folder resolved message: %v",err) }
	id:=third.Messages[0].ID
	if err:=s.moveMessage(ctx,third.Messages[0].FolderID,"second-inbox",id,nil,nil); !errors.Is(err,ErrMessageStale) {
		t.Fatalf("cross-account move: %v",err)
	}
	if err:=s.moveMessage(ctx,third.Messages[0].FolderID,"milo-demo-sent",id,nil,nil); err!=nil { t.Fatal(err) }
	if _,err:=s.ReadMessage(ctx,"milo-demo-inbox",id); !errors.Is(err,sql.ErrNoRows) { t.Fatalf("old reference: %v",err) }
	if got,err:=s.ReadMessage(ctx,"milo-demo-sent",id); err!=nil || got.UID!=2 || !got.Unread { t.Fatalf("moved: %+v, %v",got,err) }
	unified,err=s.readFolder(ctx,unifiedInboxID)
	if err!=nil || unified.Unread!=1 { t.Fatalf("new count: %+v, %v",unified,err) }
}
