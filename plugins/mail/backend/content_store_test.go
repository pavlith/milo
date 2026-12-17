package backend

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestAttachmentSectionAndDecoding(t *testing.T){
	for _,section:=range []string{"","0","01","1.*","1.-2","../file","129"}{
		if _,ok:=parseMIMESection(section);ok{t.Fatalf("invalid section accepted: %s",section)}
	}
	if p,ok:=parseMIMESection("1.2");!ok || len(p)!=2 || p[1]!=2{t.Fatal("valid section rejected")}
	for _,tc:=range []struct{raw,encoding,want string}{
		{"SGVsbG8=","base64","Hello"},{"caf=E9","quoted-printable","caf\xe9"},{"plain","7bit","plain"},
	}{
		got,err:=decodeAttachment([]byte(tc.raw),tc.encoding)
		if err!=nil || string(got)!=tc.want{t.Fatalf("decode: %q %v",got,err)}
	}
	if _,err:=decodeAttachment([]byte("bad"),"unknown");err==nil{t.Fatal("unknown encoding accepted")}
}

func TestAttachmentCacheAndExportScope(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer s.Close()
	account,err:=s.AddIMAPAccount(ctx,IMAPConfig{Address:"test@example.invalid",Host:"mail.example.invalid",Username:"test",Port:993})
	if err!=nil{t.Fatal(err)}
	part:=mimePart{Section:"2",Filename:"../test.bin",MediaType:"application/octet-stream",Attachment:true,HasEncodedSize:true,EncodedSize:40000}
	if err:=s.saveInbox(ctx,account,inboxSnapshot{uidValidity:42,messages:[]Message{{MessageSummary:MessageSummary{UID:1},mime:&mimeDetails{Parts:[]mimePart{part}}}}});err!=nil{t.Fatal(err)}
	folder:=remoteFolderID(account,inboxName)
	page,err:=s.ListMessages(ctx,folder,0,20);if err!=nil || len(page.Messages)!=1{t.Fatalf("page: %+v %v",page,err)}
	id:=page.Messages[0].ID
	content:=bytes.Repeat([]byte{123},40000)
	if err:=s.cacheAttachment(ctx,folder,id,part,content);err!=nil{t.Fatal(err)}
	status,err:=s.readContentStatus(ctx,contentRef{FolderID:folder,ID:id})
	if err!=nil || len(status.Attachments)!=1 || status.Attachments[0].Digest==""{t.Fatalf("status: %+v %v",status,err)}
	item:=status.Attachments[0]
	options,_:=json.Marshal(attachmentFileOptions{Section:part.Section,Digest:item.Digest})
	resource,_:=json.Marshal([]any{folder,id})
	request:=protocol.FileRequest{Resource:string(resource),Options:options}
	current:=func()(*Store,error){return s,nil}
	raw,_:=json.Marshal(request)
	info,err:=attachmentFileInfo(current)(ctx,raw)
	if err!=nil || info.(protocol.FileInfo).Name!="test.bin" || info.(protocol.FileInfo).Size!=len(content){t.Fatalf("info: %+v %v",info,err)}
	var output []byte
	for request.Offset<len(content){
		raw,_:=json.Marshal(request)
		reply,err:=attachmentFileRead(current)(ctx,raw);if err!=nil{t.Fatal(err)}
		block:=reply.(protocol.FileBlock)
		data,err:=base64.StdEncoding.DecodeString(block.Data);if err!=nil{t.Fatal(err)}
		output=append(output,data...)
		request.Offset=block.Next
	}
	if !bytes.Equal(output,content){t.Fatal("export content changed")}
	request.Resource=fmt.Sprintf("[\"other\",%d]",id);request.Offset=0
	raw,_=json.Marshal(request)
	if _,err:=attachmentFileInfo(current)(context.Background(),raw);err==nil{t.Fatal("cross-folder export accepted")}
	if err:=s.saveInbox(ctx,account,inboxSnapshot{uidValidity:43});err!=nil{t.Fatal(err)}
	var count int
	if err:=s.db.QueryRowContext(ctx,"SELECT count(*) FROM message_attachments").Scan(&count);err!=nil || count!=0{t.Fatalf("cache survived UID reset: %d %v",count,err)}
}
