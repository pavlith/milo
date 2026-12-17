package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/emersion/go-imap/v2"
)

const responseMigration = `ALTER TABLE message_mime ADD COLUMN response_headers TEXT NOT NULL DEFAULT '';
CREATE TABLE draft_responses (
	draft_id TEXT PRIMARY KEY NOT NULL REFERENCES mail_drafts(id) ON DELETE CASCADE,
	account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
	source_message_id INTEGER NOT NULL,
	mode TEXT NOT NULL CHECK(mode IN ('reply','reply-all','forward')),
	in_reply_to TEXT NOT NULL,
	references_json TEXT NOT NULL,
	quote_partial INTEGER NOT NULL CHECK(quote_partial IN (0,1)),
	attachments_omitted INTEGER NOT NULL CHECK(attachments_omitted IN (0,1))
);`

const maxResponseAddresses = 50
const maxQuotedBytes = 3500

var errResponseHeaders = errors.New("load original message headers before replying")

// Private structured envelope projection. Bcc is intentionally not captured.
type responseHeaders struct {
	Available bool `json:"available"`
	From []string `json:"from"`
	ReplyTo []string `json:"replyTo"`
	To []string `json:"to"`
	Cc []string `json:"cc"`
}

func captureResponseHeaders(e *imap.Envelope) responseHeaders {
	result:=responseHeaders{}
	if e==nil{return result}
	count:=0
	valid:=true
	group:=func(addresses []imap.Address)[]string{
		var values []string
		for _,address:=range addresses{
			// IMAP group start/end markers have no host.
			if address.Host==""{continue}
			value:=address.Addr()
			parsed,err:=mail.ParseAddress(value)
			if err!=nil||parsed.Address!=value||!validEnvelopeAddress(value){valid=false;continue}
			count++
			if count>maxResponseAddresses{valid=false;break}
			values=append(values,value)
		}
		return values
	}
	result.From=group(e.From)
	result.ReplyTo=group(e.ReplyTo)
	result.To=group(e.To)
	result.Cc=group(e.Cc)
	result.Available=valid && (len(result.From)>0||len(result.ReplyTo)>0)
	return result
}

type draftResponse struct {
	Mode string `json:"mode"`
	SourceID int64 `json:"sourceId"`
	InReplyTo string `json:"-"`
	References []string `json:"-"`
	QuotePartial bool `json:"quotePartial"`
	AttachmentsOmitted bool `json:"attachmentsOmitted"`
}

func(s *Store) readDraftResponse(ctx context.Context,id string)(*draftResponse,error){
	var r draftResponse
	var refs string
	err:=s.db.QueryRowContext(ctx,`SELECT mode,source_message_id,in_reply_to,references_json,quote_partial,attachments_omitted
		FROM draft_responses WHERE draft_id=?`,id).Scan(&r.Mode,&r.SourceID,&r.InReplyTo,&refs,&r.QuotePartial,&r.AttachmentsOmitted)
	if errors.Is(err,sql.ErrNoRows){return nil,nil}
	if err!=nil{return nil,err}
	if err:=json.Unmarshal([]byte(refs),&r.References);err!=nil{return nil,err}
	return &r,nil
}

// Exact address deduplication (domain case-folded); the configured address
// is excluded case-insensitively to avoid copying oneself on a reply.
func responseRecipients(h responseHeaders,self,mode string)(string,string,error){
	if mode=="forward"{return "","",nil}
	if !h.Available{return "","",errResponseHeaders}
	seen:=map[string]bool{}
	add:=func(values []string)[]string{
		var out []string
		for _,value:=range values{
			if !validEnvelopeAddress(value)||strings.EqualFold(value,self){continue}
			key:=recipientKey(value)
			if seen[key]{continue}
			seen[key]=true
			out=append(out,(&mail.Address{Address:value}).String())
		}
		return out
	}
	primary:=h.ReplyTo
	if len(primary)==0{primary=h.From}
	to:=add(primary)
	// Replying to a message sent by this account: select the original To.
	if len(to)==0{to=add(h.To)}
	var cc []string
	if mode=="reply-all"{
		cc=append(add(h.To),add(h.Cc)...)
	}
	if len(to)==0 && len(cc)>0{to,cc=cc,nil}
	if len(to)==0{return "","",errResponseHeaders}
	toText,ccText:=strings.Join(to,", "),strings.Join(cc,", ")
	// Never silently omit recipients when the draft contract cannot fit.
	if len(toText)>512||len(ccText)>512{return "","",ErrSMTPConfig}
	return toText,ccText,nil
}

// Conservative ASCII dot-atom IDs only. Unusual or malformed identifiers
// may still be local thread hints, but must not be emitted as SMTP headers.
var threadIDPattern=regexp.MustCompile("^[A-Za-z0-9!#$%&'*+/=?^_`{|}~-]+(?:\\.[A-Za-z0-9!#$%&'*+/=?^_`{|}~-]+)*@[A-Za-z0-9-]+(?:\\.[A-Za-z0-9-]+)*$")
func outgoingThreadID(value string)string{
	value=cleanMessageIdentifier(value)
	if len(value)>200||!threadIDPattern.MatchString(value){return ""}
	return value
}

func responseThread(parent string,refs []string)(string,[]string){
	parent=outgoingThreadID(parent)
	if parent==""{return "",nil}
	var result []string
	seen:=map[string]bool{}
	for _,ref:=range refs{
		id:=outgoingThreadID(ref)
		if id!=""&&id!=parent&&!seen[id]{seen[id]=true;result=append(result,id)}
	}
	// Keep the root and most recent ancestry, bounded for SMTP.
	if len(result)>14{result=append(result[:1],result[len(result)-13:]...)}
	return parent,append(result,parent)
}

