package backend

import (
	"context"
	"encoding/json"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func Handler() milo.Handler {
	return local.Handler(ID, Open, local.Operations[*Store]{
		Actions: map[string]func(*Store, context.Context, map[string]string) error{
			"folder":        local.ActionJSON((*Store).Folder),
			"move":          local.ActionJSON((*Store).Move),
			"trash":         local.ActionJSON((*Store).Trash),
			"upload-begin":  local.ActionJSON((*Store).BeginUpload),
			"upload-write":  local.ActionJSON((*Store).WriteBlock),
			"upload-finish": local.ActionJSON((*Store).FinishUpload),
			"upload-cancel": local.ActionJSON((*Store).CancelUpload),
			"restore":       local.ActionJSON((*Store).RestoreVersion),
		},
		Data: map[string]func(*Store, context.Context, json.RawMessage) (any, error){
			"list": local.DataJSON((*Store).List),
			"entry": local.DataJSON(func(s *Store, ctx context.Context, input EntryID) (Entry, error) {
				return s.Get(ctx, input.ID)
			}),
			"read":        local.DataJSON((*Store).Read),
			"export-info": local.DataJSON(exportRequest((*Store).FileInfo)),
			"export-read": local.DataJSON(exportRequest((*Store).Read)),
			"versions":    local.DataJSON((*Store).Versions),
		},
		Search: map[string]func(*Store, context.Context, protocol.Query) ([]protocol.Result, error){
			"search": func(s *Store, ctx context.Context, query protocol.Query) ([]protocol.Result, error) {
				if query.Limit < 1 {
					return nil, local.Invalid()
				}
				page, err := s.List(ctx, ListRequest{Global: true, Search: query.Query})
				if err != nil {
					return nil, err
				}
				results := make([]protocol.Result, 0, min(query.Limit, len(page.Items)))
				for _, item := range page.Items[:cap(results)] {
					results = append(results, protocol.Result{ID: item.ID, Title: item.Name,
						Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": item.ID}}})
				}
				return results, nil
			},
		},
	})
}

func exportRequest[T any](read func(*Store, context.Context, ReadRequest) (T, error)) func(*Store, context.Context, protocol.FileRequest) (T, error) {
	return func(store *Store, ctx context.Context, request protocol.FileRequest) (T, error) {
		var options struct {
			Version int `json:"version"`
		}
		if protocol.Decode(request.Options, &options) != nil {
			var zero T
			return zero, local.Invalid()
		}
		return read(store, ctx, ReadRequest{ID: request.Resource, Version: options.Version, Offset: request.Offset})
	}
}
