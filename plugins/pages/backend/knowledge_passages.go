package backend

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type documentPassage struct {
	id, kind string
	position int
	projectionText
	omitted bool
}

// Use the persistent block identities already saved transactionally with
// the document. No new block catalog, index or navigation scheme.
func (s *Store) ownedDocumentPassages(ctx context.Context, req protocol.ResourceContentRequest) (protocol.ResourceContent, error) {
	var raw []byte
	var revision int
	if err := s.QueryRowContext(ctx, `SELECT content,revision FROM documents
 WHERE id=? AND deleted=0 AND blocks_indexed=1 AND `+standaloneDocument, req.Ref.ID).Scan(&raw,&revision); err != nil {
		return protocol.ResourceContent{}, err
	}
	if strconv.Itoa(revision) != req.Revision {
		return protocol.ResourceContent{}, local.Unavailable()
	}
	return documentPassages(ctx, req, raw)
}

func documentPassages(ctx context.Context, req protocol.ResourceContentRequest, raw json.RawMessage) (protocol.ResourceContent, error) {
	envelope, err := validatedContent(raw)
	if err != nil {
		return protocol.ResourceContent{}, err
	}
	var candidates []*documentPassage
	position, omitted := 0, false
	var walk func(map[string]any,*documentPassage,string)
	walk = func(node map[string]any, active *documentPassage, prefix string) {
		if ctx.Err() != nil { return }
		kind := node["type"].(string)
		// The list of headings is a live UI projection, not indexed body text.
		if kind == "tableOfContents" { return }
		if addressableBlock(kind) {
			p := position
			position++
			attrs, _ := attributes(node)
			id, _ := attrs["blockId"].(string)
			if kind == "collectionEmbed" || !local.ValidID(id) || len(candidates) >= local.MaxRankPassages {
				omitted = true
				if active != nil { active.omitted = true }
				return
			}
			active = &documentPassage{id:id,kind:kind,position:p,projectionText:projectionText{preserveLines:true,maxBytes:MaxContentBytes}}
			candidates = append(candidates, active)
			if kind == "heading" { active.append("Heading: ") }
			if prefix != "" { active.append(prefix) }
		}
		switch kind {
		case "bookmark":
			if active != nil {
				attrs, _ := attributes(node)
				active.append(attrs["title"].(string) + " " + attrs["description"].(string))
			}
			return
		case "inlineMath", "blockMath":
			if active != nil {
				attrs, _ := attributes(node)
				active.append(attrs["latex"].(string))
			}
			return
		case "resourceReference":
			omitted = true
			if active != nil { active.omitted = true }
			return
		case "text":
			if active == nil { omitted = true } else { active.append(node["text"].(string)) }
			return
		case "hardBreak":
			if active != nil { active.append(" ") }
			return
		}
		children, _ := node["content"].([]any)
		for index, child := range children {
			prefix := ""
			if kind == "taskItem" && index == 0 {
				prefix = taskMarker(node)
			}
			walk(child.(map[string]any), active, prefix)
		}
	}
	walk(envelope["content"].(map[string]any),nil,"")
	if err := ctx.Err(); err != nil { return protocol.ResourceContent{},err }
	var passages []local.TextPassage
	var blocks []*documentPassage
	heading := ""
	total := 0
	for _, candidate := range candidates {
		value, partial := candidate.result()
		candidate.omitted = candidate.omitted || partial
		if value == "" || (candidate.kind == "heading" && value == "Heading:") { continue }
		if candidate.kind == "heading" {
			head := projectionText{maxBytes:protocol.MaxResourceContentHeadingBytes}
			head.append(value)
			heading,_ = head.result()
		}
		if total+len(value)+len(heading) > local.MaxRankTextBytes { omitted = true; break }
		total += len(value)+len(heading)
		passages = append(passages,local.TextPassage{Text:value,Heading:heading})
		blocks = append(blocks,candidate)
	}
	if len(passages) == 0 {
		r, ok := protocol.BoundResourceContent(req,"body","",omitted)
		if !ok { return protocol.ResourceContent{},local.Invalid() }
		return r,nil
	}
	indices, err := local.SelectTextPassages(ctx,req.Query,passages,max(1,req.MaxFragments))
	if err != nil { return protocol.ResourceContent{},err }
	remaining := req.MaxBytes
	result := make([]protocol.ResourceFragment,0,len(indices))
	for i,index := range indices {
		budget := remaining / (len(indices)-i)
		if budget < 1 { omitted = true; break }
		window,partial := local.RelevantTextWindow(passages[index].Text,req.Query,budget)
		if window == "" { omitted = true; continue }
		r, ok := protocol.BoundResourceFragment(req,blocks[index].id,window,partial || blocks[index].omitted)
		if !ok { return protocol.ResourceContent{},local.Invalid() }
		p := blocks[index].position
		r.Position = &p
		r.Heading = passages[index].Heading
		result = append(result,r)
		remaining -= len(r.Text)
	}
	if len(result) == 0 {
		r, ok := protocol.BoundResourceContent(req,"body","",true)
		if !ok { return protocol.ResourceContent{},local.Invalid() }
		return r,nil
	}
	result[0].Partial = result[0].Partial || omitted || len(result) < len(passages)
	content := protocol.ResourceContent{Version: req.Version, Ref: req.Ref, Revision: req.Revision, Supported: true, Fragments: result}
	if !content.ValidFor(req) { return protocol.ResourceContent{},local.Invalid() }
	return content,nil
}
