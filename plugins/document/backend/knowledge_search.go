package backend

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Export text nodes only, never raw JSON, attributes, embedded collection
// contents or linked resources. Document body indexing is explicitly requested.
func (s *Store) KnowledgeSearchContent(ctx context.Context,input json.RawMessage)(protocol.IntegrationResult,error){
	var req protocol.ResourceSearchContentRequest
	if protocol.Decode(input,&req)!=nil || !req.Ref.Valid() || req.Ref.Owner!=ID || !local.ValidID(req.Ref.ID) || req.Revision=="" {
		return protocol.IntegrationResult{},local.Invalid()
	}
	result:=protocol.ResourceSearchContent{Ref:req.Ref,Revision:req.Revision}
	if req.Ref.Type=="document" {
		var raw string
		var revision int
		if err:=s.QueryRowContext(ctx,`SELECT content,revision FROM documents WHERE id=? AND deleted=0`,req.Ref.ID).Scan(&raw,&revision);err!=nil{return protocol.IntegrationResult{},err}
		if strconv.Itoa(revision)!=req.Revision{return protocol.IntegrationResult{},local.Unavailable()}
		text,partial,err:=searchDocumentText(json.RawMessage(raw))
		if err!=nil{return protocol.IntegrationResult{},err}
		result.Text,result.Partial,result.Supported=text,partial,true
	}
	value,err:=json.Marshal(result)
	return protocol.IntegrationResult{Value:value},err
}

func searchDocumentText(raw json.RawMessage)(string,bool,error){
	envelope,err:=validatedContent(raw)
	if err!=nil{return "",false,err}
	var out strings.Builder
	partial:=false
	appendText:=func(text string){
		for _,r:=range text {
			if unicode.IsControl(r) { r=' ' }
			if out.Len()+utf8.RuneLen(r)>protocol.MaxSearchContentBytes { partial=true;return }
			out.WriteRune(r)
		}
	}
	var walk func(map[string]any)
	walk=func(node map[string]any){
		if partial{return}
		if node["type"]=="text" { appendText(node["text"].(string));return }
		if node["type"]=="hardBreak" {appendText(" ");return}
		if addressableBlock(node["type"].(string)) && out.Len()>0 { appendText(" ") }
		children,_:=node["content"].([]any)
		for _,child:=range children { walk(child.(map[string]any));if partial{return} }
	}
	walk(envelope["content"].(map[string]any))
	return strings.TrimSpace(out.String()),partial,nil
}
