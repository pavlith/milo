package knowledge

import (
	"context"
	"database/sql"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// K03b projection edges have a separate origin from explicit native Link.
const projectedRelationSchema = `ALTER TABLE relations ADD COLUMN projected INTEGER NOT NULL DEFAULT 0 CHECK(projected IN (0,1));`

func (s *store) replaceProjected(ctx context.Context, ref protocol.ResourceRef, edges []Relation) error {
	return local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM resources WHERE owner=? AND type=? AND id=?)", ref.Owner, ref.Type, ref.ID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
		wanted := make(map[Relation]bool, len(edges))
		for _, edge := range edges {
			wanted[edge] = true
		}
		rows, err := tx.QueryContext(ctx, `SELECT seq,target_owner,target_type,target_id,kind FROM relations
 WHERE source_owner=? AND source_type=? AND source_id=? AND projected=1`, ref.Owner, ref.Type, ref.ID)
		if err != nil {
			return err
		}
		var stale []int64
		for rows.Next() {
			var seq int64
			r := Relation{Source: ref}
			if err := rows.Scan(&seq, &r.Target.Owner, &r.Target.Type, &r.Target.ID, &r.Kind); err != nil {
				rows.Close()
				return err
			}
			if !wanted[r] {
				stale = append(stale, seq)
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		for _, seq := range stale {
			if _, err := tx.ExecContext(ctx, "DELETE FROM relations WHERE seq=?", seq); err != nil {
				return err
			}
		}
		for _, edge := range edges {
			if _, err := tx.ExecContext(ctx, `INSERT INTO relations(source_owner,source_type,source_id,target_owner,target_type,target_id,kind,projected)
 VALUES(?,?,?,?,?,?,?,1) ON CONFLICT(source_owner,source_type,source_id,target_owner,target_type,target_id,kind) DO NOTHING`, relationArgs(edge)...); err != nil {
				return err
			}
		}
		return nil
	})
}
