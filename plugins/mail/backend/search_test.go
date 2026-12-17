package backend

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestMailFTSMigrationAndIndexLifecycle(t *testing.T) {
	ctx:=context.Background()
	dir:=t.TempDir()
	db,err:=local.OpenSQLite(ctx,dir,"mail.sqlite",schema+indexChangesSchema,folderSyncMigration,condstoreMigration,mimeMigration,contentMigration,threadingMigration)
	if err!=nil{t.Fatal(err)}
	if _,err:=db.ExecContext(ctx,`INSERT INTO accounts VALUES('a','a@example.invalid');
		INSERT INTO folders VALUES('in','a','INBOX',42),('sent','a','Sent',43);
		INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,text_body,knowledge_recipients,knowledge_attachments)
		VALUES('in',1,'Project Alpha','Alice',1,1,'Синхронизация завершена','to: bob@example.invalid','attachment: application/pdf, budget.pdf'),
		('sent',1,'Other','Bob',2,0,'Синхронизация завершена','','')`);err!=nil{db.Close();t.Fatal(err)}
	if err:=db.Close();err!=nil{t.Fatal(err)}
	s,err:=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	defer s.Close()
	check:=func(folder,query string,want int){
		t.Helper()
		page,err:=s.searchMessages(ctx,folder,0,20,query)
		if err!=nil||len(page.Messages)!=want{t.Fatalf("%q %q: %+v %v",folder,query,page,err)}
	}
	check("in","СИНХРОНИЗАЦИЯ",1)
	check("in","bob@example",1)
	check("in","budget.pdf",1)
	check("sent","budget",0)
	check(unifiedInboxID,"Синхронизация",1)
	check("in",`" OR * )`,0)
	check("in","***",0)
	if _,err:=s.db.ExecContext(ctx,"UPDATE messages SET text_body='newword' WHERE id=1");err!=nil{t.Fatal(err)}
	check("in","Синхронизация",0)
	check("in","newword",1)
	if _,err:=s.db.ExecContext(ctx,"UPDATE messages SET folder_id='sent',uid=2 WHERE id=1");err!=nil{t.Fatal(err)}
	check("in","newword",0)
	check("sent","newword",1)
	if _,err:=s.db.ExecContext(ctx,"DELETE FROM messages WHERE id=1");err!=nil{t.Fatal(err)}
	check("sent","newword",0)
	if _,err:=s.db.ExecContext(ctx,"INSERT INTO mail_fts(mail_fts,rank) VALUES('integrity-check',1)");err!=nil{t.Fatal(err)}
}

func TestMailFTSRankingPaginationAndGlobalSearch(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer s.Close()
	threadFolders(t,s)
	if _,err:=s.db.ExecContext(ctx,`INSERT INTO messages(folder_id,uid,subject,sender,received_at,unread,flagged,text_body)
		VALUES('in',1,'needle','sender',1,1,1,'plain'),
		('in',2,'other','sender',2,0,0,'needle'),
		('sent',1,'other','sender',3,1,0,'needle'),
		('other',1,'other','sender',4,1,0,'needle')`);err!=nil{t.Fatal(err)}
	first,err:=s.searchMessages(ctx,"in",0,1,"need")
	if err!=nil||len(first.Messages)!=1||first.Messages[0].UID!=1||first.NextBeforeID==0{t.Fatalf("rank: %+v %v",first,err)}
	second,err:=s.searchMessages(ctx,"in",first.NextBeforeID,1,"need")
	if err!=nil||len(second.Messages)!=1||second.Messages[0].UID!=2||second.NextBeforeID!=0{t.Fatalf("page: %+v %v",second,err)}
	filtered,err:=s.filteredMailboxMessages(ctx,"in",0,20,"needle",true,true)
	if err!=nil||len(filtered.Messages)!=1||filtered.Messages[0].UID!=1{t.Fatalf("filter: %+v %v",filtered,err)}
	global,err:=workbenchMailSearch(func()(*Store,error){return s,nil})(ctx,protocol.Query{Query:"needle",Limit:10})
	if err!=nil||len(global)!=4{t.Fatalf("global: %+v %v",global,err)}
	for _,item:=range global{
		if item.Action==nil||item.Action.ID!=ID+".open-message"{t.Fatalf("reference: %+v",item)}
		if _,err:=protocol.ParseResourceRef(item.Resource);err!=nil{t.Fatal(err)}
	}
	ref,err:=messageReferences(func()(*Store,error){return s,nil},false)(ctx,json.RawMessage(`{"search":"needle"}`))
	if err!=nil{t.Fatal(err)}
	var items []struct{ID string}
	if err:=json.Unmarshal(ref.Value,&items);err!=nil||len(items)!=1{t.Fatalf("metadata-only reference search: %s %v",ref.Value,err)}
}
