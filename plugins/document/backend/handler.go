package backend

import (
	"context"
	"encoding/json"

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
			"knowledge-relations":      (*Store).KnowledgeRelations,
			"knowledge-relations-page": (*Store).KnowledgeRelationPage,
		},
		Actions: map[string]func(*Store, context.Context, map[string]string) error{
			"write-begin":  local.ActionJSON((*Store).Begin),
			"write-chunk":  local.ActionJSON((*Store).Write),
			"write-commit": local.ActionJSON((*Store).Commit),
			"write-cancel": local.ActionJSON((*Store).Cancel),
			"delete":       local.ActionJSON((*Store).Delete),
		},
		Data: map[string]func(*Store, context.Context, json.RawMessage) (any, error){
			"list": local.DataJSON((*Store).List),
			"read-header": local.DataJSON(func(s *Store, ctx context.Context, req documentID) (*ReadHeader, error) {
				return s.ReadHeader(ctx, req.ID)
			}),
			"read-chunk": local.DataJSON((*Store).Read),
			"block-location": local.DataJSON(func(s *Store, ctx context.Context, req documentID) (*BlockMetadata, error) {
				return s.BlockMetadata(ctx, req.ID)
			}),
		},
		Search: map[string]func(*Store, context.Context, protocol.Query) ([]protocol.Result, error){
			"search": func(s *Store, ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
				if query.Limit < 1 {
					return nil, local.Invalid()
				}
				// Exact block-address discovery opens the canonical owning
				// document editor, rather than a second editable copy.
				if ref, err := protocol.ParseResourceRef(query.Query); err == nil && ref.Owner == ID && ref.Type == "block" {
					item, err := s.BlockMetadata(ctx, ref.ID)
					if err != nil {
						return nil, err
					}
					if item == nil {
						return []protocol.Result{}, nil
					}
					return []protocol.Result{{ID: item.ID, Title: item.Title, Resource: ref.URI(),
						Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": item.DocumentID, "anchor": item.ID}}}}, nil
				}
				page, err := s.List(ctx, ListRequest{Search: query.Query})
				if err != nil {
					return nil, err
				}
				results := make([]protocol.Result, 0, min(query.Limit, len(page.Items)))
				for _, item := range page.Items[:cap(results)] {
					ref := protocol.ResourceRef{Owner: ID, Type: "document", ID: item.ID}
					results = append(results, protocol.Result{ID: item.ID, Title: item.Title, Resource: ref.URI(),
						Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": item.ID}}})
				}
				return results, nil
			},
		},
	})
}
