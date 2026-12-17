package backend

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Both the record and body are independently versioned. A zero body revision
// means the caller observed an unmaterialized record.
type DuplicateRecordRequest struct {
	Ref
	RecordID string `json:"recordId"`
	RecordRevision int `json:"recordRevision"`
	DocumentRevision int `json:"documentRevision"`
	NewRecordID string `json:"newRecordId"`
	NewDocumentID string `json:"newDocumentId"`
	Title string `json:"title"`
}

type copyReferences struct {
	record, newRecord, document, newDocument string
	blocks map[string]string
}

func (r copyReferences) rewrite(uri string) string {
	ref,err:=protocol.ParseResourceRef(uri)
	if err!=nil||ref.Owner!=ID{return uri}
	switch ref.Type{
	case "record":
		if ref.ID==r.record&&r.record!=""{ref.ID=r.newRecord;return ref.URI()}
	case "document":
		if ref.ID==r.document&&r.document!=""{ref.ID=r.newDocument;return ref.URI()}
	case "block":
		if id:=r.blocks[ref.ID];id!=""{ref.ID=id;return ref.URI()}
	}
	return uri
}

// Allocate new identities before rewriting references, including forward
// references. Do not rewrite arbitrary strings, external resources or embeds.
func clonePageBody(raw json.RawMessage, refs *copyReferences)(json.RawMessage,[]blockEntry,error){
	envelope,err:=validatedContent(raw)
	if err!=nil{return nil,nil,err}
	refs.blocks=make(map[string]string)
	root:=envelope["content"].(map[string]any)
	var walk func(map[string]any,func(map[string]any)error)error
	walk=func(node map[string]any,visit func(map[string]any)error)error{
		if err:=visit(node);err!=nil{return err}
		children,_:=node["content"].([]any)
		for _,child:=range children{if err:=walk(child.(map[string]any),visit);err!=nil{return err}}
		return nil
	}
	err=walk(root,func(node map[string]any)error{
		attrs,_:=attributes(node)
		if old,ok:=attrs["blockId"].(string);ok{
			var value [16]byte
			if _,err:=rand.Read(value[:]);err!=nil{return err}
			id:=hex.EncodeToString(value[:])
			refs.blocks[old]=id
			attrs["blockId"]=id
		}
		return nil
	})
	if err!=nil{return nil,nil,err}
	err=walk(root,func(node map[string]any)error{
		attrs,_:=attributes(node)
		if node["type"]=="resourceReference"{
			if uri,ok:=attrs["uri"].(string);ok{attrs["uri"]=refs.rewrite(uri)}
		}
		marks,_:=node["marks"].([]any)
		for _,item:=range marks{
			mark:=item.(map[string]any)
			if mark["type"]!="link"{continue}
			a,_:=attributes(mark)
			if href,ok:=a["href"].(string);ok{a["href"]=refs.rewrite(href)}
		}
		return nil
	})
	if err!=nil{return nil,nil,err}
	body,err:=json.Marshal(envelope)
	if err!=nil{return nil,nil,err}
	return prepareBlocks(body,true)
}

