package backend

import (
	"errors"
	"net"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

func TestRemoteFolderLifecycle(t *testing.T){
	ctx:=t.Context()
	store,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer store.Close()
	listener,roots:=fixtureTLS(t)
	user:=imapmemserver.NewUser(fixtureUser,fixturePassword)
	if err:=user.Create(inboxName,nil);err!=nil{t.Fatal(err)}
	mem:=imapmemserver.New();mem.AddUser(user)
	server:=imapserver.New(&imapserver.Options{
		Caps:imap.CapSet{imap.CapIMAP4rev1:{},imap.CapListExtended:{}},
		NewSession:func(*imapserver.Conn)(imapserver.Session,*imapserver.GreetingData,error){return mem.NewSession(),nil,nil},
	})
	go func(){if err:=server.Serve(listener);err!=nil&&!errors.Is(err,net.ErrClosed){t.Errorf("fixture: %v",err)}}()
	t.Cleanup(func(){_ = server.Close()})
	account,err:=store.AddIMAPAccount(ctx,fixtureConfig(listener));if err!=nil{t.Fatal(err)}
	credentials:=fixtureSecret{id:account,password:fixturePassword}
	if err:=store.syncInbox(ctx,account,credentials,roots);err!=nil{t.Fatal(err)}
	run:=func(op,folder,name,confirm string)(string,error){
		return store.manageFolder(ctx,folderMutation{account:account,operation:op,folder:folder,name:name,confirm:confirm},credentials,roots)
	}
	id,err:=run("create","","Project","")
	if err!=nil||id==""{t.Fatalf("create: %q %v",id,err)}
	if _,err:=run("subscribe",id,"","");err!=nil{t.Fatal(err)}
	f,err:=store.readFolder(ctx,id)
	if err!=nil||f.Subscribed==nil||!*f.Subscribed{t.Fatalf("subscription: %+v %v",f,err)}
	if _,err:=run("unsubscribe",id,"","");err!=nil{t.Fatal(err)}
	if err:=store.syncMailbox(ctx,account,id,credentials,roots);err!=nil{t.Fatal(err)}
	renamed,err:=run("rename",id,"Archive Project","")
	if err!=nil||renamed!=id{t.Fatalf("rename: %q %v",renamed,err)}
	recreated,err:=run("create","","Project","")
	if err!=nil||recreated==id{t.Fatalf("old name aliases renamed folder: %q %v",recreated,err)}
	if _,err:=run("delete",renamed,"","wrong");!errors.Is(err,ErrFolderOperation){t.Fatalf("confirmation: %v",err)}
	if _,err:=run("delete",remoteFolderID(account,inboxName),"",inboxName);!errors.Is(err,ErrFolderProtected){t.Fatalf("INBOX: %v",err)}
	if _,err:=run("delete",renamed,"","Archive Project");err!=nil{t.Fatal(err)}
	if _,err:=store.readFolder(ctx,renamed);err==nil{t.Fatal("deleted folder still present")}
}

func TestFolderPathAndParentProtection(t *testing.T){
	for _,name:=range []string{"","INBOX"," bad","A//B","A/../B","A/*","A\nB"}{
		if validFolderPath(name,"/"){t.Fatalf("invalid path accepted: %q",name)}
	}
	if !validFolderPath("Projects/2026","/"){t.Fatal("valid nested folder rejected")}
	root:=remoteFolder{name:"A",delimiter:"/"}
	if !folderHasChildren([]remoteFolder{{name:"A/B"}},root)||folderHasChildren([]remoteFolder{{name:"AB"}},root){t.Fatal("wrong hierarchy")}
}
