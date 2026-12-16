package backend

import (
	"context"
	"database/sql"
	"strings"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const relationsSchema = `
CREATE TABLE task_relations(
 id TEXT PRIMARY KEY, source TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
 target TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK(kind IN ('blocks','related')),
 CHECK(source<>target), CHECK(kind<>'related' OR source<target),
 UNIQUE(source,target,kind)
);
CREATE INDEX task_relations_target ON task_relations(target,kind);
CREATE TABLE task_links(
 id TEXT PRIMARY KEY, task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK(kind IN ('contact','mail','drive')),
 target TEXT NOT NULL, title TEXT NOT NULL,
 UNIQUE(task_id,kind,target)
);
`

// Convert existing pre-release links atomically. Only canonical URI storage is
// used by the live API; the old provider-specific kinds are not accepted.
const resourceLinksSchema = `
CREATE TABLE task_links_next(
 id TEXT PRIMARY KEY, task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
 target_uri TEXT NOT NULL CHECK(length(target_uri) BETWEEN 12 AND 419 AND substr(target_uri,1,7)='milo://'),
 title TEXT NOT NULL, UNIQUE(task_id,target_uri)
);
INSERT INTO task_links_next(id,task_id,target_uri,title)
 SELECT id,task_id,CASE kind
  WHEN 'contact' THEN 'milo://pavlith.contact/contact/' || target
  WHEN 'mail' THEN 'milo://pavlith.mail/message/' || target
  WHEN 'drive' THEN 'milo://pavlith.drive/entry/' || target
 END,title FROM task_links;
DROP TABLE task_links;
ALTER TABLE task_links_next RENAME TO task_links;
`

const maxRelations = protocol.MaxResourceEdges

type Relation struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Title  string `json:"title"`
	Status string `json:"status,omitempty"`
}

type RelationChange struct {
	TaskID string `json:"taskId"`
	Relation
}

type RelationRemove struct {
	TaskID string `json:"taskId"`
	ID     string `json:"id"`
}

// Relations have their own identities and transactions. They do not update a
// task's editable fields or revision. Both endpoints see the same edge.
func (s *Store) Relations(ctx context.Context, id string) ([]Relation, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	rows, err := s.QueryContext(ctx, `SELECT r.id,CASE WHEN r.kind='blocks' AND r.target=? THEN 'blockedBy' ELSE r.kind END,
 t.id,t.title,t.status FROM task_relations r JOIN tasks t ON t.id=CASE WHEN r.source=? THEN r.target ELSE r.source END
 WHERE r.source=? OR r.target=?
 UNION ALL SELECT id,'references',target_uri,title,'' FROM task_links WHERE task_id=?
 ORDER BY 2,4,1`, id, id, id, id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Relation{}
	for rows.Next() {
		var item Relation
		if err := rows.Scan(&item.ID, &item.Kind, &item.Target, &item.Title, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func relationCapacity(ctx context.Context, tx *sql.Tx, id string) error {
	var exists bool
	var count int
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM tasks WHERE id=?),
 (SELECT count(*) FROM task_relations WHERE source=? OR target=?) +
 (SELECT count(*) FROM task_links WHERE task_id=?)`, id, id, id, id).Scan(&exists, &count)
	if err != nil {
		return err
	}
	if !exists || count >= maxRelations {
		return local.Unavailable()
	}
	return nil
}

func relationIDAvailable(ctx context.Context, tx *sql.Tx, id string) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM task_relations WHERE id=? UNION ALL SELECT 1 FROM task_links WHERE id=?)", id, id).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return local.Invalid()
	}
	return nil
}

func (s *Store) AddRelation(ctx context.Context, change RelationChange) error {
	if !local.ValidID(change.TaskID) || !local.ValidID(change.ID) {
		return local.Invalid()
	}
	switch change.Kind {
	case "blocks", "blockedBy", "related":
		if !local.ValidID(change.Target) || change.TaskID == change.Target {
			return local.Invalid()
		}
		return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
			if err := relationIDAvailable(ctx, tx, change.ID); err != nil {
				return err
			}
			for _, id := range []string{change.TaskID, change.Target} {
				if err := relationCapacity(ctx, tx, id); err != nil {
					return err
				}
			}
			source, target, kind := change.TaskID, change.Target, change.Kind
			if kind == "blockedBy" {
				source, target, kind = target, source, "blocks"
			}
			if kind == "related" && source > target {
				source, target = target, source
			}
			if kind == "blocks" {
				// Reject cycles of any length, including reverse edges.
				var cycle bool
				err := tx.QueryRowContext(ctx, `WITH RECURSIVE reach(id) AS (
 SELECT ? UNION SELECT r.target FROM task_relations r JOIN reach ON r.source=reach.id WHERE r.kind='blocks'
 ) SELECT EXISTS(SELECT 1 FROM reach WHERE id=?)`, target, source).Scan(&cycle)
				if err != nil {
					return err
				}
				if cycle {
					return local.Invalid()
				}
			}
			return local.Changed(tx.ExecContext(ctx, "INSERT INTO task_relations(id,source,target,kind) VALUES(?,?,?,?) ON CONFLICT DO NOTHING", change.ID, source, target, kind))
		})
	case "references":
		target, err := protocol.ParseResourceRef(change.Target)
		if err != nil || target == (protocol.ResourceRef{Owner: ID, Type: "task", ID: change.TaskID}) {
			return local.Invalid()
		}
		title := strings.Join(strings.Fields(change.Title), " ")
		if title == "" || !local.TextOK(title, 220) || strings.ContainsFunc(title, unicode.IsControl) {
			return local.Invalid()
		}
		return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
			if err := relationIDAvailable(ctx, tx, change.ID); err != nil {
				return err
			}
			if err := relationCapacity(ctx, tx, change.TaskID); err != nil {
				return err
			}
			return local.Changed(tx.ExecContext(ctx, "INSERT INTO task_links(id,task_id,target_uri,title) VALUES(?,?,?,?) ON CONFLICT DO NOTHING",
				change.ID, change.TaskID, target.URI(), title))
		})
	default:
		return local.Invalid()
	}
}

func (s *Store) RemoveRelation(ctx context.Context, input RelationRemove) error {
	if !local.ValidID(input.ID) || !local.ValidID(input.TaskID) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "DELETE FROM task_relations WHERE id=? AND (source=? OR target=?)", input.ID, input.TaskID, input.TaskID)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil || n > 0 {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, "DELETE FROM task_links WHERE id=? AND task_id=?", input.ID, input.TaskID))
	})
}
