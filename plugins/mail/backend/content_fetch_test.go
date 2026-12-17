package backend

import (
	"bytes"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

func TestIMAPContentHydrationAndAttachmentDownload(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	if err != nil { t.Fatal(err) }
	defer store.Close()
	listener, roots := fixtureTLS(t)
	user := imapmemserver.NewUser(fixtureUser, fixturePassword)
	if err := user.Create(inboxName,nil); err != nil { t.Fatal(err) }
	raw := "From: sender@example.invalid\r\nTo: reader@example.invalid\r\nSubject: Attachment fixture\r\n"+
		"Message-ID: <fixture@example.invalid>\r\nContent-Type: multipart/mixed; boundary=test\r\n\r\n"+
		"--test\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nHello reader\r\n"+
		"--test\r\nContent-Type: application/octet-stream; name=first.bin\r\n"+
		"Content-Disposition: attachment; filename=first.bin\r\nContent-Transfer-Encoding: base64\r\n\r\nSGVsbG8=\r\n"+
		"--test\r\nContent-Type: application/octet-stream; name=first.bin\r\n"+
		"Content-Disposition: attachment; filename=first.bin\r\nContent-Transfer-Encoding: base64\r\n\r\nV29ybGQ=\r\n--test--\r\n"
	if _, err := user.Append(inboxName,fixtureLiteral{strings.NewReader(raw)},&imap.AppendOptions{Time:time.Now()});err!=nil{t.Fatal(err)}
	mem:=imapmemserver.New()
	mem.AddUser(user)
	server:=imapserver.New(&imapserver.Options{NewSession:func(*imapserver.Conn)(imapserver.Session,*imapserver.GreetingData,error){return mem.NewSession(),nil,nil}})
	go func(){if err:=server.Serve(listener);err!=nil && !errors.Is(err,net.ErrClosed){t.Errorf("fixture: %v",err)}}()
	t.Cleanup(func(){_ = server.Close()})
	account,err:=store.AddIMAPAccount(ctx,fixtureConfig(listener))
	if err!=nil{t.Fatal(err)}
	credentials:=fixtureSecret{id:account,password:fixturePassword}
	if err:=store.syncInbox(ctx,account,credentials,roots);err!=nil{t.Fatal(err)}
	folder:=remoteFolderID(account,inboxName)
	page,err:=store.ListMessages(ctx,folder,0,20)
	if err!=nil || len(page.Messages)!=1{t.Fatalf("page: %+v %v",page,err)}
	ref:=contentRef{FolderID:folder,ID:page.Messages[0].ID}
	if err:=store.hydrateContent(ctx,folder,ref.ID,credentials,roots);err!=nil{t.Fatal(err)}
	status,err:=store.readContentStatus(ctx,ref)
	if err!=nil || !status.Hydrated || len(status.Attachments)!=2{t.Fatalf("status: %+v %v",status,err)}
	if err:=store.prepareAttachment(ctx,folder,ref.ID,"3",credentials,roots);err!=nil{t.Fatal(err)}
	var data []byte
	if err:=store.db.QueryRowContext(ctx,"SELECT content FROM message_attachments WHERE message_id=? AND section='3'",ref.ID).Scan(&data);err!=nil || !bytes.Equal(data,[]byte("World")){t.Fatalf("wrong attachment: %q %v",data,err)}
	if err:=store.prepareAttachment(ctx,folder,ref.ID,"1",credentials,roots);err==nil{t.Fatal("body downloaded as attachment")}
	if err:=store.syncInbox(ctx,account,credentials,roots);err!=nil{t.Fatal(err)}
	msg,err:=store.ReadMessage(ctx,folder,ref.ID)
	if err!=nil || !msg.Unread || msg.TextBody!="Hello reader"{t.Fatalf("hydrate changed flags/body: %+v %v",msg,err)}
	// Simulate an obsolete local mailbox generation; downloads must fail
	// before issuing a body fetch for a potentially recycled UID.
	if _,err:=store.db.ExecContext(ctx,"UPDATE folders SET uid_validity=CASE WHEN uid_validity=1 THEN 2 ELSE 1 END WHERE id=?",folder);err!=nil{t.Fatal(err)}
	if err:=store.prepareAttachment(ctx,folder,ref.ID,"2",credentials,roots);!errors.Is(err,ErrMessageStale){t.Fatalf("stale generation: %v",err)}
}
