package backend

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestOutgoingAttachmentStageAndMIME(t *testing.T){
	ctx:=t.Context()
	dir:=t.TempDir()
	s,err:=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	if err:=s.SeedDemo(ctx);err!=nil{t.Fatal(err)}
	d:=Draft{ID:"outgoing",Account:demoAccount,To:"a@example.invalid",Subject:"Test",Body:"Hello"}
	if err:=s.saveDraft(ctx,d);err!=nil{t.Fatal(err)}
	d,err=s.draft(ctx,d.ID);if err!=nil{t.Fatal(err)}
	data:=bytes.Repeat([]byte{0,255,42},1600)
	token:=strings.Repeat("a",32)
	req:=draftImport{DraftID:d.ID,Version:d.Version,File:protocol.ResourceFileImportRequest{Phase:"begin",Token:token,Kind:"file",Name:"Отчёт.pdf",MIME:"application/pdf",Size:len(data)}}
	if err:=s.importDraftAttachment(ctx,req);err!=nil{t.Fatal(err)}
	if err:=s.beginSubmission(ctx,d,"pending@milo.local");err==nil{t.Fatal("pending attachment submission accepted")}
	req.File=protocol.ResourceFileImportRequest{Phase:"finish",Token:token}
	if err:=s.importDraftAttachment(ctx,req);err==nil{t.Fatal("incomplete upload accepted")}
	for offset:=0;offset<len(data);offset+=protocol.ResourceImportChunkBytes{
		req.File=protocol.ResourceFileImportRequest{Phase:"write",Token:token,Offset:offset,Data:base64.StdEncoding.EncodeToString(data[offset:min(offset+protocol.ResourceImportChunkBytes,len(data))])}
		if err:=s.importDraftAttachment(ctx,req);err!=nil{t.Fatal(err)}
		if err:=s.importDraftAttachment(ctx,req);err==nil{t.Fatal("duplicate chunk accepted")}
	}
	req.File=protocol.ResourceFileImportRequest{Phase:"finish",Token:token}
	if err:=s.importDraftAttachment(ctx,req);err!=nil{t.Fatal(err)}
	if err:=s.beginSubmission(ctx,d,"stale@milo.local");err==nil{t.Fatal("stale draft version accepted")}
	if err:=s.Close();err!=nil{t.Fatal(err)}
	s,err=Open(ctx,dir);if err!=nil{t.Fatal(err)}
	defer s.Close()
	d,err=s.draft(ctx,d.ID);if err!=nil{t.Fatal(err)}
	d.attachments,err=s.outgoingAttachments(ctx,d.ID)
	if err!=nil||len(d.attachments)!=1||!bytes.Equal(d.attachments[0].Data,data){t.Fatalf("attachment persistence: %v",err)}
	_,raw,err:=prepareSubmission(d,"sender@example.invalid","test@milo.local",time.Now())
	if err!=nil{t.Fatal(err)}
	message,err:=mail.ReadMessage(bytes.NewReader(raw));if err!=nil{t.Fatal(err)}
	media,params,err:=mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err!=nil||media!="multipart/mixed"{t.Fatalf("MIME: %q %v",media,err)}
	reader:=multipart.NewReader(message.Body,params["boundary"])
	if _,err:=reader.NextPart();err!=nil{t.Fatal(err)}
	part,err:=reader.NextPart();if err!=nil{t.Fatal(err)}
	if part.FileName()!="Отчёт.pdf"||part.Header.Get("Content-Transfer-Encoding")!="base64"{t.Fatalf("headers: %+v",part.Header)}
	encoded,err:=io.ReadAll(part);if err!=nil{t.Fatal(err)}
	for _,line:=range strings.Split(string(encoded),"\r\n"){if len(line)>76{t.Fatal("overlong base64 line")}}
	got,err:=io.ReadAll(base64.NewDecoder(base64.StdEncoding,bytes.NewReader(encoded)))
	if err!=nil||!bytes.Equal(got,data){t.Fatalf("MIME data mismatch: %v",err)}
	if _,err:=reader.NextPart();!errors.Is(err,io.EOF){t.Fatalf("unexpected extra part: %v",err)}
	if err:=s.editDraftAttachment(ctx,draftAttachmentEdit{DraftID:d.ID,Version:d.Version,Operation:"remove",ID:token});err!=nil{t.Fatal(err)}
	if items,err:=s.outgoingAttachments(ctx,d.ID);err!=nil||len(items)!=0{t.Fatalf("remove: %v",err)}
}

func TestDraftAttachmentRejectsWrongScope(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer s.Close()
	if err:=s.SeedDemo(ctx);err!=nil{t.Fatal(err)}
	for _,id:=range []string{"a","b"}{
		if err:=s.saveDraft(ctx,Draft{ID:id,Account:demoAccount,To:"a@example.invalid"});err!=nil{t.Fatal(err)}
	}
	token:=strings.Repeat("b",32)
	req:=draftImport{DraftID:"a",Version:1,File:protocol.ResourceFileImportRequest{Phase:"begin",Token:token,Kind:"file",Name:"a.bin",MIME:"application/octet-stream",Size:1}}
	if err:=s.importDraftAttachment(ctx,req);err!=nil{t.Fatal(err)}
	req.DraftID="b"
	req.File=protocol.ResourceFileImportRequest{Phase:"write",Token:token,Data:"YQ=="}
	if err:=s.importDraftAttachment(ctx,req);err==nil{t.Fatal("cross-draft write accepted")}
	req.DraftID="a"
	req.File=protocol.ResourceFileImportRequest{Phase:"cancel",Token:token}
	if err:=s.importDraftAttachment(ctx,req);err!=nil{t.Fatal(err)}
	status,err:=s.draftAttachmentStatus(ctx,"a")
	if err!=nil||status.Pending||len(status.Items)!=0{t.Fatalf("cancel: %+v %v",status,err)}
}
