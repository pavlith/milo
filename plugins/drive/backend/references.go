package backend

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func searchReferences(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req struct { Search string `json:"search"` }
	if protocol.Decode(input, &req) != nil || !local.TextOK(req.Search, 192) || strings.TrimSpace(req.Search) == "" {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	page, err := s.List(ctx, ListRequest{Global: true, Search: req.Search})
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	type item struct { ID string `json:"id"`; Name string `json:"name"` }
	items := []item{}
	for _, entry := range page.Items {
		items = append(items, item{entry.ID, entry.Name})
	}
	value, err := json.Marshal(items)
	return protocol.IntegrationResult{Value: value}, err
}

func openReference(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req EntryID
	if protocol.Decode(input, &req) != nil {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	entry, err := s.Get(ctx, req.ID)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if entry.Trashed {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	return protocol.IntegrationResult{Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": entry.ID}}}, nil
}

func searchReferenceFiles(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var req protocol.ResourceFileSearchRequest
	if protocol.Decode(input, &req) != nil || !req.Valid() {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	page, err := s.List(ctx, ListRequest{Global: true, Search: req.Search, After: req.After, fileFilter: req.Kind})
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	result := protocol.ResourceFileSearchPage{Items: []protocol.ResourceFileMatch{}, Next: page.Next}
	for _, entry := range page.Items {
		result.Items = append(result.Items, protocol.ResourceFileMatch{ID: entry.ID, Name: entry.Name})
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
