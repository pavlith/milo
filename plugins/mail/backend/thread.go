package backend

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// Index exact normalized threading hints. The identifier of a missing
// ancestor still links replies, without creating a fictitious message.
// Keys are owned by the MIME row and disappear on UID reset or expunge.
const threadingMigration = `CREATE TABLE message_thread_keys (
	message_id INTEGER NOT NULL REFERENCES message_mime(message_id) ON DELETE CASCADE,
	account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
	token TEXT NOT NULL CHECK(length(token) BETWEEN 1 AND 512),
	PRIMARY KEY(message_id,token)
);
CREATE INDEX message_thread_lookup ON message_thread_keys(account_id,token,message_id);
INSERT INTO message_thread_keys(message_id,account_id,token)
SELECT hints.message_id,f.account_id,hints.token
FROM (
	SELECT message_id,message_identifier AS token FROM message_mime
	UNION
	SELECT mm.message_id,j.value FROM message_mime mm,json_each(mm.in_reply_to) j WHERE j.type='text'
	UNION
	SELECT mm.message_id,j.value FROM message_mime mm,json_each(mm.references_json) j WHERE j.type='text'
) hints
JOIN messages m ON m.id=hints.message_id JOIN folders f ON f.id=m.folder_id
WHERE length(hints.token) BETWEEN 1 AND 512;
CREATE TRIGGER mail_thread_move AFTER UPDATE OF folder_id ON messages
BEGIN
	UPDATE message_thread_keys SET account_id=(SELECT account_id FROM folders WHERE id=NEW.folder_id)
	WHERE message_id=NEW.id;
END;`

const maxThreadMembers = 500
const threadPageSize = 20

func replaceThreadKeys(ctx context.Context, tx *sql.Tx, folder string, uid uint32, details mimeDetails) error {
	keys := []string{}
	seen := map[string]bool{}
	add := func(value string) {
		key := cleanMessageIdentifier(value)
		if key != "" && !seen[key] {
			seen[key] = true
			keys = append(keys,key)
		}
	}
	add(details.MessageIdentifier)
	for _, id := range boundedMessageIdentifiers(details.InReplyTo) {
		add(id)
	}
	for _, id := range boundedMessageIdentifiers(details.References) {
		add(id)
	}
	raw, err := json.Marshal(keys)
	if err != nil { return err }
	if _, err := tx.ExecContext(ctx, `DELETE FROM message_thread_keys
		WHERE message_id=(SELECT id FROM messages WHERE folder_id=? AND uid=?)`, folder, uid); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO message_thread_keys(message_id,account_id,token)
		SELECT m.id,f.account_id,j.value FROM messages m
		JOIN folders f ON f.id=m.folder_id CROSS JOIN json_each(?) j
		WHERE m.folder_id=? AND m.uid=?`, string(raw), folder, uid)
	return err
}

type threadRequest struct {
	contentRef
	BeforeID int64 `json:"beforeId"`
}

type threadMember struct {
	ID int64
	FolderID string
	FolderName string
	Subject string
	From string
	ReceivedAt int64
	Unread bool
}

type threadPage struct {
	Messages []threadMember
	Count int
	Unread int
	LastActivity int64
	NextBeforeID int64
	Partial bool
}

func threadData(current func() (*Store,error)) func(context.Context,json.RawMessage)(any,error) {
	return func(ctx context.Context, raw json.RawMessage)(any,error) {
		var req threadRequest
		if protocol.Decode(raw,&req)!=nil || !req.valid() || req.BeforeID<0 {
			return nil,invalidInput()
		}
		s,err:=current()
		if err!=nil {return nil,err}
		return s.readThread(ctx,req)
	}
}

// Use a bounded connected component of the indexed message/token graph.
// UNION visits a message once even for cycles. No subject-only heuristic,
// cross-account link, or remote request is involved. Thread pages use the
// existing local message identity; no unstable synthetic resource ID.
func (s *Store) readThread(ctx context.Context, req threadRequest)(threadPage,error) {
	page:=threadPage{Messages: []threadMember{}}
	rows,err:=s.db.QueryContext(ctx,`WITH RECURSIVE
		anchor(id,account) AS (
			SELECT m.id,f.account_id FROM messages m JOIN folders f ON f.id=m.folder_id
			LEFT JOIN imap_accounts a ON a.account_id=f.account_id
			WHERE m.id=? AND f.id=? AND COALESCE(a.reset_inbox,0)=0
		),
		connected(id) AS (
			SELECT id FROM anchor
			UNION
			SELECT other.message_id FROM connected c
			JOIN message_thread_keys own ON own.message_id=c.id
			JOIN anchor ON own.account_id=anchor.account
			JOIN message_thread_keys other ON other.account_id=anchor.account AND other.token=own.token
			ORDER BY 1 LIMIT ?
		)
		SELECT m.id,m.folder_id,substr(f.name,1,160),substr(m.subject,1,160),substr(m.sender,1,160),m.received_at,m.unread
		FROM connected c JOIN messages m ON m.id=c.id JOIN folders f ON f.id=m.folder_id
		JOIN anchor ON f.account_id=anchor.account
		ORDER BY m.received_at DESC,m.id DESC`,req.ID,req.FolderID,maxThreadMembers+1)
	if err!=nil{return page,err}
	defer rows.Close()
	members:=make([]threadMember,0,threadPageSize)
	for rows.Next(){
		var m threadMember
		if err:=rows.Scan(&m.ID,&m.FolderID,&m.FolderName,&m.Subject,&m.From,&m.ReceivedAt,&m.Unread);err!=nil{return page,err}
		m.FolderName=boundedUTF8(m.FolderName,160)
		m.Subject=boundedUTF8(m.Subject,160)
		m.From=boundedUTF8(m.From,160)
		members=append(members,m)
	}
	if err:=rows.Err();err!=nil{return page,err}
	if len(members)==0{return page,ErrMessageStale}
	// A partial component is explicitly flagged. Keep the anchor if it
	// happens to sort last, rather than silently dropping the open message.
	page.Partial=len(members)>maxThreadMembers
	page.Count=len(members)
	page.LastActivity=members[0].ReceivedAt
	start:=0
	found:=req.BeforeID==0
	for i,m:=range members{
		if m.Unread{page.Unread++}
		if m.ID==req.BeforeID{start=i+1;found=true}
	}
	if !found{return page,ErrMessageStale}
	end:=min(start+threadPageSize,len(members))
	page.Messages=append(page.Messages,members[start:end]...)
	if end<len(members){page.NextBeforeID=members[end-1].ID}
	return page,nil
}
