package graph

import (
	"context"
	"database/sql"
	"errors"

	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data/native"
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

type store struct{ db *native.Repository }

func (s *store) put(ctx context.Context, resource Resource) error {
	_, err := s.db.Write(ctx, native.Change{Resource: resource.Ref, Operation: "upsert"}, `INSERT INTO resources(owner,type,id,title,revision)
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
	_, err := s.db.Write(ctx, native.Change{Resource: ref, Operation: "delete"}, "DELETE FROM resources WHERE owner=? AND type=? AND id=?", ref.Owner, ref.Type, ref.ID)
	return err
}
