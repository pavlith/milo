package backend

import (
	"context"
	"errors"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
)

func threadFixture(t *testing.T,s *Store,folder string,uid uint32,at int64,details *mimeDetails) int64 {
	t.Helper()
	ctx:=t.Context()
	tx,err:=s.db.BeginTx(ctx,nil)
	if err!=nil{t.Fatal(err)}
	defer tx.Rollback()
	res,err:=tx.ExecContext(ctx,`INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body)
		VALUES(?,?,'Same subject','sender@example.invalid',?,1,'body')`,folder,uid,at)
	if err!=nil{t.Fatal(err)}
	id,err:=res.LastInsertId()
	if err!=nil{t.Fatal(err)}
	if details!=nil {
		if err:=saveMIMEDetails(ctx,tx,folder,uid,*details);err!=nil{t.Fatal(err)}
	}
	if err:=tx.Commit();err!=nil{t.Fatal(err)}
	return id
}

func threadFolders(t *testing.T,s *Store) {
	t.Helper()
	for _,stmt:=range []string{
		"INSERT INTO accounts VALUES('a','a@example.invalid'),('b','b@example.invalid')",
		"INSERT INTO folders VALUES('in','a','INBOX',42),('sent','a','Sent',43),('other','b','INBOX',42)",
	}{
		if _,err:=s.db.ExecContext(t.Context(),stmt);err!=nil{t.Fatal(err)}
	}
}

func TestThreadLateAncestorsCrossFolderAndIsolation(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer s.Close()
	threadFolders(t,s)
	reply:=threadFixture(t,s,"sent",1,3,&mimeDetails{MessageIdentifier:"reply",References:[]string{"root","middle"}})
	second:=threadFixture(t,s,"in",1,4,&mimeDetails{MessageIdentifier:"second",InReplyTo:[]string{"reply"}})
	threadFixture(t,s,"other",1,5,&mimeDetails{MessageIdentifier:"root",References:[]string{"reply"}})
	unrelated:=threadFixture(t,s,"in",2,6,&mimeDetails{MessageIdentifier:"unrelated"})
	root:=threadFixture(t,s,"in",3,1,&mimeDetails{MessageIdentifier:"root"})
	middle:=threadFixture(t,s,"in",4,2,&mimeDetails{MessageIdentifier:"middle",InReplyTo:[]string{"root"}})
	req:=threadRequest{contentRef:contentRef{FolderID:"sent",ID:reply}}
	page,err:=s.readThread(ctx,req)
	if err!=nil || page.Count!=4 || page.Unread!=4 || page.LastActivity!=4 || len(page.Messages)!=4 ||
		page.Messages[0].ID!=second || page.Messages[3].ID!=root {t.Fatalf("thread: %+v %v",page,err)}
	if _,err:=s.readThread(ctx,threadRequest{contentRef:contentRef{FolderID:"other",ID:reply}});!errors.Is(err,ErrMessageStale){t.Fatalf("cross-folder anchor: %v",err)}
	if got,err:=s.readThread(ctx,threadRequest{contentRef:contentRef{FolderID:"in",ID:unrelated}});err!=nil||got.Count!=1{t.Fatalf("subject-only match: %+v %v",got,err)}
	if _,err:=s.db.ExecContext(ctx,"DELETE FROM messages WHERE id IN (?,?)",root,middle);err!=nil{t.Fatal(err)}
	if got,err:=s.readThread(ctx,req);err!=nil || got.Count!=2{t.Fatalf("expunge: %+v %v",got,err)}
	// Hydrating existing metadata replaces old hints rather than accumulating stale edges.
	tx,err:=s.db.BeginTx(ctx,nil);if err!=nil{t.Fatal(err)}
	if err:=saveMIMEDetails(ctx,tx,"in",1,mimeDetails{MessageIdentifier:"second"});err!=nil{tx.Rollback();t.Fatal(err)}
	if err:=tx.Commit();err!=nil{t.Fatal(err)}
	if got,err:=s.readThread(ctx,req);err!=nil || got.Count!=1{t.Fatalf("reindexed thread: %+v %v",got,err)}
}

func TestThreadMigrationAndPagination(t *testing.T){
	ctx:=context.Background()
	dir:=t.TempDir()
	db,err:=local.OpenSQLite(ctx,dir,"mail.sqlite",schema+indexChangesSchema,folderSyncMigration,condstoreMigration,mimeMigration,contentMigration)
	if err!=nil{t.Fatal(err)}
	if _,err:=db.ExecContext(ctx,`INSERT INTO accounts VALUES('a','a@example.invalid');
		INSERT INTO folders VALUES('in','a','INBOX',42);
		INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body) VALUES('in',1,'root','sender',1,1,'body');
		INSERT INTO message_mime(message_id,message_identifier,body_available,partial,malformed,structure_truncated) VALUES(1,'root',1,0,0,0)`);err!=nil{db.Close();t.Fatal(err)}
	if err:=db.Close();err!=nil{t.Fatal(err)}
	s,err:=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	defer s.Close()
	for i:=2;i<=threadPageSize+3;i++ {
		threadFixture(t,s,"in",uint32(i),int64(i),&mimeDetails{InReplyTo:[]string{"root"}})
	}
	req:=threadRequest{contentRef:contentRef{FolderID:"in",ID:1}}
	page,err:=s.readThread(ctx,req)
	if err!=nil||page.Count!=threadPageSize+3||len(page.Messages)!=threadPageSize||page.NextBeforeID==0{t.Fatalf("first page: %+v %v",page,err)}
	req.BeforeID=page.NextBeforeID
	next,err:=s.readThread(ctx,req)
	if err!=nil||len(next.Messages)!=3||next.NextBeforeID!=0||next.Messages[2].ID!=1{t.Fatalf("second page: %+v %v",next,err)}
}
