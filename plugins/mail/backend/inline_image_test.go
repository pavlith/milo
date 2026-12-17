package backend

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func inlineFixturePNG(t *testing.T) []byte {
	t.Helper()
	img:=image.NewNRGBA(image.Rect(0,0,20,10))
	img.Set(1,1,color.NRGBA{R:255,A:255})
	var buf bytes.Buffer
	if err:=png.Encode(&buf,img);err!=nil{t.Fatal(err)}
	return buf.Bytes()
}

func TestCIDProjectionNeverEmitsSourceURLs(t *testing.T){
	part:=mimePart{Section:"2.1",MediaType:"image/png",ContentID:"logo@example.invalid",Attachment:true,Inline:true,HasEncodedSize:true,EncodedSize:100}
	raw:=`<img src="cid:logo%40example.invalid" onerror="bad()" alt="Logo"><img src="https://tracker.invalid"><img src="data:image/png;base64,abc"><img src="cid:unknown">`
	got:=sanitizeMailHTMLWithCID(raw,[]mimePart{part})
	if len(got.InlineSections)!=1 || got.InlineSections[0]!="2.1" || got.Images!=3 ||
		!strings.Contains(got.HTML,`<span data-mail-inline="2.1"></span>`) || strings.Contains(got.HTML,"src=") || strings.Contains(got.HTML,"onerror"){
		t.Fatalf("unsafe CID projection: %+v",got)
	}
	duplicate:=part
	duplicate.Section="3"
	duplicate.MediaType="text/plain"
	got=sanitizeMailHTMLWithCID(raw,[]mimePart{part,duplicate})
	if len(got.InlineSections)!=0 || got.Images!=4{t.Fatalf("ambiguous CID: %+v",got)}
	part.MediaType="image/svg+xml"
	if got:=sanitizeMailHTMLWithCID(raw,[]mimePart{part});len(got.InlineSections)!=0{t.Fatal("SVG allowed")}
}

func TestInlineRasterAndMessageScope(t *testing.T){
	ctx:=t.Context()
	s,err:=Open(ctx,t.TempDir());if err!=nil{t.Fatal(err)}
	defer s.Close()
	account,err:=s.AddIMAPAccount(ctx,IMAPConfig{Address:"test@example.invalid",Host:"mail.example.invalid",Username:"test",Port:993})
	if err!=nil{t.Fatal(err)}
	data:=inlineFixturePNG(t)
	if _,err:=inlinePNG(data,"image/jpeg");err==nil{t.Fatal("mismatched media accepted")}
	if _,err:=inlinePNG([]byte("<svg/>"),"image/png");err==nil{t.Fatal("non-raster accepted")}
	part:=mimePart{Section:"2",MediaType:"image/png",ContentID:"logo",Attachment:true,Inline:true,HasEncodedSize:true,EncodedSize:uint32(len(data))}
	details:=&mimeDetails{HTML:`<img src="cid:logo">`,Parts:[]mimePart{part},BodyAvailable:true}
	if err:=s.saveInbox(ctx,account,inboxSnapshot{uidValidity:42,messages:[]Message{{MessageSummary:MessageSummary{UID:1},mime:details}}});err!=nil{t.Fatal(err)}
	folder:=remoteFolderID(account,inboxName)
	page,err:=s.ListMessages(ctx,folder,0,20);if err!=nil || len(page.Messages)!=1{t.Fatalf("page: %+v %v",page,err)}
	id:=page.Messages[0].ID
	req:=inlineImageRequest{contentRef:contentRef{FolderID:folder,ID:id},Section:"2"}
	if reply,err:=s.readInlineImage(ctx,req);err!=nil || reply!=nil{t.Fatalf("cache miss: %+v %v",reply,err)}
	if err:=s.cacheAttachment(ctx,folder,id,part,data);err!=nil{t.Fatal(err)}
	raw,_:=json.Marshal(req)
	reply,err:=inlineImageData(func()(*Store,error){return s,nil})(ctx,raw)
	if err!=nil || reply==nil{t.Fatalf("inline reply: %+v %v",reply,err)}
	block:=reply.(*inlineImageReply)
	decoded,err:=base64.StdEncoding.DecodeString(block.Data)
	if err!=nil{t.Fatal(err)}
	if _,err:=png.Decode(bytes.NewReader(decoded));err!=nil{t.Fatal(err)}
	msg,err:=s.ReadMessage(ctx,folder,id)
	if err!=nil || len(msg.InlineImages)!=1 || !strings.Contains(msg.HTMLBody,"data-mail-inline") || strings.Contains(msg.HTMLBody,"cid:"){t.Fatalf("message: %+v %v",msg,err)}
	req.FolderID="other"
	if reply,err:=s.readInlineImage(ctx,req);err!=nil || reply!=nil{t.Fatalf("cross-folder data: %+v %v",reply,err)}
	req.FolderID=folder
	if _,err:=s.db.ExecContext(ctx,"UPDATE message_mime SET html_preview='<p>no image</p>' WHERE message_id=?",id);err!=nil{t.Fatal(err)}
	if reply,err:=s.readInlineImage(ctx,req);err!=nil || reply!=nil{t.Fatalf("unreferenced data: %+v %v",reply,err)}
}
