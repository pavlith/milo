package backend

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"mime"
	"mime/multipart"
	"net/textproto"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const outgoingAttachmentMigration = `CREATE TABLE draft_attachments (
	draft_id TEXT NOT NULL REFERENCES mail_drafts(id) ON DELETE CASCADE,
	id TEXT NOT NULL,
	name TEXT NOT NULL,
	media TEXT NOT NULL,
	size INTEGER NOT NULL CHECK(size BETWEEN 0 AND 1048576),
	received INTEGER NOT NULL DEFAULT 0 CHECK(received BETWEEN 0 AND size),
	ready INTEGER NOT NULL DEFAULT 0 CHECK(ready IN (0,1)),
	version INTEGER NOT NULL,
	created INTEGER NOT NULL,
	PRIMARY KEY(draft_id,id)
);
CREATE TABLE draft_attachment_chunks (
	draft_id TEXT NOT NULL,
	attachment_id TEXT NOT NULL,
	offset INTEGER NOT NULL,
	data BLOB NOT NULL,
	PRIMARY KEY(draft_id,attachment_id,offset),
	FOREIGN KEY(draft_id,attachment_id) REFERENCES draft_attachments(draft_id,id) ON DELETE CASCADE
);`

const maxOutgoingFiles=8
const maxOutgoingBytes=4*protocol.MaxResourceImportBytes

type draftAttachment struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Media string `json:"media"`
	Size int `json:"size"`
}

type outgoingAttachment struct {
	draftAttachment
	Data []byte
}

type forwardAttachment struct {
	Section string `json:"section"`
	Name string `json:"name"`
	Size int `json:"size"`
	Digest string `json:"digest"`
}

type draftAttachmentStatus struct {
	Items []draftAttachment `json:"items"`
	Original []forwardAttachment `json:"original"`
	Pending bool `json:"pending"`
}

type draftImport struct {
	DraftID string `json:"draftId"`
	Version int64 `json:"version"`
	File protocol.ResourceFileImportRequest `json:"file"`
}

func safeOutgoingMedia(value string)string{
	media,_,err:=mime.ParseMediaType(value)
	if err!=nil||len(media)>160||!strings.Contains(media,"/")||strings.HasPrefix(media,"multipart/")||strings.HasPrefix(media,"message/"){
		return "application/octet-stream"
	}
	return media
}

func checkEditableDraft(ctx context.Context,tx *sql.Tx,id string,version int64)error{
	var ok bool
	err:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM mail_drafts WHERE id=? AND version=? AND state='draft')",id,version).Scan(&ok)
	if err!=nil{return err}
	if !ok{return ErrSMTPConfig}
	return nil
}

func attachmentBudget(ctx context.Context,tx *sql.Tx,id string,size int)error{
	var count,total int
	if err:=tx.QueryRowContext(ctx,"SELECT COUNT(*),COALESCE(SUM(size),0) FROM draft_attachments WHERE draft_id=?",id).Scan(&count,&total);err!=nil{return err}
	if count>=maxOutgoingFiles||size<0||size>protocol.MaxResourceImportBytes||total+size>maxOutgoingBytes{return ErrMailContentLimit}
	return nil
}

func advanceAttachmentVersion(ctx context.Context,tx *sql.Tx,id string,version int64)error{
	res,err:=tx.ExecContext(ctx,"UPDATE mail_drafts SET version=version+1,updated=? WHERE id=? AND version=? AND state='draft'",time.Now().Unix(),id,version)
	if err!=nil{return err}
	if n,err:=res.RowsAffected();err!=nil||n!=1{return ErrSMTPConfig}
	return nil
}

