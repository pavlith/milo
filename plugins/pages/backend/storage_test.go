package backend

import (
	"context"
	"database/sql"
	"testing"

	"github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
	_ "modernc.org/sqlite"
)

type testRepository struct{ *sql.DB }

func (r testRepository) QueryRowContext(ctx context.Context, q string, args ...any) data.Row {
	return r.DB.QueryRowContext(ctx, q, args...)
}

func (r testRepository) Transaction(ctx context.Context, run func(*sql.Tx) error) error {
	return local.Transaction(ctx, r.DB, run)
}

func openTest(t *testing.T, ctx context.Context, dir string) (*Store, error) {
	t.Helper()
	schema := Schema()
	steps := append(schema.Initial, "SELECT 1;")
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", schema.Baseline, append(steps, schema.Migrations...)...)
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() { db.Close() })
	return Open(ctx, testRepository{db})
}