func responseSubject(subject,mode string)string{
	subject=strings.TrimSpace(strings.Map(func(r rune)rune{if unicode.IsControl(r){return ' '};return r},subject))
	prefix:="Re: "
	if mode=="forward"{prefix="Fwd: "}
	lower:=strings.ToLower(subject)
	if mode=="forward"&&(strings.HasPrefix(lower,"fwd:")||strings.HasPrefix(lower,"fw:"))||
		mode!="forward"&&strings.HasPrefix(lower,"re:"){prefix=""}
	return boundedUTF8(prefix+subject,512)
}

func quotedResponse(body,sender,subject string,received int64,partial bool)(string,bool){
	body=strings.ReplaceAll(strings.ReplaceAll(body,"\r\n","\n"),"\r","\n")
	body=strings.Map(func(r rune)rune{if unicode.IsControl(r)&&r!='\n'&&r!='\t'{return ' '};return r},body)
	header:="\n\n> From: "+mailHeader(sender)+"\n> Date: "+time.Unix(received,0).UTC().Format(time.RFC1123Z)+"\n> Subject: "+mailHeader(subject)+"\n>\n"
	quote:=header+"> "+strings.ReplaceAll(body,"\n","\n> ")
	if len(quote)>maxQuotedBytes{quote=boundedUTF8(quote,maxQuotedBytes);partial=true}
	if partial{quote+="\n> […]"}
	return quote,partial
}

func(s *Store) createResponseDraft(ctx context.Context,ref contentRef,id,mode string)error{
	if !ref.valid()||id==""||len(id)>64||strings.ContainsFunc(id,unicode.IsControl)||
		(mode!="reply"&&mode!="reply-all"&&mode!="forward"){return invalidInput()}
	tx,err:=s.db.BeginTx(ctx,nil)
	if err!=nil{return err}
	defer tx.Rollback()
	var d Draft
	var sender,subject,body,html,headersJSON,parent,refsJSON,partsJSON,self string
	var received int64
	var partial,malformed,structureTruncated bool
	err=tx.QueryRowContext(ctx,`SELECT f.account_id,a.address,m.sender,m.subject,m.text_body,m.received_at,
		COALESCE(mm.html_preview,''),COALESCE(mm.response_headers,''),COALESCE(mm.message_identifier,''),
		COALESCE(mm.references_json,'[]'),COALESCE(mm.parts_json,'[]'),COALESCE(mm.partial,1),
		COALESCE(mm.malformed,0),COALESCE(mm.structure_truncated,1)
		FROM messages m JOIN folders f ON f.id=m.folder_id JOIN accounts a ON a.id=f.account_id
		JOIN imap_accounts i ON i.account_id=f.account_id LEFT JOIN message_mime mm ON mm.message_id=m.id
		WHERE m.id=? AND f.id=? AND i.reset_inbox=0`,ref.ID,ref.FolderID).
		Scan(&d.Account,&self,&sender,&subject,&body,&received,&html,&headersJSON,&parent,&refsJSON,&partsJSON,&partial,&malformed,&structureTruncated)
	if errors.Is(err,sql.ErrNoRows){return ErrMessageStale}
	if err!=nil{return err}
	var headers responseHeaders
	_ = json.Unmarshal([]byte(headersJSON),&headers)
	d.To,d.Cc,err=responseRecipients(headers,self,mode)
	if err!=nil{return err}
	if body==""&&html!=""&&!malformed{
		safe:=sanitizeMailHTML(html)
		body=safe.Text
		partial=partial||safe.Partial
	}
	d.ID,d.Subject=id,responseSubject(subject,mode)
	d.Body,partial=quotedResponse(body,sender,subject,received,partial||malformed)
	if !validDraft(d){return ErrSMTPConfig}
	var references []string
	_ = json.Unmarshal([]byte(refsJSON),&references)
	if mode=="forward"{parent,references="",nil}else{parent,references=responseThread(parent,references)}
	refs,err:=marshalMIMEList(references)
	if err!=nil{return err}
	var parts []mimePart
	attachmentsOmitted:=false
	if mode=="forward"{
		attachmentsOmitted=structureTruncated||json.Unmarshal([]byte(partsJSON),&parts)!=nil
		for _,part:=range parts{if part.Attachment{attachmentsOmitted=true;break}}
	}
	if _,err:=tx.ExecContext(ctx,`INSERT INTO mail_drafts(id,account_id,recipients,cc,bcc,subject,body,updated)
		VALUES(?,?,?,?,?,?,?,?)`,d.ID,d.Account,d.To,d.Cc,"",d.Subject,d.Body,time.Now().Unix());err!=nil{return err}
	if _,err:=tx.ExecContext(ctx,`INSERT INTO draft_responses(draft_id,account_id,source_message_id,mode,in_reply_to,references_json,quote_partial,attachments_omitted)
		VALUES(?,?,?,?,?,?,?,?)`,id,d.Account,ref.ID,mode,parent,refs,partial,attachmentsOmitted);err!=nil{return err}
	return tx.Commit()
}

func(j *accountJobs) responseDraft(current func()(*Store,error))func(context.Context,map[string]string)error{
	return func(ctx context.Context,args map[string]string)error{
		id,err:=strconv.ParseInt(args["id"],10,64)
		if err!=nil||len(args)!=4{return invalidInput()}
		s,err:=current()
		if err!=nil{return err}
		if err:=s.createResponseDraft(ctx,contentRef{FolderID:args["folderId"],ID:id},args["draftId"],args["mode"]);err!=nil{return err}
		j.changed()
		return nil
	}
}
