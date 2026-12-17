package backend

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const contentMigration = `ALTER TABLE message_mime ADD COLUMN hydrated INTEGER NOT NULL DEFAULT 0 CHECK(hydrated IN (0,1));
CREATE TABLE message_attachments (
	message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
	section TEXT NOT NULL,
	name TEXT NOT NULL,
	mime TEXT NOT NULL,
	digest TEXT NOT NULL,
	content BLOB NOT NULL,
	cached_at INTEGER NOT NULL,
	PRIMARY KEY(message_id,section)
);`

const attachmentChunk = 32 << 10

type contentRef struct {
	FolderID string `json:"folderId"`
	ID int64 `json:"id"`
}

func (r contentRef) valid() bool {
	return r.ID > 0 && r.FolderID != "" && len(r.FolderID) <= 128
}

type attachmentEntry struct {
	Section string `json:"section"`
	Name string `json:"name"`
	MediaType string `json:"mediaType"`
	EncodedSize uint32 `json:"encodedSize"`
	Digest string `json:"digest,omitempty"`
	Size int `json:"size,omitempty"`
}

type messageContentStatus struct {
	Remote bool `json:"remote"`
	Hydrated bool `json:"hydrated"`
	Partial bool `json:"partial"`
	Attachments []attachmentEntry `json:"attachments"`
}

func attachmentName(part mimePart) string {
	name := strings.TrimSpace(boundedUTF8(strings.ReplaceAll(safeMIMEFilename(part.Filename), ":", "_"), 240))
	if name == "" || name == "." || name == ".." {
		return "attachment-"+part.Section
	}
	return name
}

