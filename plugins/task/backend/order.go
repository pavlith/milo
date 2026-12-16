package backend

import (
	"context"
	"database/sql"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

const orderSchema = `
ALTER TABLE tasks ADD COLUMN sort_order INTEGER NOT NULL DEFAULT 0;
WITH ranked AS (
 SELECT id, row_number() OVER (ORDER BY title_key,id) AS position FROM tasks
)
UPDATE tasks SET sort_order=(SELECT position FROM ranked WHERE ranked.id=tasks.id);
CREATE INDEX tasks_order ON tasks(sort_order,id);
CREATE INDEX tasks_status_order ON tasks(status,sort_order,id);
`

// Move uses the global manual order shared by List and Board. An explicit
// status changes the task's column; an omitted status leaves it unchanged.
// Anchors are revision checked, so a stale drag cannot target a moved card.
type MoveRequest struct {
	Ref
	Status    string `json:"status"`
	Anchor    *Ref   `json:"anchor"`
	Placement string `json:"placement"`
}

func (s *Store) Move(ctx context.Context, req MoveRequest) error {
	if !validRef(req.Ref) {
		return local.Invalid()
	}
	switch req.Placement {
	case "before", "after":
		if req.Anchor == nil || !validRef(*req.Anchor) || req.Anchor.ID == req.ID {
			return local.Invalid()
		}
	case "end":
		if req.Anchor != nil {
			return local.Invalid()
		}
	default:
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		var current int64
		var status string
		if err := tx.QueryRowContext(ctx, "SELECT sort_order,status FROM tasks WHERE id=? AND revision=?", req.ID, req.Revision).Scan(&current, &status); err != nil {
			if err == sql.ErrNoRows {
				return local.Unavailable()
			}
			return err
		}
		if req.Status != "" {
			if err := validateStatus(ctx, tx, req.Status); err != nil {
				return err
			}
			status = req.Status
		}
		var position int64
		if req.Anchor != nil {
			var anchorStatus string
			if err := tx.QueryRowContext(ctx, "SELECT sort_order,status FROM tasks WHERE id=? AND revision=?", req.Anchor.ID, req.Anchor.Revision).Scan(&position, &anchorStatus); err != nil {
				if err == sql.ErrNoRows {
					return local.Unavailable()
				}
				return err
			}
			if req.Status != "" && anchorStatus != req.Status {
				return local.Invalid()
			}
			if req.Placement == "after" {
				position++
			}
		} else {
			// A column drop appends after its last task, including unloaded cards.
			// Empty columns (or an unscoped end) append at the global end.
			var last sql.NullInt64
			if req.Status != "" {
				if err := tx.QueryRowContext(ctx, "SELECT max(sort_order) FROM tasks WHERE status=? AND id<>?", status, req.ID).Scan(&last); err != nil {
					return err
				}
			}
			if !last.Valid {
				if err := tx.QueryRowContext(ctx, "SELECT max(sort_order) FROM tasks").Scan(&last); err != nil {
					return err
				}
			}
			position = last.Int64 + 1
		}
		if current < position {
			position--
			if _, err := tx.ExecContext(ctx, "UPDATE tasks SET sort_order=sort_order-1 WHERE sort_order>? AND sort_order<=?", current, position); err != nil {
				return err
			}
		} else if current > position {
			if _, err := tx.ExecContext(ctx, "UPDATE tasks SET sort_order=sort_order+1 WHERE sort_order>=? AND sort_order<?", position, current); err != nil {
				return err
			}
		}
		return local.Changed(tx.ExecContext(ctx, "UPDATE tasks SET sort_order=?,status=?,updated=?,revision=revision+1 WHERE id=? AND revision=?",
			position, status, time.Now().UnixMilli(), req.ID, req.Revision))
	})
}
