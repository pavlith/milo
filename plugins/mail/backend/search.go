package backend

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// External-content FTS stores only the inverted index. The messages table
// remains authoritative, and all index mutations share its transaction.
const mailSearchMigration = `CREATE VIRTUAL TABLE mail_fts USING fts5(
	subject,sender,knowledge_recipients,knowledge_attachments,text_body,
	content='messages',content_rowid='id',tokenize='unicode61',prefix='2 3'
);
INSERT INTO mail_fts(mail_fts) VALUES('rebuild');
CREATE TRIGGER mail_fts_insert AFTER INSERT ON messages BEGIN
	INSERT INTO mail_fts(rowid,subject,sender,knowledge_recipients,knowledge_attachments,text_body)
	VALUES(new.id,new.subject,new.sender,new.knowledge_recipients,new.knowledge_attachments,new.text_body);
END;
CREATE TRIGGER mail_fts_delete AFTER DELETE ON messages BEGIN
	INSERT INTO mail_fts(mail_fts,rowid,subject,sender,knowledge_recipients,knowledge_attachments,text_body)
	VALUES('delete',old.id,old.subject,old.sender,old.knowledge_recipients,old.knowledge_attachments,old.text_body);
END;
CREATE TRIGGER mail_fts_update AFTER UPDATE OF subject,sender,knowledge_recipients,knowledge_attachments,text_body ON messages
WHEN old.subject<>new.subject OR old.sender<>new.sender OR old.knowledge_recipients<>new.knowledge_recipients
	OR old.knowledge_attachments<>new.knowledge_attachments OR old.text_body<>new.text_body BEGIN
	INSERT INTO mail_fts(mail_fts,rowid,subject,sender,knowledge_recipients,knowledge_attachments,text_body)
	VALUES('delete',old.id,old.subject,old.sender,old.knowledge_recipients,old.knowledge_attachments,old.text_body);
	INSERT INTO mail_fts(rowid,subject,sender,knowledge_recipients,knowledge_attachments,text_body)
	VALUES(new.id,new.subject,new.sender,new.knowledge_recipients,new.knowledge_attachments,new.text_body);
END;`

// Share Milo's Unicode word boundaries. Quoted terms with a generated
// prefix operator support incremental typing, not user-supplied FTS syntax.
func mailSearchExpression(query string) string {
	words := local.SearchWords(query)
	words = words[:min(len(words),16)]
	for i, word := range words {
		words[i] = "\"" + word + "\"*"
	}
	return strings.Join(words," AND ")
}

// Empty folder is reserved for the trusted Workbench provider; the public
// mailbox handler still requires a real folder or unified INBOX ID.
// Search pages resolve their existing row-ID cursor in the same ranked
// result set. A changed index can change relevance; revision refresh resets
// the list in the frontend.
func (s *Store) searchFullMail(ctx context.Context, folder string, beforeID int64, limit int, query string, unreadOnly, favoriteOnly bool) (Page,error) {
	page := Page{Messages: []MessageSummary{}}
	expression := mailSearchExpression(query)
	if expression == "" { return page,nil }
	scope := ""
	args := []any{expression}
	switch folder {
	case "":
	case unifiedInboxID:
		scope += " AND f.name='INBOX'"
	default:
		scope += " AND m.folder_id=?"
		args = append(args,folder)
	}
	if unreadOnly { scope += " AND m.unread=1" }
	if favoriteOnly { scope += " AND m.flagged=1" }
	// A materialized result computes BM25 once per matching message and
	// preserves the score of the cursor within the same SQL snapshot.
	sqlQuery := `WITH hits AS MATERIALIZED (
		SELECT m.id,m.received_at,bm25(mail_fts,5.0,3.0,2.0,2.0,1.0) AS score,
			snippet(mail_fts,-1,'','',' … ',16) AS preview
		FROM mail_fts JOIN messages m ON m.id=mail_fts.rowid
		JOIN folders f ON f.id=m.folder_id
		WHERE mail_fts MATCH ?`+scope+`
	), cursor AS (SELECT score,received_at,id FROM hits WHERE id=?)
	SELECT m.id,m.folder_id,m.uid,m.subject,m.sender,m.received_at,m.unread,m.flagged,h.preview,a.address
	FROM hits h JOIN messages m ON m.id=h.id JOIN folders f ON f.id=m.folder_id
	JOIN accounts a ON a.id=f.account_id
	WHERE ?=0 OR (h.score,-h.received_at,-h.id)>(SELECT score,-received_at,-id FROM cursor)
	ORDER BY h.score,h.received_at DESC,h.id DESC LIMIT ?`
	args=append(args,beforeID,beforeID,limit+1)
	rows,err:=s.db.QueryContext(ctx,sqlQuery,args...)
	if err!=nil{return page,err}
	defer rows.Close()
	for rows.Next(){
		var m MessageSummary
		if err:=rows.Scan(&m.ID,&m.FolderID,&m.UID,&m.Subject,&m.From,&m.ReceivedAt,&m.Unread,&m.Flagged,&m.Preview,&m.AccountAddress);err!=nil{return page,err}
		if len(page.Messages)==limit{
			page.NextBeforeID=page.Messages[len(page.Messages)-1].ID
			break
		}
		m.Preview=boundedUTF8(strings.Join(strings.Fields(m.Preview)," "),240)
		if folder!="" && folder!=unifiedInboxID { m.AccountAddress="" }
		page.Messages=append(page.Messages,m)
	}
	return page,rows.Err()
}

// Workbench uses the existing plugin search contract. Return only the
// canonical message reference, title and navigation action, not private
// body snippets. Graph content retrieval remains independently authorized.
func workbenchMailSearch(current func()(*Store,error))func(context.Context,protocol.Query)([]protocol.Result,error){
	return func(ctx context.Context,q protocol.Query)([]protocol.Result,error){
		result:=[]protocol.Result{}
		if q.Limit<1 || len(q.Query)>1024{return nil,invalidInput()}
		if strings.TrimSpace(q.Query)=="" {return result,nil}
		s,err:=current()
		if err!=nil{return nil,err}
		page,err:=s.searchFullMail(ctx,"",0,min(q.Limit,25),q.Query,false,false)
		if err!=nil{return nil,err}
		for _,m:=range page.Messages{
			id:=strconv.FormatInt(m.ID,10)
			ref:=protocol.ResourceRef{Owner:ID,Type:"message",ID:id}
			resource,err:=json.Marshal([]any{m.FolderID,m.ID})
			if err!=nil{return nil,err}
			title:=strings.TrimSpace(mailHeader(m.Subject))
			if title==""{title="—"}
			result=append(result,protocol.Result{ID:id,Title:title,Resource:ref.URI(),
				Action:&protocol.Reference{ID:ID+".open-message",Args:map[string]string{"resource":string(resource)}}})
		}
		return result,nil
	}
}
