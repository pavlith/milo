package backend

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// The reference capability is read-only and exposes only identity/title.
// An open operation resolves an existing task before returning its fixed action.
func searchTaskReferences(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req struct {
		Search string `json:"search"`
	}
	if protocol.Decode(input, &req) != nil || !local.TextOK(req.Search, 192) || strings.TrimSpace(req.Search) == "" {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	page, err := s.List(ctx, ListRequest{Search: req.Search})
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	type item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	items := []item{}
	for _, task := range page.Items {
		items = append(items, item{task.ID, task.Title})
	}
	value, err := json.Marshal(items)
	return protocol.IntegrationResult{Value: value}, err
}

func openTaskReference(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req taskID
	if protocol.Decode(input, &req) != nil || !local.ValidID(req.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	task, err := s.Get(ctx, req.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if task == nil {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	return protocol.IntegrationResult{Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": task.ID}}}, nil
}
