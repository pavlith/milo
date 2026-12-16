package backend

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"

	"github.com/pavlith/milo/sdk/go/local"
)

func randomID() string {
	var bytes [16]byte
	_, _ = rand.Read(bytes[:])
	return hex.EncodeToString(bytes[:])
}

func (s *Store) copy(ctx context.Context, ref Ref, parent string) error {
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := checkParent(ctx, tx, parent); err != nil {
			return err
		}
		source, err := entryByID(ctx, tx, ref.ID)
		if err != nil {
			return err
		}
		if source.Revision != ref.Revision {
			return local.Unavailable()
		}
		type node struct{ id, parent string }
		rows, err := tx.QueryContext(ctx, `WITH RECURSIVE tree(id,parent,depth) AS (
			SELECT id,parent,0 FROM entries WHERE id=?
			UNION ALL SELECT e.id,e.parent,t.depth+1 FROM entries e JOIN tree t ON t.id=e.parent WHERE e.trashed=0
		) SELECT id,coalesce(parent,'') FROM tree ORDER BY depth`, ref.ID)
		if err != nil {
			return err
		}
		var nodes []node
		for rows.Next() {
			var item node
			if err := rows.Scan(&item.id, &item.parent); err != nil {
				rows.Close()
				return err
			}
			if item.id == parent {
				rows.Close()
				return local.Invalid()
			}
			nodes = append(nodes, item)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		ids := make(map[string]string, len(nodes))
		for _, item := range nodes {
			id := randomID()
			destination := ids[item.parent]
			if item.id == ref.ID {
				destination = parent
			}
			if err := local.Changed(tx.ExecContext(ctx, `INSERT OR IGNORE INTO entries
				(id,parent,kind,name,name_key,revision,updated,current_version,created)
				SELECT ?,nullif(?,''),kind,name,name_key,1,updated,current_version,created FROM entries WHERE id=?`, id, destination, item.id)); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO versions SELECT ?,version,size,mime,created FROM versions WHERE entry=?`, id, item.id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO contents SELECT ?,version,offset,bytes FROM contents WHERE entry=?`, id, item.id); err != nil {
				return err
			}
			ids[item.id] = id
		}
		return nil
	})
}
