package backend

import (
	"context"
	"database/sql"
	"slices"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
)

const labelSchema = `
CREATE TABLE labels(
 id TEXT PRIMARY KEY, name TEXT NOT NULL, name_key TEXT NOT NULL UNIQUE,
 color TEXT NOT NULL CHECK(color IN ('gray','red','orange','green','blue','purple'))
);
CREATE TABLE task_labels(
 task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
 label_id TEXT NOT NULL REFERENCES labels(id) ON DELETE RESTRICT,
 PRIMARY KEY(task_id,label_id)
);
CREATE INDEX task_labels_label ON task_labels(label_id,task_id);
`

const maxTaskLabels = 32

var labelColors = []string{"gray", "red", "orange", "green", "blue", "purple"}

type Label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type LabelEdit struct {
	Label
	ExpectedName  string `json:"expectedName"`
	ExpectedColor string `json:"expectedColor"`
}

func validateLabel(label Label) (string, error) {
	name, ok := catalogName(label.Name)
	if !ok || !local.ValidID(label.ID) || !slices.Contains(labelColors, label.Color) {
		return "", local.Invalid()
	}
	return name, nil
}

func (s *Store) CreateLabel(ctx context.Context, label Label) error {
	name, err := validateLabel(label)
	if err != nil {
		return err
	}
	return local.Changed(s.ExecContext(ctx, `INSERT INTO labels(id,name,name_key,color)
 SELECT ?,?,?,? WHERE (SELECT count(*) FROM labels)<200 ON CONFLICT DO NOTHING`,
		label.ID, name, strings.ToLower(name), label.Color))
}

func (s *Store) EditLabel(ctx context.Context, edit LabelEdit) error {
	name, err := validateLabel(edit.Label)
	if err != nil {
		return err
	}
	return local.Changed(s.ExecContext(ctx, `UPDATE OR IGNORE labels SET name=?,name_key=?,color=?
 WHERE id=? AND name=? AND color=?`, name, strings.ToLower(name), edit.Color, edit.ID, edit.ExpectedName, edit.ExpectedColor))
}

func (s *Store) DeleteLabel(ctx context.Context, label Label) error {
	if !local.ValidID(label.ID) {
		return local.Invalid()
	}
	return local.Changed(s.ExecContext(ctx, `DELETE FROM labels WHERE id=? AND name=? AND color=?
 AND NOT EXISTS(SELECT 1 FROM task_labels WHERE label_id=?)`, label.ID, label.Name, label.Color, label.ID))
}

func (s *Store) LabelCatalog(ctx context.Context) ([]Label, error) {
	rows, err := s.QueryContext(ctx, "SELECT id,name,color FROM labels ORDER BY name_key,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Label{}
	for rows.Next() {
		var label Label
		if err := rows.Scan(&label.ID, &label.Name, &label.Color); err != nil {
			return nil, err
		}
		items = append(items, label)
	}
	return items, rows.Err()
}

// An omitted list preserves assignments for older clients. An explicit empty
// list clears them. The caller must use the same transaction as the task write.
func replaceTaskLabels(ctx context.Context, tx *sql.Tx, id string, labels []string) error {
	if labels == nil {
		return nil
	}
	if len(labels) > maxTaskLabels {
		return local.Invalid()
	}
	seen := make(map[string]bool, len(labels))
	for _, label := range labels {
		if !local.ValidID(label) || seen[label] {
			return local.Invalid()
		}
		seen[label] = true
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM labels WHERE id=?)", label).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return local.Invalid()
		}
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM task_labels WHERE task_id=?", id); err != nil {
		return err
	}
	for _, label := range labels {
		if _, err := tx.ExecContext(ctx, "INSERT INTO task_labels(task_id,label_id) VALUES(?,?)", id, label); err != nil {
			return err
		}
	}
	return nil
}
