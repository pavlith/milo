// Package data owns the host's local, owner-scoped data catalog.
// Domain-specific plugin storage remains with its owning plugin.
package data

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/services/data/blob"
	"github.com/pavlith/milo/services/data/native"
)

const ID = "data"

var catalogSchema = native.Schema{
	Owner: ID, Namespace: ID,
	Tables:   []string{"data_plugin_schemas", "data_collections", "data_fields", "data_changes", "data_record_tables", "data_resource_epoch", "data_sync_journal", "data_sync_peers"},
	Baseline: schema,
	Initial: []string{
		registryMigration, storageMigration, fieldsMigration, indexMigration,
		transactionMigration, relationMigration, computedMigration, activityMigration,
		viewsMigration, catalogLifecycleMigration, fieldConfigurationMigration, feedMigration,
		expressionMigration, extendedFieldsMigration, resourceIndexMigration,
	},
	Migrations: []string{pluginSchemaMigration, syncMigration},
}

var (
	ErrPermission     = errors.New("data operation denied")
	ErrUnavailable    = errors.New("data service unavailable")
	ErrInvalid        = errors.New("invalid data catalog request")
	ErrNotFound       = errors.New("data resource not found")
	ErrConflict       = errors.New("data catalog entry already exists")
	ErrRevision       = errors.New("collection revision conflict")
	ErrRecordRevision = errors.New("record revision conflict")
	ErrRecordSize     = errors.New("record or batch exceeds value byte limit")
	ErrRelation       = errors.New("invalid or referenced data record target")
	ErrValue          = errors.New("invalid data field value")
	ErrUnsafeSchema   = errors.New("schema change would lose data or requires backfill")
)

type Service struct {
	replaying   bool
	registering bool
	registry    native.Registry
	blobs       blob.Store
	packageTx   *sql.Tx // non-nil only inside packageTransaction
	providers   providerRegistry
	dir         string
	mu          sync.RWMutex
	ctx         context.Context
	db          *sql.DB
	changed     func()
}

// New receives an absolute, host-owned data directory.
func New(dir string, changed ...func()) *Service {
	s := &Service{dir: dir}
	if len(changed) > 0 {
		s.changed = changed[0]
		if s.changed != nil {
			s.registry.Changed = func([]native.Change) { s.changed() }
		}
	}
	return s
}

func (s *Service) Register(schema native.Schema) (*native.Repository, error) {
	return s.registry.Register(schema)
}

func (s *Service) Files() blob.Files { return &s.blobs }

func (s *Service) Definition() lifecycle.Definition {
	return lifecycle.Definition{ID: ID, Start: s.start, Stop: s.stop}
}

func (s *Service) start(ctx context.Context, _ *lifecycle.Scope) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !filepath.IsAbs(s.dir) || s.db != nil {
		return ErrInvalid
	}
	db, err := native.Open(ctx, s.dir, catalogSchema)
	if err != nil {
		return err
	}
	if err := initializeMissingTables(ctx, db); err != nil {
		_ = db.Close()
		return err
	}
	if err := backfillRelations(ctx, db); err != nil {
		_ = db.Close()
		return err
	}
	if err := seedDataResources(ctx, db); err != nil {
		_ = db.Close()
		return err
	}

	s.db, s.ctx = db, ctx
	if err := s.registry.Start(ctx, s.dir); err != nil {
		s.db, s.ctx = nil, nil
		return errors.Join(err, db.Close())
	}
	if err := s.blobs.Start(s.dir); err != nil {
		s.db, s.ctx = nil, nil
		return errors.Join(err, s.registry.Stop(), db.Close())
	}
	return nil
}

func (s *Service) stop(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.providers.mu.Lock()
	for id, lease := range s.providers.entries {
		lease.cancel()
		delete(s.providers.entries, id)
	}
	s.providers.mu.Unlock()
	s.ctx = nil
	if s.db == nil {
		return nil
	}
	db := s.db
	s.db = nil
	return errors.Join(s.blobs.Stop(), s.registry.Stop(), db.Close())
}

// running requires the service read or write lock.
func (s *Service) running() bool {
	return s.db != nil && s.ctx != nil && s.ctx.Err() == nil
}