func(s *Store) importDraftAttachment(ctx context.Context,req draftImport)error{
	q:=req.File
	if req.DraftID==""||len(req.DraftID)>64||req.Version<1||!q.Valid(){return invalidInput()}
	tx,err:=s.db.BeginTx(ctx,nil)
	if err!=nil{return err}
	defer tx.Rollback()
	if q.Phase=="cancel"{
		if _,err:=tx.ExecContext(ctx,"DELETE FROM draft_attachments WHERE draft_id=? AND id=? AND ready=0",req.DraftID,q.Token);err!=nil{return err}
		return tx.Commit()
	}
	if err:=checkEditableDraft(ctx,tx,req.DraftID,req.Version);err!=nil{return err}
	switch q.Phase{
	case "begin":
		// Expired or abandoned stages do not occupy a draft indefinitely.
		if _,err:=tx.ExecContext(ctx,"DELETE FROM draft_attachments WHERE draft_id=? AND ready=0 AND created<?",req.DraftID,time.Now().Add(-15*time.Minute).Unix());err!=nil{return err}
		var pending bool
		if err:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM draft_attachments WHERE draft_id=? AND ready=0)",req.DraftID).Scan(&pending);err!=nil{return err}
		if pending{return ErrSMTPConfig}
		if err:=attachmentBudget(ctx,tx,req.DraftID,q.Size);err!=nil{return err}
		_,err=tx.ExecContext(ctx,`INSERT INTO draft_attachments(draft_id,id,name,media,size,version,created)
			VALUES(?,?,?,?,?,?,?)`,req.DraftID,q.Token,q.Name,safeOutgoingMedia(q.MIME),q.Size,req.Version,time.Now().Unix())
	case "write":
		var size,received int
		if err:=tx.QueryRowContext(ctx,"SELECT size,received FROM draft_attachments WHERE draft_id=? AND id=? AND version=? AND ready=0",req.DraftID,q.Token,req.Version).Scan(&size,&received);err!=nil{return err}
		data,decodeErr:=base64.StdEncoding.Strict().DecodeString(q.Data)
		if decodeErr!=nil||q.Offset!=received||len(data)!=min(protocol.ResourceImportChunkBytes,size-received){return invalidInput()}
		if _,err:=tx.ExecContext(ctx,"INSERT INTO draft_attachment_chunks VALUES(?,?,?,?)",req.DraftID,q.Token,q.Offset,data);err!=nil{return err}
		_,err=tx.ExecContext(ctx,"UPDATE draft_attachments SET received=received+?,created=? WHERE draft_id=? AND id=?",len(data),time.Now().Unix(),req.DraftID,q.Token)
		if err!=nil{return err}
	case "finish":
		res,err:=tx.ExecContext(ctx,"UPDATE draft_attachments SET ready=1 WHERE draft_id=? AND id=? AND version=? AND ready=0 AND received=size",req.DraftID,q.Token,req.Version)
		if err!=nil{return err}
		if n,err:=res.RowsAffected();err!=nil||n!=1{return invalidInput()}
		if err:=advanceAttachmentVersion(ctx,tx,req.DraftID,req.Version);err!=nil{return err}
	default:return invalidInput()
	}
	if err!=nil{return err}
	return tx.Commit()
}

type draftAttachmentEdit struct{
	DraftID string `json:"draftId"`
	Version int64 `json:"version"`
	Operation string `json:"operation"`
	ID string `json:"id"`
	Section string `json:"section"`
	Digest string `json:"digest"`
}

