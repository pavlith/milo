package local

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// IndexJournalSchema is a coalescing durable journal for a provider with
// one resource type. The owning plugin appends domain-specific triggers
// and backfill in its migration transaction.
const IndexJournalSchema = `
CREATE TABLE knowledge_index_epoch(epoch TEXT NOT NULL);
INSERT INTO knowledge_index_epoch VALUES(lower(hex(randomblob(16))));
CREATE TABLE knowledge_index_changes(
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,
 resource_id TEXT NOT NULL UNIQUE
);
`

// ReadIndexChanges reads only identifiers, never domain payloads. The
// caller supplies the compile-time owner/type of its own feed.
func ReadIndexChanges(ctx context.Context, db *sql.DB, owner, kind string, input json.RawMessage) (protocol.IntegrationResult,error) {
	var req protocol.IndexChangesRequest
	if protocol.Decode(input,&req)!=nil || !req.Valid() {
		return protocol.IntegrationResult{},Invalid()
	}
	tx,err:=db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
	if err!=nil{return protocol.IntegrationResult{},err}
	defer tx.Rollback()
	page:=protocol.IndexChangesPage{Items:[]protocol.IndexChange{}}
	if err:=tx.QueryRowContext(ctx,"SELECT epoch FROM knowledge_index_epoch").Scan(&page.Epoch);err!=nil{
		return protocol.IntegrationResult{},err
	}
	after:=req.After
	if req.Epoch!=page.Epoch{after=0}
	rows,err:=tx.QueryContext(ctx,`SELECT sequence,resource_id FROM knowledge_index_changes
 WHERE sequence>? ORDER BY sequence LIMIT ?`,after,protocol.MaxIndexChanges)
	if err!=nil{return protocol.IntegrationResult{},err}
	defer rows.Close()
	for rows.Next(){
		item:=protocol.IndexChange{Ref:protocol.ResourceRef{Owner:owner,Type:kind}}
		if err:=rows.Scan(&item.Sequence,&item.Ref.ID);err!=nil{return protocol.IntegrationResult{},err}
		page.Items=append(page.Items,item)
	}
	if err:=rows.Err();err!=nil{return protocol.IntegrationResult{},err}
	if !page.ValidFor(owner,req){return protocol.IntegrationResult{},Invalid()}
	value,err:=json.Marshal(page)
	return protocol.IntegrationResult{Value:value},err
}
