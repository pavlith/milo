package knowledge

import (
	"context"
	"database/sql"
	"errors"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE resources (
 owner TEXT NOT NULL,
 type TEXT NOT NULL,
 id TEXT NOT NULL,
 title TEXT NOT NULL,
 revision TEXT NOT NULL,
 PRIMARY KEY(owner,type,id)
);
`

type store struct{ db *sql.DB }

func openStore(ctx context.Context, dir string) (*store, error) {
	db, err := local.OpenSQLite(ctx, dir, "knowledge.sqlite", []string{schema, relationSchema, projectedRelationSchema, searchSchema, indexingSchema})
	if err != nil {
		return nil, err
	}
	return &store{db: db}, nil
}

func (s *store) put(ctx context.Context, resource Resource) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO resources(owner,type,id,title,revision)
 VALUES(?,?,?,?,?) ON CONFLICT(owner,type,id) DO UPDATE SET title=excluded.title,revision=excluded.revision`,
		resource.Ref.Owner, resource.Ref.Type, resource.Ref.ID, resource.Title, resource.Revision)
	return err
}

func (s *store) get(ctx context.Context, ref protocol.ResourceRef) (Resource, error) {
	resource := Resource{Ref: ref}
	err := s.db.QueryRowContext(ctx, "SELECT title,revision FROM resources WHERE owner=? AND type=? AND id=?",
		ref.Owner, ref.Type, ref.ID).Scan(&resource.Title, &resource.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return Resource{}, ErrNotFound
	}
	if err != nil {
		return Resource{}, err
	}
	return resource, nil
}

func (s *store) remove(ctx context.Context, ref protocol.ResourceRef) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM resources WHERE owner=? AND type=? AND id=?", ref.Owner, ref.Type, ref.ID)
	return err
}
