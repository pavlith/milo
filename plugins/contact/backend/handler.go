package backend

import (
	"context"
	"encoding/json"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type reference struct {
	ID string `json:"id"`
}
type mergeRequest struct {
	Keep   EntryRef `json:"keep"`
	Remove EntryRef `json:"remove"`
}
type avatarRequest struct {
	EntryRef
	Image string `json:"image"`
}
type recipientsRequest struct {
	Search string `json:"search"`
	Exact  bool   `json:"exact,omitempty"`
}

// Handler creates one lifecycle-scoped store for either transport.
func Handler() milo.Handler {
	return local.Handler(ID, Open, local.Operations[*Store]{
		Actions: map[string]func(*Store, context.Context, map[string]string) error{
			"save":       local.ActionJSON((*Store).Save),
			"batch":      local.ActionJSON((*Store).Batch),
			"group-save": local.ActionJSON((*Store).SaveGroup),
			"group-delete": local.ActionJSON(func(s *Store, ctx context.Context, ref EntryRef) error {
				return s.DeleteGroup(ctx, ref.ID, ref.Revision)
			}),
			"merge": local.ActionJSON(func(s *Store, ctx context.Context, req mergeRequest) error {
				return s.Merge(ctx, req.Keep, req.Remove)
			}),
			"avatar": local.ActionJSON(func(s *Store, ctx context.Context, req avatarRequest) error {
				return s.SaveAvatar(ctx, req.EntryRef, req.Image)
			}),
			"add-sender": func(s *Store, ctx context.Context, args map[string]string) error {
				if len(args) != 2 {
					return invalid()
				}
				_, err := s.AddSender(ctx, args["name"], args["email"])
				return err
			},
		},
		Data: map[string]func(*Store, context.Context, json.RawMessage) (any, error){
			"list": local.DataJSON((*Store).List),
			"get": local.DataJSON(func(s *Store, ctx context.Context, input reference) (*Contact, error) {
				return s.Contact(ctx, input.ID)
			}),
			"groups": local.DataJSON(func(s *Store, ctx context.Context, _ struct{}) ([]ContactGroup, error) {
				return s.Groups(ctx)
			}),
			"duplicates": local.DataJSON(func(s *Store, ctx context.Context, input reference) ([]Summary, error) {
				return s.Duplicates(ctx, input.ID)
			}),
			"mail-recipients": local.DataJSON(func(s *Store, ctx context.Context, input recipientsRequest) ([]Recipient, error) {
				return s.Recipients(ctx, input.Search, input.Exact)
			}),
		},
		Search: map[string]func(*Store, context.Context, protocol.Query) ([]protocol.Result, error){
			"search": func(s *Store, ctx context.Context, req protocol.Query) ([]protocol.Result, error) {
				if req.Limit < 1 {
					return nil, invalid()
				}
				page, err := s.List(ctx, ListRequest{Search: req.Query})
				if err != nil {
					return nil, err
				}
				limit := min(len(page.Items), req.Limit)
				results := make([]protocol.Result, 0, limit)
				for _, item := range page.Items[:limit] {
					results = append(results, protocol.Result{ID: item.ID, Title: item.Name, Description: item.Email,
						Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": item.ID}}})
				}
				return results, nil
			},
		},
	})
}
