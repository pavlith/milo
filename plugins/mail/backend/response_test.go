package backend

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
)

func TestResponseRecipientsAndThreadHeaders(t *testing.T){
	h:=captureResponseHeaders(&imap.Envelope{
		From:[]imap.Address{{Mailbox:"sender",Host:"example.invalid"}},
		ReplyTo:[]imap.Address{{Mailbox:"reply",Host:"example.invalid"}},
		To:[]imap.Address{{Mailbox:"self",Host:"example.invalid"},{Mailbox:"other",Host:"example.invalid"}},
		Cc:[]imap.Address{{Mailbox:"other",Host:"EXAMPLE.invalid"},{Mailbox:"copy",Host:"example.invalid"}},
		Bcc:[]imap.Address{{Mailbox:"secret",Host:"example.invalid"}},
	})
	to,cc,err:=responseRecipients(h,"self@example.invalid","reply-all")
	if err!=nil||!strings.Contains(to,"reply@example.invalid")||!strings.Contains(cc,"other@example.invalid")||
		!strings.Contains(cc,"copy@example.invalid")||strings.Count(strings.ToLower(cc),"other@example.invalid")!=1||
		strings.Contains(to+cc,"self@")||strings.Contains(to+cc,"secret@")||strings.Contains(to,"sender@"){t.Fatalf("recipients: %q %q %v",to,cc,err)}
	to,cc,err=responseRecipients(h,"self@example.invalid","reply")
	if err!=nil||!strings.Contains(to,"reply@example.invalid")||cc!=""{t.Fatalf("reply: %q %q %v",to,cc,err)}
	if _,_,err:=responseRecipients(responseHeaders{},"self@example.invalid","reply");!errors.Is(err,errResponseHeaders){t.Fatalf("legacy reply: %v",err)}
	parent,refs:=responseThread("parent@example.invalid",[]string{"root@example.invalid","parent@example.invalid","bad\r\nBcc:secret","root@example.invalid"})
	if parent!="parent@example.invalid"||len(refs)!=2||refs[1]!=parent{t.Fatalf("thread: %q %v",parent,refs)}
	d:=Draft{ID:"test",Account:"account",To:to,Subject:"Re: Test",Body:"reply",Response:&draftResponse{Mode:"reply",InReplyTo:parent,References:refs}}
	_,raw,err:=prepareSubmission(d,"self@example.invalid","out@milo.local",time.Now())
	if err!=nil||!bytes.Contains(raw,[]byte("In-Reply-To: <parent@example.invalid>\r\n"))||
		!bytes.Contains(raw,[]byte("References: <root@example.invalid>\r\n <parent@example.invalid>"))||
		bytes.Contains(raw,[]byte("Bcc:")){t.Fatalf("headers: %s %v",raw,err)}
	d.Response.Mode="forward"
	_,raw,err=prepareSubmission(d,"self@example.invalid","out@milo.local",time.Now())
	if err!=nil||bytes.Contains(raw,[]byte("In-Reply-To:"))||bytes.Contains(raw,[]byte("References:")){t.Fatalf("forward threaded: %s %v",raw,err)}
}

func TestResponseDraftLifecycle(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer s.Close()
	account,err:=s.AddIMAPAccount(ctx,IMAPConfig{Address:"self@example.invalid",Host:"mail.example.invalid",Username:"self",Port:993});if err!=nil{t.Fatal(err)}
	other,err:=s.AddIMAPAccount(ctx,IMAPConfig{Address:"other@example.invalid",Host:"mail.example.invalid",Username:"other",Port:993});if err!=nil{t.Fatal(err)}
	headers:=responseHeaders{Available:true,From:[]string{"sender@example.invalid"},To:[]string{"self@example.invalid","copy@example.invalid"}}
	msg:=Message{MessageSummary:MessageSummary{UID:1,Subject:"Re: Test",From:"sender@example.invalid",ReceivedAt:1},TextBody:strings.Repeat("Привет\n",1000),
		mime:&mimeDetails{MessageIdentifier:"parent@example.invalid",References:[]string{"root@example.invalid"},ResponseHeaders:headers,Parts:[]mimePart{{Attachment:true}},BodyAvailable:true}}
	if err:=s.saveInbox(ctx,account,inboxSnapshot{uidValidity:42,messages:[]Message{msg}});err!=nil{t.Fatal(err)}
	folder:=remoteFolderID(account,inboxName)
	page,err:=s.ListMessages(ctx,folder,0,20);if err!=nil||len(page.Messages)!=1{t.Fatalf("page: %+v %v",page,err)}
	ref:=contentRef{FolderID:folder,ID:page.Messages[0].ID}
	if err:=s.createResponseDraft(ctx,ref,"reply","reply-all");err!=nil{t.Fatal(err)}
	d,err:=s.draft(ctx,"reply")
	if err!=nil||d.Response==nil||d.Response.Mode!="reply-all"||!d.Response.QuotePartial||d.Subject!="Re: Test"||
		!strings.Contains(d.Cc,"copy@example.invalid")||d.Bcc!=""||d.Account!=account||len(d.Body)>5000{t.Fatalf("draft: %+v %v",d,err)}
	d.Account=other
	if err:=s.saveDraft(ctx,d);err==nil{t.Fatal("cross-account reply edit accepted")}
	d.Account=account;d.Body="edited"
	if err:=s.saveDraft(ctx,d);err!=nil{t.Fatal(err)}
	if err:=s.createResponseDraft(ctx,ref,"forward","forward");err!=nil{t.Fatal(err)}
	f,err:=s.draft(ctx,"forward")
	if err!=nil||f.To!=""||f.Cc!=""||f.Response==nil||!f.Response.AttachmentsOmitted||f.Response.InReplyTo!=""{t.Fatalf("forward: %+v %v",f,err)}
	if err:=s.createResponseDraft(ctx,contentRef{FolderID:"wrong",ID:ref.ID},"bad","forward");!errors.Is(err,ErrMessageStale){t.Fatalf("wrong scope: %v",err)}
	if _,err:=s.db.ExecContext(ctx,"DELETE FROM messages WHERE id=?",ref.ID);err!=nil{t.Fatal(err)}
	d,err=s.draft(ctx,"reply")
	if err!=nil||d.Body!="edited"||d.Response==nil||d.Response.InReplyTo!="parent@example.invalid"{t.Fatalf("source deletion lost draft: %+v %v",d,err)}
}
