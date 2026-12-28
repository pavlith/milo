// Package native provides isolated SQL repositories for trusted host services.
package native

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
	_ "modernc.org/sqlite"
)

var ErrUnavailable = errors.New("native repository unavailable")
var identifier = regexp.MustCompile("^[a-z][a-z0-9_]*$")

func ValidNamespace(name string) bool { return identifier.MatchString(name) }

func validOwner(owner string) bool {
	if len(owner) > 90 {
		return false
	}
	for _, part := range strings.Split(owner, ".") {
		if !ValidNamespace(part) {
			return false
		}
	}
	return true
}

func reserved(name string) bool { return name == "data" || name == "audio" || name == "backups" }

type Schema dataapi.NativeSchema

type Registry struct {
	mu      sync.RWMutex
	entries map[string]*Repository
	started bool
	Changed func([]Change)
}

type Repository struct {
	registry *Registry
	schema   Schema
	db       *sql.DB
}

// Register issues the only capability for this namespace. Each repository
// has its own SQLite namespace, including its triggers and virtual tables.
func (r *Registry) Register(s Schema) (*Repository, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.started || !validOwner(s.Owner) || !ValidNamespace(s.Namespace) || reserved(s.Namespace) ||
		s.Baseline == "" || len(s.Tables) == 0 || r.entries[s.Namespace] != nil {
		return nil, fmt.Errorf("invalid or duplicate native schema %q", s.Namespace)
	}
	seen := map[string]bool{}
	for _, table := range s.Tables {
		if !identifier.MatchString(table) || seen[table] || table == "native_history" {
			return nil, fmt.Errorf("invalid native table %q", table)
		}
		seen[table] = true
	}
	s.Tables = slices.Clone(s.Tables)
	s.Initial = slices.Clone(s.Initial)
	s.Migrations = slices.Clone(s.Migrations)
	if r.entries == nil {
		r.entries = make(map[string]*Repository)
	}
	repo := &Repository{registry: r, schema: s}
	r.entries[s.Namespace] = repo
	return repo, nil
}

func (r *Registry) Start(ctx context.Context, root string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.started || !filepath.IsAbs(root) {
		return ErrUnavailable
	}
	names := make([]string, 0, len(r.entries))
	for name := range r.entries {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		repo := r.entries[name]
		if err := repo.open(ctx, root); err != nil {
			return errors.Join(fmt.Errorf("native schema %s: %w", name, err), r.close())
		}
	}
	r.started = true
	return nil
}

func (r *Registry) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.close()
}

func (r *Registry) close() error {
	r.started = false
	var err error
	for _, repo := range r.entries {
		if repo.db != nil {
			err = errors.Join(err, repo.db.Close())
			repo.db = nil
		}
	}
	return err
}

func (repo *Repository) open(ctx context.Context, root string) error {
	if repo.schema.LegacyFile != "" {
		if err := importLegacy(ctx, root, repo.schema); err != nil {
			return err
		}
	}
	db, err := Open(ctx, root, repo.schema)
	if err == nil {
		repo.db = db
	}
	return err
}

// Initial covers the existing release schema chain. The first new step
// records the adopted versions. Later steps advance the same history.
func (s Schema) Version() int { return 2 + len(s.Initial) + len(s.Migrations) }

func (s Schema) steps() []string {
	steps := slices.Clone(s.Initial)
	steps = append(steps, fmt.Sprintf(`CREATE TABLE native_history(owner TEXT NOT NULL,namespace TEXT NOT NULL,version INTEGER PRIMARY KEY);
 WITH RECURSIVE versions(v) AS (VALUES(1) UNION ALL SELECT v+1 FROM versions WHERE v<%d)
 INSERT INTO native_history SELECT '%s','%s',v FROM versions;`, len(s.Initial)+2, s.Owner, s.Namespace))
	for _, step := range s.Migrations {
		steps = append(steps, step+fmt.Sprintf("; INSERT INTO native_history VALUES('%s','%s',%d);", s.Owner, s.Namespace, len(steps)+2))
	}
	return steps
}

func (s Schema) validate(ctx context.Context, tx *sql.Tx) error {
	var valid bool
	if err := tx.QueryRowContext(ctx, "SELECT count(*)=? AND min(version)=1 AND max(version)=? AND sum(owner=? AND namespace=?)=count(*) FROM native_history", s.Version(), s.Version(), s.Owner, s.Namespace).Scan(&valid); err != nil {
		return err
	}
	if !valid {
		return errors.New("invalid migration history")
	}
	for _, table := range s.Tables {
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE type='table' AND name=?)", table).Scan(&valid); err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("missing table %s", table)
		}
	}
	return Check(ctx, tx)
}

