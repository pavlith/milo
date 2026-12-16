package backend

import (
	"context"
	"database/sql"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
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

const maxRelations = 64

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

var contactID = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

func externalTarget(kind, id string) bool {
	switch kind {
	case "contact":
		return contactID.MatchString(id)
	case "mail":
		n, err := strconv.ParseInt(id, 10, 64)
		return err == nil && n > 0 && strconv.FormatInt(n, 10) == id
	case "drive":
		return local.ValidID(id)
	}
	return false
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
 UNION ALL SELECT id,kind,target,title,'' FROM task_links WHERE task_id=?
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
	case "contact", "mail", "drive":
		title := strings.Join(strings.Fields(change.Title), " ")
		if !externalTarget(change.Kind, change.Target) || title == "" || !local.TextOK(title, 220) || strings.ContainsFunc(title, unicode.IsControl) {
			return local.Invalid()
		}
		return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
			if err := relationIDAvailable(ctx, tx, change.ID); err != nil {
				return err
			}
			if err := relationCapacity(ctx, tx, change.TaskID); err != nil {
				return err
			}
			return local.Changed(tx.ExecContext(ctx, "INSERT INTO task_links(id,task_id,kind,target,title) VALUES(?,?,?,?,?) ON CONFLICT DO NOTHING",
				change.ID, change.TaskID, change.Kind, change.Target, title))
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
