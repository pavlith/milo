package graph

import (
	"context"
	"database/sql"

	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/data/native"
)

const relationSchema = `
CREATE TABLE relations (
 seq INTEGER PRIMARY KEY AUTOINCREMENT,
 source_owner TEXT NOT NULL,
 source_type TEXT NOT NULL,
 source_id TEXT NOT NULL,
 target_owner TEXT NOT NULL,
 target_type TEXT NOT NULL,
 target_id TEXT NOT NULL,
 kind TEXT NOT NULL,
 projected INTEGER NOT NULL DEFAULT 0 CHECK(projected IN (0,1)),
 FOREIGN KEY(source_owner,source_type,source_id) REFERENCES resources(owner,type,id) ON DELETE CASCADE,
 FOREIGN KEY(target_owner,target_type,target_id) REFERENCES resources(owner,type,id) ON DELETE CASCADE,
 CHECK(source_owner<>target_owner OR source_type<>target_type OR source_id<>target_id),
 UNIQUE(source_owner,source_type,source_id,target_owner,target_type,target_id,kind)
);
CREATE INDEX relations_source ON relations(source_owner,source_type,source_id,seq);
CREATE INDEX relations_target ON relations(target_owner,target_type,target_id,seq);
`

// Data typed references use the same relation kind as Pages. Update only the
// rebuildable projection. A canonical edge already present wins a collision.
const dataReferenceKindMigration = `
UPDATE OR IGNORE relations SET kind='references'
 WHERE source_owner='milo.data' AND projected=1 AND kind='reference';
DELETE FROM relations WHERE source_owner='milo.data' AND projected=1 AND kind='reference';
`

func relationArgs(r Relation) []any {
	return []any{r.Source.Owner, r.Source.Type, r.Source.ID, r.Target.Owner, r.Target.Type, r.Target.ID, r.Kind}
}

func (s *store) link(ctx context.Context, relation Relation) error {
	return s.db.Mutate(ctx, []native.Change{{Resource: relation.Source, Operation: "link"}}, func(tx *sql.Tx) error {
		for _, ref := range []protocol.ResourceRef{relation.Source, relation.Target} {
			var exists bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM resources WHERE owner=? AND type=? AND id=?)",
				ref.Owner, ref.Type, ref.ID).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				return ErrNotFound
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO relations(source_owner,source_type,source_id,target_owner,target_type,target_id,kind)
 VALUES(?,?,?,?,?,?,?) ON CONFLICT(source_owner,source_type,source_id,target_owner,target_type,target_id,kind) DO UPDATE SET projected=0`, relationArgs(relation)...)
		return err
	})
}

func (s *store) unlink(ctx context.Context, relation Relation) error {
	_, err := s.db.Write(ctx, native.Change{Resource: relation.Source, Operation: "unlink"}, `DELETE FROM relations WHERE source_owner=? AND source_type=? AND source_id=?
 AND target_owner=? AND target_type=? AND target_id=? AND kind=?`, relationArgs(relation)...)
	return err
}

func (s *store) relations(ctx context.Context, ref protocol.ResourceRef, direction Direction, after int64, limit int) (RelationPage, error) {
	const columns = "SELECT seq,source_owner,source_type,source_id,target_owner,target_type,target_id,kind FROM relations WHERE "
	filter := "source_owner=? AND source_type=? AND source_id=?"
	if direction == Incoming {
		filter = "target_owner=? AND target_type=? AND target_id=?"
	}
	rows, err := s.db.QueryContext(ctx, columns+filter+" AND seq>? ORDER BY seq LIMIT ?", ref.Owner, ref.Type, ref.ID, after, limit+1)
	if err != nil {
		return RelationPage{}, err
	}
	defer rows.Close()
	page := RelationPage{Items: make([]Relation, 0, limit)}
	var last int64
	for rows.Next() {
		var seq int64
		var r Relation
		if err := rows.Scan(&seq, &r.Source.Owner, &r.Source.Type, &r.Source.ID, &r.Target.Owner, &r.Target.Type, &r.Target.ID, &r.Kind); err != nil {
			return RelationPage{}, err
		}
		if len(page.Items) == limit {
			page.Next = last
			break
		}
		page.Items = append(page.Items, r)
		last = seq
	}
	if err := rows.Err(); err != nil {
		return RelationPage{}, err
	}
	return page, nil
}
