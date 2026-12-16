package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Export only owned text. Reference labels, extension attributes, linked
// resources and embedded collection contents are not document/block text.
func (s *Store) KnowledgeSearchContent(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult,error) {
	var req protocol.ResourceSearchContentRequest
	if protocol.Decode(input,&req)!=nil || !req.Ref.Valid() || req.Ref.Owner!=ID || !local.ValidID(req.Ref.ID) || req.Revision=="" {
		return protocol.IntegrationResult{},local.Invalid()
	}
	result:=protocol.ResourceSearchContent{Ref:req.Ref,Revision:req.Revision}
	var raw, liveView string
	var revision int
	switch req.Ref.Type {
	case "document","block":
		var err error
		if req.Ref.Type=="document" {
			err=s.QueryRowContext(ctx,`SELECT content,revision FROM documents WHERE id=? AND deleted=0`,req.Ref.ID).Scan(&raw,&revision)
		} else {
			err=s.QueryRowContext(ctx,`SELECT d.content,d.revision,`+blockLiveViewID+` FROM document_blocks b JOIN documents d ON d.id=b.document_id`+blockLiveViewJoin+`
 WHERE b.id=? AND b.active=1 AND d.deleted=0 AND d.blocks_indexed=1`,req.Ref.ID).Scan(&raw,&revision,&liveView)
		}
		if err!=nil{return protocol.IntegrationResult{},err}
		if blockKnowledgeRevision(revision,liveView)!=req.Revision{return protocol.IntegrationResult{},local.Unavailable()}
		blockID:=""
		if req.Ref.Type=="block"{blockID=req.Ref.ID}
		text,partial,err:=searchOwnedText(json.RawMessage(raw),blockID)
		if err!=nil{return protocol.IntegrationResult{},err}
		result.Text,result.Partial,result.Supported=text,partial,true
	case "record":
		text,partial,err:=s.searchRecordText(ctx,req)
		if err!=nil{return protocol.IntegrationResult{},err}
		result.Text,result.Partial,result.Supported=text,partial,true
	case "collection","view":
		// Metadata only; a view must not copy its result set into the index.
	default:
		return protocol.IntegrationResult{},local.Invalid()
	}
	value,err:=json.Marshal(result)
	return protocol.IntegrationResult{Value:value},err
}

type searchText struct {
	out strings.Builder
	partial bool
}
func (s *searchText) append(text string) {
	if s.partial{return}
	for _,r:=range text {
		if unicode.IsControl(r){r=' '}
		if s.out.Len()+utf8.RuneLen(r)>protocol.MaxSearchContentBytes{s.partial=true;return}
		s.out.WriteRune(r)
	}
}
func (s *searchText) result()(string,bool){return strings.TrimSpace(s.out.String()),s.partial}

func searchDocumentText(raw json.RawMessage)(string,bool,error){return searchOwnedText(raw,"")}

func searchOwnedText(raw json.RawMessage,blockID string)(string,bool,error){
	envelope,err:=validatedContent(raw)
	if err!=nil{return "",false,err}
	var text searchText
	found:=blockID==""
	var walk func(map[string]any,bool)
	walk=func(node map[string]any, selected bool){
		if text.partial{return}
		kind:=node["type"].(string)
		if blockID!="" && addressableBlock(kind) {
			attrs,_:=attributes(node)
			selected=attrs["blockId"]==blockID
			found=found||selected
		}
		if selected {
			if kind=="text"{text.append(node["text"].(string));return}
			if kind=="hardBreak"{text.append(" ");return}
			if addressableBlock(kind)&&text.out.Len()>0{text.append(" ")}
		}
		children,_:=node["content"].([]any)
		for _,child:=range children{walk(child.(map[string]any),selected);if text.partial{return}}
	}
	walk(envelope["content"].(map[string]any),blockID=="")
	if !found{return "",false,local.Unavailable()}
	value,partial:=text.result()
	return value,partial,nil
}

// The collection revision pins both record cells and property definitions.
// Read only live text properties, excluding references and computed rollups.
func(s *Store) searchRecordText(ctx context.Context,req protocol.ResourceSearchContentRequest)(string,bool,error){
	tx,err:=s.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
	if err!=nil{return "",false,err}
	defer tx.Rollback()
	var revision int
	if err:=tx.QueryRowContext(ctx,`SELECT c.revision FROM collection_records r JOIN collections c ON c.id=r.collection_id
 WHERE r.id=? AND r.deleted=0 AND c.deleted=0`,req.Ref.ID).Scan(&revision);err!=nil{return "",false,err}
	if strconv.Itoa(revision)!=req.Revision{return "",false,local.Unavailable()}
	rows,err:=tx.QueryContext(ctx,`SELECT p.name,cc.value FROM collection_cells cc JOIN collection_properties p
 ON p.id=cc.property_id AND p.collection_id=cc.collection_id
 WHERE cc.record_id=? AND p.deleted=0 AND p.kind='text' ORDER BY p.position,p.id LIMIT ?`,req.Ref.ID,maxCollectionProperties)
	if err!=nil{return "",false,err}
	defer rows.Close()
	var text searchText
	for rows.Next(){
		var name,raw,value string
		if err:=rows.Scan(&name,&raw);err!=nil{return "",false,err}
		if err:=json.Unmarshal([]byte(raw),&value);err!=nil{return "",false,err}
		text.append(name+": "+value+"\n")
		if text.partial{break}
	}
	if err:=rows.Err();err!=nil{return "",false,err}
	value,partial:=text.result()
	return value,partial,nil
}