type querier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func Open(ctx context.Context, root string, s Schema) (*sql.DB, error) {
	name := s.Namespace
	if !validOwner(s.Owner) || !ValidNamespace(name) || !filepath.IsAbs(root) {
		return nil, ErrUnavailable
	}
	before := func(db *sql.DB, version int) error {
		if err := Check(ctx, db); err != nil {
			return err
		}
		if err := BackupVersion(ctx, db, root, name, version); err != nil {
			return err
		}
		if s.BeforeUpgrade == nil {
			return nil
		}
		return local.Transaction(ctx, db, func(tx *sql.Tx) error { return s.BeforeUpgrade(ctx, tx, version) })
	}
	return local.OpenSQLiteChecked(ctx, filepath.Join(root, name), name+".sqlite", s.Baseline, s.steps(), before, func(tx *sql.Tx) error { return s.validate(ctx, tx) })
}

func Check(ctx context.Context, db querier) error {
	var check string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&check); err != nil {
		return err
	}
	if check != "ok" {
		return errors.New("SQLite integrity check failed")
	}
	var broken bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pragma_foreign_key_check)").Scan(&broken); err != nil {
		return err
	}
	if broken {
		return errors.New("SQLite foreign key check failed")
	}
	return nil
}

func (repo *Repository) Ready() bool {
	repo.registry.mu.RLock()
	defer repo.registry.mu.RUnlock()
	return repo.db != nil
}

type Change struct {
	Resource  protocol.ResourceRef
	Operation string
}

func (repo *Repository) Mutate(ctx context.Context, changes []Change, run func(*sql.Tx) error) error {
	repo.registry.mu.RLock()
	defer repo.registry.mu.RUnlock()
	if repo.db == nil {
		return ErrUnavailable
	}
	err := local.Transaction(ctx, repo.db, run)
	if err == nil && len(changes) > 0 && repo.registry.Changed != nil {
		repo.registry.Changed(changes)
	}
	return err
}

func (repo *Repository) Transaction(ctx context.Context, run func(*sql.Tx) error) error {
	return repo.Mutate(ctx, nil, run)
}

func (repo *Repository) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	repo.registry.mu.RLock()
	defer repo.registry.mu.RUnlock()
	if repo.db == nil || opts == nil || !opts.ReadOnly {
		return nil, ErrUnavailable
	}
	return repo.db.BeginTx(ctx, opts)
}

func (repo *Repository) ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error) {
	var result sql.Result
	err := repo.Transaction(ctx, func(tx *sql.Tx) error {
		var err error
		result, err = tx.ExecContext(ctx, q, args...)
		return err
	})
	return result, err
}

func (repo *Repository) Write(ctx context.Context, change Change, q string, args ...any) (sql.Result, error) {
	var result sql.Result
	err := repo.Mutate(ctx, []Change{change}, func(tx *sql.Tx) error {
		var err error
		result, err = tx.ExecContext(ctx, q, args...)
		return err
	})
	return result, err
}

func (repo *Repository) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	repo.registry.mu.RLock()
	defer repo.registry.mu.RUnlock()
	if repo.db == nil {
		return nil, ErrUnavailable
	}
	return repo.db.QueryContext(ctx, q, args...)
}

type Row = dataapi.Row
type failedRow struct{ error }

func (r failedRow) Scan(...any) error { return r.error }

func (repo *Repository) QueryRowContext(ctx context.Context, q string, args ...any) Row {
	repo.registry.mu.RLock()
	defer repo.registry.mu.RUnlock()
	if repo.db == nil {
		return failedRow{ErrUnavailable}
	}
	return repo.db.QueryRowContext(ctx, q, args...)
}

// Snapshot excludes new native mutations while the host captures all stores.
func (r *Registry) Snapshot(run func(string, string, *sql.DB) error, finish func() error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.started {
		return ErrUnavailable
	}
	for name, repo := range r.entries {
		if err := run(name, repo.schema.Owner, repo.db); err != nil {
			return err
		}
	}
	return finish()
}

func BackupVersion(ctx context.Context, db *sql.DB, root, name string, version int) error {
	dir := filepath.Join(root, "backups")
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return ErrUnavailable
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-v%d-%s.sqlite", name, version, uuid.NewString()))
	return Copy(ctx, db, path)
}
