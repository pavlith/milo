// Package linked composes trusted, host-linked plugin backends for Desktop.
package linked

import (
	"context"
	"database/sql"

	pages "github.com/pavlith/milo/plugins/pages/backend"
	milo "github.com/pavlith/milo/sdk/go"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/services/data"
	"github.com/pavlith/milo/services/plugins"
)

func Register(store *data.Service) (map[string]plugins.LinkedBackend, error) {
	repo, err := registerPages(store)
	if err != nil {
		return nil, err
	}
	return map[string]plugins.LinkedBackend{
		pages.ID: {Entrypoint: "pages.v1", Backend: func() milo.Handler { return pages.Handler(repo) }},
	}, nil
}

func registerPages(store *data.Service) (dataapi.NativeRepository, error) {
	return store.RegisterPluginStore(pages.Schema(), func(ctx context.Context, tx *sql.Tx, version int, catalog data.MirrorCatalog) error {
		return pages.VerifyMirrors(ctx, tx, version, catalog, data.ErrNotFound)
	})
}