func(s *Store) editDraftAttachment(ctx context.Context,req draftAttachmentEdit)error{
	if req.DraftID==""||len(req.DraftID)>64||req.Version<1{return invalidInput()}
	tx,err:=s.db.BeginTx(ctx,nil)
	if err!=nil{return err}
	defer tx.Rollback()
	if err:=checkEditableDraft(ctx,tx,req.DraftID,req.Version);err!=nil{return err}
	switch req.Operation{
	case "discard-pending":
		if _,err:=tx.ExecContext(ctx,"DELETE FROM draft_attachments WHERE draft_id=? AND ready=0",req.DraftID);err!=nil{return err}
	case "remove":
		res,err:=tx.ExecContext(ctx,"DELETE FROM draft_attachments WHERE draft_id=? AND id=? AND ready=1",req.DraftID,req.ID)
		if err!=nil{return err}
		if n,err:=res.RowsAffected();err!=nil||n!=1{return invalidInput()}
	case "forward":
		if _,ok:=parseMIMESection(req.Section);!ok{return invalidInput()}
		var name,media string
		var data []byte
		// Only the explicitly selected, cached original part of this forward
		// draft. The local message id is never supplied by the UI.
		err:=tx.QueryRowContext(ctx,`SELECT a.name,a.mime,a.content FROM draft_responses r
			JOIN mail_drafts d ON d.id=r.draft_id AND d.account_id=r.account_id
			JOIN messages m ON m.id=r.source_message_id JOIN folders f ON f.id=m.folder_id AND f.account_id=r.account_id
			JOIN imap_accounts i ON i.account_id=f.account_id AND i.reset_inbox=0
			JOIN message_attachments a ON a.message_id=m.id
			WHERE r.draft_id=? AND r.mode='forward' AND a.section=? AND a.digest=? AND length(a.content)<=?`,
			req.DraftID,req.Section,req.Digest,protocol.MaxResourceImportBytes).Scan(&name,&media,&data)
		if err!=nil{return ErrMessageStale}
		sum:=sha256.Sum256(data)
		if hex.EncodeToString(sum[:])!=req.Digest{return ErrMailContent}
		if err:=attachmentBudget(ctx,tx,req.DraftID,len(data));err!=nil{return err}
		id:=rand.Text()
		if _,err:=tx.ExecContext(ctx,`INSERT INTO draft_attachments(draft_id,id,name,media,size,received,ready,version,created)
			VALUES(?,?,?,?,?,?,1,?,?)`,req.DraftID,id,name,safeOutgoingMedia(media),len(data),len(data),req.Version,time.Now().Unix());err!=nil{return err}
		for offset:=0;offset<len(data);offset+=protocol.ResourceImportChunkBytes{
			if _,err:=tx.ExecContext(ctx,"INSERT INTO draft_attachment_chunks VALUES(?,?,?,?)",req.DraftID,id,offset,data[offset:min(offset+protocol.ResourceImportChunkBytes,len(data))]);err!=nil{return err}
		}
	default:return invalidInput()
	}
	if err:=advanceAttachmentVersion(ctx,tx,req.DraftID,req.Version);err!=nil{return err}
	return tx.Commit()
}

func(s *Store) draftAttachmentStatus(ctx context.Context,id string)(draftAttachmentStatus,error){
	status:=draftAttachmentStatus{Items:[]draftAttachment{},Original:[]forwardAttachment{}}
	rows,err:=s.db.QueryContext(ctx,"SELECT id,name,media,size,ready FROM draft_attachments WHERE draft_id=? ORDER BY created,id",id)
	if err!=nil{return status,err}
	for rows.Next(){
		var a draftAttachment
		var ready bool
		if err:=rows.Scan(&a.ID,&a.Name,&a.Media,&a.Size,&ready);err!=nil{rows.Close();return status,err}
		if ready{status.Items=append(status.Items,a)}else{status.Pending=true}
	}
	err=rows.Err();rows.Close();if err!=nil{return status,err}
	rows,err=s.db.QueryContext(ctx,`SELECT a.section,a.name,length(a.content),a.digest FROM draft_responses r
		JOIN mail_drafts d ON d.id=r.draft_id AND d.account_id=r.account_id
		JOIN messages m ON m.id=r.source_message_id JOIN folders f ON f.id=m.folder_id AND f.account_id=r.account_id
		JOIN imap_accounts i ON i.account_id=f.account_id AND i.reset_inbox=0
		JOIN message_attachments a ON a.message_id=m.id
		WHERE r.draft_id=? AND r.mode='forward' AND length(a.content)<=? ORDER BY a.section LIMIT 8`,id,protocol.MaxResourceImportBytes)
	if err!=nil{return status,err}
	defer rows.Close()
	for rows.Next(){
		var a forwardAttachment
		if err:=rows.Scan(&a.Section,&a.Name,&a.Size,&a.Digest);err!=nil{return status,err}
		status.Original=append(status.Original,a)
	}
	return status,rows.Err()
}

