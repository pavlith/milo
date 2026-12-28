package data

import (
	"context"
	"database/sql"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/services/data/native"
)

// MirrorCatalog is limited to the migrating owner and the current catalog
// transaction. It is never available to a plugin session or over RPC.
type MirrorCatalog struct {
	owner  string
	scoped *Service
}

func (c MirrorCatalog) Schema(ctx context.Context, id string) (CollectionSchema, error) {
	return c.scoped.GetSchema(ctx, c.owner, id)
}

func (c MirrorCatalog) Records(ctx context.Context, id, after string) (RecordPage, error) {
	return c.scoped.ListRecords(ctx, c.owner, id, after, MaxPageSize)
}

func (c MirrorCatalog) Retire(ctx context.Context, id string, revision int64) error {
	return c.scoped.DeleteCollection(ctx, c.owner, id, revision, true)
}

// RegisterPluginStore reconciles the previous dynamic mirror only after
// SQLite has copied and checked the native source. Catalog retirement and
// native DDL are independently retryable. Neither store serves a session
// until both have succeeded.
func (s *Service) RegisterPluginStore(schema dataapi.NativeSchema, verify func(context.Context, *sql.Tx, int, MirrorCatalog) error) (*native.Repository, error) {
	if !validOwner(schema.Owner) || schema.LegacyFile == "" || verify == nil || schema.BeforeUpgrade != nil {
		return nil, ErrInvalid
	}
	schema.BeforeUpgrade = func(ctx context.Context, source *sql.Tx, version int) error {
		if s.db == nil {
			return ErrUnavailable
		}
		if err := native.BackupVersion(ctx, s.db, s.dir, ID, catalogSchema.Version()); err != nil {
			return err
		}
		catalog := &Service{db: s.db, ctx: ctx}
		return catalog.packageTransaction(ctx, false, func(scoped *Service, _ *sql.Tx) error {
			return verify(ctx, source, version, MirrorCatalog{owner: schema.Owner, scoped: scoped})
		})
	}
	return s.Register(native.Schema(schema))
}