func (s *Store) cacheAttachment(ctx context.Context, folder string, id int64, part mimePart, data []byte) error {
	if len(data) > maxAttachmentBytes {
		return ErrMailContentLimit
	}
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM messages WHERE id=? AND folder_id=?)", id, folder).Scan(&exists); err != nil || !exists {
		return ErrMessageStale
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO message_attachments(message_id,section,name,mime,digest,content,cached_at)
		VALUES(?,?,?,?,?,?,?) ON CONFLICT(message_id,section) DO UPDATE SET
		name=excluded.name,mime=excluded.mime,digest=excluded.digest,content=excluded.content,cached_at=excluded.cached_at`,
		id, part.Section, attachmentName(part), part.MediaType, digest, data, time.Now().UnixNano()); err != nil {
		return err
	}
	// Bound persistent cache, evict oldest first. Message rows and MIME
	// metadata are never evicted by the attachment budget.
	if _, err := tx.ExecContext(ctx, `DELETE FROM message_attachments WHERE rowid IN (
		SELECT rowid FROM (SELECT rowid,SUM(length(content)) OVER (ORDER BY
			CASE WHEN message_id=? AND section=? THEN 0 ELSE 1 END,cached_at DESC,rowid DESC) AS bytes
		FROM message_attachments) WHERE bytes>?)`, id, part.Section, maxAttachmentCacheBytes); err != nil {
		return err
	}
	return tx.Commit()
}

func contentStatus(current func() (*Store,error)) func(context.Context,json.RawMessage)(any,error) {
	return func(ctx context.Context, input json.RawMessage)(any,error) {
		var ref contentRef
		if protocol.Decode(input,&ref)!=nil || !ref.valid() {
			return nil,invalidInput()
		}
		s,err:=current()
		if err!=nil { return nil,err }
		return s.readContentStatus(ctx,ref)
	}
}

func (s *Store) readContentStatus(ctx context.Context, ref contentRef)(messageContentStatus,error) {
	result:=messageContentStatus{Attachments: []attachmentEntry{}}
	var partsJSON string
	err:=s.db.QueryRowContext(ctx,`SELECT i.account_id IS NOT NULL AND COALESCE(i.reset_inbox,0)=0,
		COALESCE(mm.hydrated,0),COALESCE(mm.partial,1),COALESCE(mm.parts_json,'[]')
		FROM messages m JOIN folders f ON f.id=m.folder_id
		LEFT JOIN imap_accounts i ON i.account_id=f.account_id
		LEFT JOIN message_mime mm ON mm.message_id=m.id WHERE m.id=? AND m.folder_id=?`,ref.ID,ref.FolderID).
		Scan(&result.Remote,&result.Hydrated,&result.Partial,&partsJSON)
	if err!=nil { return result,err }
	var parts []mimePart
	if err:=json.Unmarshal([]byte(partsJSON),&parts);err!=nil {return result,ErrMailContent}
	rows,err:=s.db.QueryContext(ctx,"SELECT section,digest,length(content) FROM message_attachments WHERE message_id=?",ref.ID)
	if err!=nil {return result,err}
	defer rows.Close()
	cached:=map[string]attachmentEntry{}
	for rows.Next(){
		var item attachmentEntry
		if err:=rows.Scan(&item.Section,&item.Digest,&item.Size);err!=nil{return result,err}
		cached[item.Section]=item
	}
	if err:=rows.Err();err!=nil{return result,err}
	for _,p:=range parts{
		if !p.Attachment || !p.HasEncodedSize {continue}
		item:=cached[p.Section]
		item.Section,item.Name,item.MediaType,item.EncodedSize=p.Section,attachmentName(p),p.MediaType,p.EncodedSize
		result.Attachments=append(result.Attachments,item)
		// Keep the owner-scoped status reply well below the transport limit.
		if len(result.Attachments)>=32 {break}
	}
	return result,nil
}

type attachmentFileOptions struct {
	Section string `json:"section"`
	Digest string `json:"digest"`
}

func decodeAttachmentRequest(input json.RawMessage)(contentRef,attachmentFileOptions,int,error){
	var req protocol.FileRequest
	var options attachmentFileOptions
	var ref contentRef
	var tuple []json.RawMessage
	if protocol.Decode(input,&req)!=nil || json.Unmarshal([]byte(req.Resource),&tuple)!=nil || len(tuple)!=2 ||
		json.Unmarshal(tuple[0],&ref.FolderID)!=nil || json.Unmarshal(tuple[1],&ref.ID)!=nil || !ref.valid() ||
		protocol.Decode(req.Options,&options)!=nil || req.Offset<0 || req.Offset>maxAttachmentBytes {
		return ref,options,0,invalidInput()
	}
	digest,err:=hex.DecodeString(options.Digest)
	if _,ok:=parseMIMESection(options.Section);!ok || err!=nil || len(digest)!=sha256.Size || hex.EncodeToString(digest)!=options.Digest {
		return ref,options,0,invalidInput()
	}
	return ref,options,req.Offset,nil
}

func attachmentFileInfo(current func()(*Store,error))func(context.Context,json.RawMessage)(any,error){
	return func(ctx context.Context,input json.RawMessage)(any,error){
		ref,options,offset,err:=decodeAttachmentRequest(input)
		if err!=nil || offset!=0{return nil,invalidInput()}
		s,err:=current();if err!=nil{return nil,err}
		var info protocol.FileInfo
		err=s.db.QueryRowContext(ctx,`SELECT a.name,length(a.content),a.mime FROM message_attachments a
			JOIN messages m ON m.id=a.message_id JOIN folders f ON f.id=m.folder_id
			JOIN imap_accounts i ON i.account_id=f.account_id
			WHERE a.message_id=? AND m.folder_id=? AND a.section=? AND a.digest=? AND i.reset_inbox=0`,
			ref.ID,ref.FolderID,options.Section,options.Digest).Scan(&info.Name,&info.Size,&info.MIME)
		if errors.Is(err,sql.ErrNoRows){return nil,ErrMessageStale}
		return info,err
	}
}

func attachmentFileRead(current func()(*Store,error))func(context.Context,json.RawMessage)(any,error){
	return func(ctx context.Context,input json.RawMessage)(any,error){
		ref,options,offset,err:=decodeAttachmentRequest(input)
		if err!=nil{return nil,err}
		s,err:=current();if err!=nil{return nil,err}
		var data []byte
		err=s.db.QueryRowContext(ctx,`SELECT substr(a.content,?,?) FROM message_attachments a
			JOIN messages m ON m.id=a.message_id JOIN folders f ON f.id=m.folder_id
			JOIN imap_accounts i ON i.account_id=f.account_id
			WHERE a.message_id=? AND m.folder_id=? AND a.section=? AND a.digest=? AND i.reset_inbox=0 AND length(a.content)>?`,
			offset+1,attachmentChunk,ref.ID,ref.FolderID,options.Section,options.Digest,offset).Scan(&data)
		if err!=nil{return nil,err}
		return protocol.FileBlock{Data:base64.StdEncoding.EncodeToString(data),Next:offset+len(data)},nil
	}
}
