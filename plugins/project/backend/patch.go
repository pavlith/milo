package backend

import (
	"context"
	"database/sql"
	"slices"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

const maxTaskSelection = 64

type TaskPatch struct {
	Tasks []Ref  `json:"tasks"`
	Field string `json:"field"`
	Value string `json:"value"`
}

// PatchTasks updates only the requested property. A list item deliberately
// omits task notes and must never be sent as a full task save.
func (s *Store) PatchTasks(ctx context.Context, patch TaskPatch) error {
	if len(patch.Tasks) == 0 || len(patch.Tasks) > maxTaskSelection {
		return local.Invalid()
	}
	seen := make(map[string]bool, len(patch.Tasks))
	for _, ref := range patch.Tasks {
		if !validRef(ref) || seen[ref.ID] {
			return local.Invalid()
		}
		seen[ref.ID] = true
	}

	// Select the SQL from a closed set; field names never enter SQL directly.
	var statement string
	switch patch.Field {
	case "status":
		statement = "UPDATE tasks SET status=?,updated=?,revision=revision+1 WHERE id=? AND revision=?"
	case "priority":
		if !slices.Contains(priorities, patch.Value) {
			return local.Invalid()
		}
		statement = "UPDATE tasks SET priority=?,updated=?,revision=revision+1 WHERE id=? AND revision=?"
	case "due":
		if patch.Value != "" {
			if _, err := time.Parse(time.DateOnly, patch.Value); err != nil {
				return local.Invalid()
			}
		}
		statement = "UPDATE tasks SET due=?,updated=?,revision=revision+1 WHERE id=? AND revision=?"
	default:
		return local.Invalid()
	}

	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if patch.Field == "status" {
			if err := validateStatus(ctx, tx, patch.Value); err != nil {
				return err
			}
		}
		now := time.Now().UnixMilli()
		for _, ref := range patch.Tasks {
			if err := local.Changed(tx.ExecContext(ctx, statement, patch.Value, now, ref.ID, ref.Revision)); err != nil {
				return err
			}
		}
		return nil
	})
}