func (s *Store) DuplicateRecord(ctx context.Context,req DuplicateRecordRequest)error{
	title:=strings.TrimSpace(req.Title)
	if !validCollectionRevision(req.Ref)||!local.ValidID(req.RecordID)||req.RecordRevision<1||
		!validSaveHeader(Ref{ID:req.NewRecordID},title)||req.NewRecordID==req.RecordID||
		!local.ValidID(req.NewDocumentID)||req.DocumentRevision<0{return local.Invalid()}
	return local.Transaction(ctx,s.DB,func(tx *sql.Tx)error{
		if err:=bumpCollection(ctx,tx,req.Ref);err!=nil{return err}
		var sourceDocument,raw,binding string
		var documentRevision int
		if err:=tx.QueryRowContext(ctx,`SELECT coalesce(p.document_id,''),coalesce(d.content,''),coalesce(d.revision,0),coalesce(r.block_id,'')
 FROM collection_records r LEFT JOIN record_pages p ON p.record_id=r.id
 LEFT JOIN documents d ON d.id=p.document_id AND d.deleted=0
 WHERE r.collection_id=? AND r.id=? AND r.revision=? AND r.deleted=0`,req.ID,req.RecordID,req.RecordRevision).
			Scan(&sourceDocument,&raw,&documentRevision,&binding);err!=nil{return err}
		if documentRevision!=req.DocumentRevision||(sourceDocument!=""&&documentRevision==0){return local.Unavailable()}
		var count int
		if err:=tx.QueryRowContext(ctx,"SELECT count(*) FROM collection_records WHERE collection_id=? AND deleted=0",req.ID).Scan(&count);err!=nil{return err}
		if count>=maxCollectionRecords{return local.Invalid()}
		refs:=copyReferences{record:req.RecordID,newRecord:req.NewRecordID,document:sourceDocument,newDocument:req.NewDocumentID}
		if sourceDocument!=""{
			body,entries,err:=clonePageBody(json.RawMessage(raw),&refs)
			if err!=nil{return err}
			if err:=insertDocument(ctx,tx,req.NewDocumentID,title,body);err!=nil{return err}
			if err:=replaceBlocks(ctx,tx,req.NewDocumentID,entries);err!=nil{return err}
		}
		now:=time.Now().UnixMilli()
		// The collection's external block binding is exclusive. Copy only a
		// binding to an internal block that has received a new identity.
		if err:=local.Changed(tx.ExecContext(ctx,`INSERT INTO collection_records(id,collection_id,title,title_key,block_id,revision,created,updated)
 VALUES(?,?,?,?,nullif(?,''),1,?,?) ON CONFLICT(id) DO NOTHING`,req.NewRecordID,req.ID,title,strings.ToLower(title),refs.blocks[binding],now,now));err!=nil{return err}
		if sourceDocument!=""{
			if _,err:=tx.ExecContext(ctx,"INSERT INTO record_pages(record_id,document_id) VALUES(?,?)",req.NewRecordID,req.NewDocumentID);err!=nil{return err}
			if _,err:=tx.ExecContext(ctx,`INSERT INTO page_options(id,icon,cover,wide,small) SELECT ?,icon,cover,wide,small FROM page_options WHERE id=?`,req.NewDocumentID,sourceDocument);err!=nil{return err}
		}
		// Read active cells and normalize using the same domain rules as SaveRecord.
		props,err:=readProperties(ctx,tx,req.ID);if err!=nil{return err}
		kinds:=map[string]string{}
		for _,p:=range props{kinds[p.ID]=p.Kind}
		rows,err:=tx.QueryContext(ctx,`SELECT v.property_id,v.value FROM collection_cells v JOIN collection_properties p
 ON p.id=v.property_id AND p.collection_id=v.collection_id
 WHERE v.collection_id=? AND v.record_id=? AND p.deleted=0`,req.ID,req.RecordID)
		if err!=nil{return err}
		patch:=[]CellChange{}
		for rows.Next(){
			var id,raw string
			if err:=rows.Scan(&id,&raw);err!=nil{rows.Close();return err}
			value:=json.RawMessage(raw)
			if kinds[id]=="reference"{
				var uri string
				if err:=json.Unmarshal(value,&uri);err!=nil{rows.Close();return err}
				value,err=json.Marshal(refs.rewrite(uri));if err!=nil{rows.Close();return err}
			}
			patch=append(patch,CellChange{PropertyID:id,Value:value})
		}
		if err:=rows.Err();err!=nil{rows.Close();return err}
		if err:=rows.Close();err!=nil{return err}
		if len(patch)>0{
			patch,err=NormalizeCellChanges(props,patch);if err!=nil{return err}
			for _,cell:=range patch{
				if _,err:=tx.ExecContext(ctx,`INSERT INTO collection_cells(collection_id,record_id,property_id,value) VALUES(?,?,?,?)`,req.ID,req.NewRecordID,cell.PropertyID,string(cell.Value));err!=nil{return err}
			}
		}
		// Copy only outgoing relations to still-live targets. Incoming links
		// retain their original target; rollups are computed from the new links.
		_,err=tx.ExecContext(ctx,`INSERT INTO collection_record_links(collection_id,relation_id,record_id,target_collection_id,target_record_id)
 SELECT l.collection_id,l.relation_id,?,l.target_collection_id,l.target_record_id FROM collection_record_links l
 JOIN collection_relations r ON r.id=l.relation_id AND r.deleted=0
 JOIN collection_records t ON t.id=l.target_record_id AND t.deleted=0
 JOIN collections c ON c.id=l.target_collection_id AND c.deleted=0
 WHERE l.collection_id=? AND l.record_id=?`,req.NewRecordID,req.ID,req.RecordID)
		return err
	})
}
