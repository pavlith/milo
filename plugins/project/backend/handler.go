package backend

import (
	"context"
	"encoding/json"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type taskID struct {
	ID string `json:"id"`
}

func Handler() milo.Handler {
	return local.Handler(ID, Open, local.Operations[*Store]{
		Integrations: map[string]func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error){
			"knowledge-resolve": resolveKnowledge,
			"knowledge-resource-content": knowledgeContent,
			"knowledge-index-changes": knowledgeIndexChanges,
			"reference-preview": previewTask,
			"knowledge-relations": knowledgeRelations,
			"reference-search":    searchTaskReferences,
			"reference-open":      openTaskReference,
		},
		Actions: map[string]func(*Store, context.Context, map[string]string) error{
			"save":            local.ActionJSON((*Store).Save),
			"agent-create":    (*Store).AgentCreate,
			"status":          local.ActionJSON((*Store).SetStatus),
			"delete":          local.ActionJSON((*Store).Delete),
			"project-create":  local.ActionJSON((*Store).CreateProject),
			"project-rename":  local.ActionJSON((*Store).RenameProject),
			"project-delete":  local.ActionJSON((*Store).DeleteProject),
			"status-create":   local.ActionJSON((*Store).CreateStatus),
			"status-edit":     local.ActionJSON((*Store).EditStatus),
			"status-delete":   local.ActionJSON((*Store).DeleteStatus),
			"label-create":    local.ActionJSON((*Store).CreateLabel),
			"label-edit":      local.ActionJSON((*Store).EditLabel),
			"label-delete":    local.ActionJSON((*Store).DeleteLabel),
			"move":            local.ActionJSON((*Store).Move),
			"view-save":       local.ActionJSON((*Store).SaveView),
			"view-delete":     local.ActionJSON((*Store).DeleteView),
			"patch":           local.ActionJSON((*Store).PatchTasks),
			"relation-add":    local.ActionJSON((*Store).AddRelation),
			"relation-remove": local.ActionJSON((*Store).RemoveRelation),
		},
		Data: map[string]func(*Store, context.Context, json.RawMessage) (any, error){
			"list":          local.DataJSON((*Store).List),
			"status-counts": local.DataJSON((*Store).StatusCounts),
			"relations":     local.DataJSON(func(s *Store, ctx context.Context, req taskID) ([]Relation, error) { return s.Relations(ctx, req.ID) }),
			"preferences":   local.DataJSON((*Store).Preferences),
			"get": local.DataJSON(func(s *Store, ctx context.Context, request taskID) (*Task, error) {
				return s.Get(ctx, request.ID)
			}),
			"project-catalog": local.DataJSON(func(s *Store, ctx context.Context, _ struct{}) ([]Project, error) {
				return s.ProjectCatalog(ctx)
			}),
			"status-catalog": local.DataJSON(func(s *Store, ctx context.Context, _ struct{}) ([]Status, error) {
				return s.StatusCatalog(ctx)
			}),
			"label-catalog": local.DataJSON(func(s *Store, ctx context.Context, _ struct{}) ([]Label, error) {
				return s.LabelCatalog(ctx)
			}),
			"saved-views": local.DataJSON(func(s *Store, ctx context.Context, _ struct{}) ([]SavedView, error) {
				return s.SavedViews(ctx)
			}),
			"get-view": local.DataJSON(func(s *Store, ctx context.Context, request taskID) (*SavedView, error) {
				return s.GetView(ctx, request.ID)
			}),
		},
		Search: map[string]func(*Store, context.Context, protocol.Query) ([]protocol.Result, error){
			"search": func(s *Store, ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
				if query.Limit < 1 {
					return nil, local.Invalid()
				}
				page, err := s.List(ctx, ListRequest{Search: query.Query})
				if err != nil {
					return nil, err
				}
				results := make([]protocol.Result, 0, min(query.Limit, len(page.Items)))
				for _, item := range page.Items[:cap(results)] {
					results = append(results, protocol.Result{ID: item.ID, Title: item.Title, Description: item.Project,
						Resource: (protocol.ResourceRef{Owner: ID, Type: "task", ID: item.ID}).URI(),
						Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": item.ID}}})
				}
				return results, nil
			},
		},
	})
}
