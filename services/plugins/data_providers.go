package plugins

import (
	"context"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
	dataservice "github.com/pavlith/milo/services/data"
)

// Existing resource capabilities are valid read/search Data Providers. Domain
// storage stays in the plugin. This adapter does not invent write/filter/sort
// capabilities or promote an ordinary plugin to a global data administrator.
func (h *Host) registerDataProviders(a *session) error {
	if h.services.Data == nil || a.backend == nil || !a.grant(integrationProvide) || a.Manifest.Capabilities == nil {
		return nil
	}
	for _, capability := range a.Manifest.Capabilities.Provides {
		if capability.ID != "milo.resource.references" || capability.Version != 1 || capability.ResourceType == "" {
			continue
		}
		searchHandler, resolveHandler := "", ""
		for _, op := range capability.Operations {
			if op.Name == "search" {
				searchHandler = op.Handler
			}
			if op.Name == "resolve" {
				resolveHandler = op.Handler
			}
		}
		if searchHandler == "" {
			continue
		}
		title, titleRU := a.Manifest.Name, a.Manifest.Name
		if capability.Presentation != nil {
			title, titleRU = metadataText(a.Manifest, capability.Presentation.TitleKey, capability.Presentation.Title)
		}
		kind := capability.ResourceType
		metadata := dataapi.ProviderMetadata{ID: a.Manifest.ID + "/" + kind, Owner: a.Manifest.ID, ResourceType: kind, Title: title, TitleRU: titleRU, Read: resolveHandler != "", Search: true}
		provider := dataservice.Provider{Metadata: metadata, Search: func(ctx context.Context, query string, limit int) ([]dataapi.ProviderRecord, error) {
			var items []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			if err := callKnowledgeOwner(ctx, a, searchHandler, struct {
				Search string `json:"search"`
			}{query}, &items); err != nil {
				return nil, err
			}
			if len(items) > 24 {
				return nil, dataservice.ErrInvalid
			}
			out := make([]dataapi.ProviderRecord, 0, min(limit, len(items)))
			for _, item := range items[:min(limit, len(items))] {
				out = append(out, dataapi.ProviderRecord{Ref: protocol.ResourceRef{Owner: a.Manifest.ID, Type: kind, ID: item.ID}, Title: item.Name})
			}
			return out, nil
		}}
		if resolveHandler != "" {
			provider.Get = func(ctx context.Context, ref protocol.ResourceRef) (dataapi.ProviderRecord, error) {
				resource, err := resolveKnowledge(ctx, a, resolveHandler, ref)
				if err != nil {
					return dataapi.ProviderRecord{}, err
				}
				return dataapi.ProviderRecord{Ref: ref, Title: resource.Title, Revision: resource.Revision}, nil
			}
		}
		if err := h.services.Data.RegisterProvider(&a.scope, provider); err != nil {
			return err
		}
	}
	return nil
}
