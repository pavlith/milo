package backend

import (
	"context"
	"encoding/json"
	"strings"
	"sort"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type documentID struct {
	ID string `json:"id"`
}

func Handler() milo.Handler {
	return local.Handler(ID, Open, local.Operations[*Store]{
		Integrations: map[string]func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error){
			"knowledge-resolve":   (*Store).ResolveKnowledge,
			"knowledge-search-content": (*Store).KnowledgeSearchContent,
			"knowledge-resource-content": (*Store).KnowledgeContent,
			"knowledge-index-changes": (*Store).KnowledgeIndexChanges,
			"knowledge-relations":      (*Store).KnowledgeRelations,
			"knowledge-relations-page": (*Store).KnowledgeRelationPage,
			"reference-search-document": searchReferences("document"),
			"reference-open-document": openReference("document"),
			"reference-search-block": searchReferences("block"),
			"reference-open-block": openReference("block"),
			"reference-search-collection": searchReferences("collection"),
			"reference-open-collection": openReference("collection"),
			"reference-search-record": searchReferences("record"),
			"reference-open-record": openReference("record"),
			"reference-search-view": searchReferences("view"),
			"reference-open-view": openReference("view"),
		},
		Actions: map[string]func(*Store, context.Context, map[string]string) error{
			"write-begin":  local.ActionJSON((*Store).Begin),
			"draft-discard": local.ActionJSON((*Store).DiscardRecovery),
			"page-options": local.ActionJSON((*Store).SetPageOptions),
			"page-visit": local.ActionJSON((*Store).VisitPage),
			"page-duplicate": local.ActionJSON((*Store).DuplicatePage),
			"write-chunk":  local.ActionJSON((*Store).Write),
			"write-commit": local.ActionJSON((*Store).Commit),
			"write-cancel": local.ActionJSON((*Store).Cancel),
			"block-move": local.ActionJSON((*Store).MoveBlock),
			"delete":            local.ActionJSON((*Store).Delete),
			"tree-create": local.ActionJSON((*Store).CreateTreeEntry),
			"tree-rename": local.ActionJSON((*Store).RenameFolder),
			"tree-move": local.ActionJSON((*Store).MoveTreeEntry),
			"tree-delete-folder": local.ActionJSON((*Store).DeleteFolder),
			"collection-save":   local.ActionJSON((*Store).SaveCollection),
			"collection-delete": local.ActionJSON((*Store).DeleteCollection),
			"property-save":     local.ActionJSON((*Store).SaveProperty),
			"property-delete":   local.ActionJSON((*Store).DeleteProperty),
			"record-save": local.ActionJSON((*Store).SaveRecord),
			"record-page-ensure": local.ActionJSON((*Store).EnsureRecordPage),
			"record-duplicate": local.ActionJSON((*Store).DuplicateRecord),
 "template-save": local.ActionJSON((*Store).SaveTemplate),
 "template-delete": local.ActionJSON((*Store).DeleteTemplate),
 "template-default": local.ActionJSON((*Store).SetDefaultTemplate),
 "template-duplicate": local.ActionJSON((*Store).DuplicateTemplate),
 "template-draft-copy": local.ActionJSON((*Store).CopyTemplateRecovery),
 "template-from-record": local.ActionJSON((*Store).CreateTemplateFromRecord),
 "record-from-template": local.ActionJSON((*Store).CreateRecordFromTemplate),
			"record-delete": local.ActionJSON((*Store).DeleteRecord),
			"view-save": local.ActionJSON((*Store).SaveView),
			"view-delete": local.ActionJSON((*Store).DeleteView),
			"relation-save": local.ActionJSON((*Store).SaveRelation),
			"relation-delete": local.ActionJSON((*Store).DeleteRelation),
			"relation-links-save": local.ActionJSON((*Store).SaveRelationLinks),
			"rollup-save": local.ActionJSON((*Store).SaveRollup),
			"rollup-delete": local.ActionJSON((*Store).DeleteRollup),
		},
		Data: map[string]func(*Store, context.Context, json.RawMessage) (any, error){
			"reference-matches": local.DataJSON((*Store).referenceMatches),
			"list":            local.DataJSON((*Store).List),
			"tree-list": local.DataJSON((*Store).ListTree),
			"tree-path": local.DataJSON((*Store).TreePath),
			"page-context": local.DataJSON((*Store).PageContext),
			"page-parents": local.DataJSON((*Store).PageParents),
			"page-shortcuts": local.DataJSON((*Store).PageShortcuts),
			"draft-header": local.DataJSON((*Store).RecoveryHeader),
			"draft-chunk": local.DataJSON((*Store).ReadRecovery),
			"collection-list": local.DataJSON((*Store).ListCollections),
			"record-list": local.DataJSON((*Store).ListRecords),
			"record-view": local.DataJSON((*Store).ListRecordView),
			"view-list": local.DataJSON((*Store).ListViews),
			"view-get": local.DataJSON((*Store).GetView),
			"relation-list": local.DataJSON((*Store).ListRelations),
			"relation-links": local.DataJSON((*Store).ReadRelationLinks),
			"relation-counts": local.DataJSON((*Store).RelationCounts),
			"rollup-read": local.DataJSON((*Store).ReadRollups),
			"record-backlinks": local.DataJSON((*Store).RecordBacklinks),
			"collection-embeds": local.DataJSON((*Store).CollectionEmbeds),
			"collection-embed-location": local.DataJSON((*Store).CollectionEmbedLocation),
			"record-cells": local.DataJSON((*Store).ReadCells),
 "template-list": local.DataJSON((*Store).ListTemplates),
 "template-get": local.DataJSON((*Store).GetTemplate),
 "template-read-header": local.DataJSON((*Store).TemplateReadHeader),
 "template-read-chunk": local.DataJSON((*Store).TemplateRead),
			"record-page": local.DataJSON((*Store).RecordPageDocument),
			"document-editor-resource": local.DataJSON(func(s *Store, ctx context.Context, req documentID) (string,error) { return s.documentEditorResource(ctx,req.ID) }),
			"record-get": local.DataJSON(func(s *Store, ctx context.Context, req documentID) (*Record, error) { return s.RecordMetadata(ctx, req.ID) }),
			"collection-get": local.DataJSON(func(s *Store, ctx context.Context, req documentID) (*Collection, error) {
				return s.Collection(ctx, req.ID)
			}),
			"read-header": local.DataJSON(func(s *Store, ctx context.Context, req documentID) (*ReadHeader, error) {
				return s.ReadHeader(ctx, req.ID)
			}),
			"read-chunk": local.DataJSON((*Store).Read),
			"block-location": local.DataJSON(func(s *Store, ctx context.Context, req documentID) (*BlockMetadata, error) {
				return s.BlockMetadata(ctx, req.ID)
			}),
		},
		Search: map[string]func(*Store, context.Context, protocol.Query) ([]protocol.Result, error){
			"collection-search": func(s *Store, ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
				if query.Limit < 1 {
					return nil, local.Invalid()
				}
				results := []protocol.Result{}
				add := func(item Summary) {
					ref := protocol.ResourceRef{Owner: ID, Type: "collection", ID: item.ID}
					results = append(results, protocol.Result{ID: item.ID, Title: item.Title, Resource: ref.URI(),
						Action: &protocol.Reference{ID: ID + ".collection-open", Args: map[string]string{"resource": item.ID}}})
				}
				if ref, err := protocol.ParseResourceRef(query.Query); err == nil && ref.Owner == ID && ref.Type == "collection" {
					item, err := s.CollectionMetadata(ctx, ref.ID)
					if err != nil {
						return nil, err
					}
					if item != nil {
						add(*item)
					}
					return results, nil
				}
				page, err := s.ListCollections(ctx, ListRequest{Search: query.Query})
				if err != nil {
					return nil, err
				}
				for _, item := range page.Items[:min(query.Limit, len(page.Items))] {
					add(item)
				}
				return results, nil
			},
			"search": func(s *Store, ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
				if query.Limit < 1 {
					return nil, local.Invalid()
				}
				// Exact addresses resolve through the same provider as graph and AI citations.
				if ref, err := protocol.ParseResourceRef(query.Query); err == nil && ref.Owner == ID &&
                    (ref.Type == "block" || ref.Type == "record" || ref.Type == "document") {
                    item, action, err := s.referenceTarget(ctx,ref.Type,ref.ID)
                    if err != nil { return nil,err }
                    if action == nil { return []protocol.Result{},nil }
                    return []protocol.Result{{ID:item.ID,Title:item.Name,Resource:ref.URI(),Action:action}},nil
                }
                page, err := s.List(ctx, ListRequest{Search: query.Query})
				if err != nil {
					return nil, err
				}
				results := make([]protocol.Result, 0, len(page.Items))
                seen := map[string]bool{}
				for _, item := range page.Items {
					ref := protocol.ResourceRef{Owner: ID, Type: "document", ID: item.ID}
					resource,err:=s.documentEditorResource(ctx,item.ID)
					if err!=nil { return nil,err }
					if strings.HasPrefix(resource,"record:") { ref.Type,ref.ID="record",strings.TrimPrefix(resource,"record:") }
					seen[ref.URI()]=true
					results = append(results, protocol.Result{ID: ref.ID, Title: item.Title, Resource: ref.URI(),
						Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": resource}}})
				}
                if strings.TrimSpace(query.Query)!="" {
                    records,err:=s.referenceMatches(ctx,referenceSearch{Type:"record",Search:query.Query})
                    if err!=nil{return nil,err}
                    for _,item:=range records{
                        ref:=protocol.ResourceRef{Owner:ID,Type:"record",ID:item.ID}
                        if seen[ref.URI()]{continue}
                        results=append(results,protocol.Result{ID:item.ID,Title:item.Name,Resource:ref.URI(),Action:&protocol.Reference{ID:ID+".open",Args:map[string]string{"resource":recordEditorResource(item.ID)}}})
                    }
                }
                sort.Slice(results,func(i,j int)bool{
                    a,b:=strings.ToLower(results[i].Title),strings.ToLower(results[j].Title)
                    if a!=b{return a<b};return results[i].Resource<results[j].Resource
                })
                return results[:min(query.Limit,len(results))],nil
            },
        },
    })
}