func(s *Store) outgoingAttachments(ctx context.Context,id string)([]outgoingAttachment,error){
	status,err:=s.draftAttachmentStatus(ctx,id)
	if err!=nil{return nil,err}
	if status.Pending||len(status.Items)>maxOutgoingFiles{return nil,ErrSMTPConfig}
	var result []outgoingAttachment
	total:=0
	for _,item:=range status.Items{
		total+=item.Size
		if total>maxOutgoingBytes||item.Size<0||item.Size>protocol.MaxResourceImportBytes{return nil,ErrMailContentLimit}
		rows,err:=s.db.QueryContext(ctx,"SELECT offset,data FROM draft_attachment_chunks WHERE draft_id=? AND attachment_id=? ORDER BY offset",id,item.ID)
		if err!=nil{return nil,err}
		data:=make([]byte,0,item.Size)
		for rows.Next(){
			var offset int
			var block []byte
			if err:=rows.Scan(&offset,&block);err!=nil{rows.Close();return nil,err}
			if offset!=len(data)||len(block)!=min(protocol.ResourceImportChunkBytes,item.Size-offset)||len(block)==0{rows.Close();return nil,ErrMailContent}
			data=append(data,block...)
		}
		err=rows.Err();rows.Close()
		if err!=nil{return nil,err}
		if len(data)!=item.Size{return nil,ErrMailContent}
		result=append(result,outgoingAttachment{draftAttachment:item,Data:data})
	}
	return result,nil
}

// Encode each 57-byte group to one RFC 2045 base64 line (76 characters).
// The current bounded SMTP builder buffers the final message; the encoder
// itself never makes an additional full base64 copy.
func writeOutgoingParts(mixed *multipart.Writer,items []outgoingAttachment)error{
	if len(items)>maxOutgoingFiles{return ErrMailContentLimit}
	total:=0
	for _,item:=range items{
		total+=len(item.Data)
		if len(item.Data)!=item.Size||item.Size>protocol.MaxResourceImportBytes||total>maxOutgoingBytes{return ErrMailContentLimit}
		disposition:=mime.FormatMediaType("attachment",map[string]string{"filename":item.Name})
		if disposition==""||strings.ContainsAny(disposition,"\r\n"){return ErrMailContent}
		part,err:=mixed.CreatePart(textproto.MIMEHeader{"Content-Type":{safeOutgoingMedia(item.Media)},"Content-Disposition":{disposition},"Content-Transfer-Encoding":{"base64"}})
		if err!=nil{return err}
		var line [78]byte
		for offset:=0;offset<len(item.Data);offset+=57{
			chunk:=item.Data[offset:min(offset+57,len(item.Data))]
			n:=base64.StdEncoding.EncodedLen(len(chunk))
			base64.StdEncoding.Encode(line[:n],chunk)
			line[n],line[n+1]='\r','\n'
			if _,err:=part.Write(line[:n+2]);err!=nil{return err}
		}
	}
	return nil
}

func(j *accountJobs) attachmentImport(current func()(*Store,error))func(context.Context,map[string]string)error{
	return func(ctx context.Context,args map[string]string)error{
		var req draftImport
		if local.DecodeActionJSON(args,"part",&req)!=nil{return invalidInput()}
		s,err:=current();if err!=nil{return err}
		if err:=s.importDraftAttachment(ctx,req);err!=nil{return err}
		if req.File.Phase=="finish"{j.changed()}
		return nil
	}
}
func(j *accountJobs) attachmentEdit(current func()(*Store,error))func(context.Context,map[string]string)error{
	return func(ctx context.Context,args map[string]string)error{
		var req draftAttachmentEdit
		if local.DecodeActionJSON(args,"part",&req)!=nil{return invalidInput()}
		s,err:=current();if err!=nil{return err}
		if err:=s.editDraftAttachment(ctx,req);err!=nil{return err}
		j.changed()
		return nil
	}
}
func draftAttachmentData(current func()(*Store,error))func(context.Context,json.RawMessage)(any,error){
	return func(ctx context.Context,raw json.RawMessage)(any,error){
		var req struct{ID string `json:"id"`}
		if protocol.Decode(raw,&req)!=nil||req.ID==""||len(req.ID)>64{return nil,invalidInput()}
		s,err:=current();if err!=nil{return nil,err}
		status,err:=s.draftAttachmentStatus(ctx,req.ID)
		if errors.Is(err,sql.ErrNoRows){return nil,ErrMessageStale}
		return status,err
	}
}
