package backend

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
)

var statusCategories = []string{"backlog", "unstarted", "started", "completed", "cancelled"}

func catalogName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	return name, name != "" && local.TextOK(name, 120) && !strings.ContainsFunc(name, unicode.IsControl)
}

func (s *Store) CreateProject(ctx context.Context, project Project) error {
	name, ok := catalogName(project.Name)
	if !ok || !local.ValidID(project.ID) {
		return local.Invalid()
	}
	return local.Changed(s.ExecContext(ctx, `INSERT INTO projects(id,name,name_key)
 VALUES(?,?,?) ON CONFLICT DO NOTHING`, project.ID, name, strings.ToLower(name)))
}

type ProjectRename struct {
	ID           string `json:"id"`
	ExpectedName string `json:"expectedName"`
	Name         string `json:"name"`
}

func (s *Store) RenameProject(ctx context.Context, change ProjectRename) error {
	name, ok := catalogName(change.Name)
	if !ok || !local.ValidID(change.ID) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := local.Changed(tx.ExecContext(ctx, `UPDATE OR IGNORE projects
 SET name=?,name_key=? WHERE id=? AND name=?`, name, strings.ToLower(name), change.ID, change.ExpectedName)); err != nil {
			return err
		}
		// Invalidate stale task editors so they cannot recreate the old project.
		_, err := tx.ExecContext(ctx, "UPDATE tasks SET revision=revision+1,updated=? WHERE project_id=?", time.Now().UnixMilli(), change.ID)
		return err
	})
}

func (s *Store) DeleteProject(ctx context.Context, project Project) error {
	if !local.ValidID(project.ID) {
		return local.Invalid()
	}
	// Only empty projects may be removed; never silently detach tasks.
	return local.Changed(s.ExecContext(ctx, `DELETE FROM projects WHERE id=? AND name=?
 AND NOT EXISTS(SELECT 1 FROM tasks WHERE project_id=?)`, project.ID, project.Name, project.ID))
}

type CustomStatus struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type StatusEdit struct {
	CustomStatus
	ExpectedName     string `json:"expectedName"`
	ExpectedCategory string `json:"expectedCategory"`
}

func validateCustomStatus(value CustomStatus) (string, error) {
	name, ok := catalogName(value.Name)
	if !ok || !local.ValidID(value.ID) || !slices.Contains(statusCategories, value.Category) {
		return "", local.Invalid()
	}
	return name, nil
}

func uniqueStatusName(ctx context.Context, tx *sql.Tx, id, name string) error {
	rows, err := tx.QueryContext(ctx, "SELECT name FROM task_statuses WHERE id<>?", id)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var existing string
		if err := rows.Scan(&existing); err != nil {
			return err
		}
		if strings.EqualFold(existing, name) {
			return local.Invalid()
		}
	}
	return rows.Err()
}

func (s *Store) CreateStatus(ctx context.Context, value CustomStatus) error {
	name, err := validateCustomStatus(value)
	if err != nil {
		return err
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := uniqueStatusName(ctx, tx, value.ID, name); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, `INSERT INTO task_statuses(id,name,category,position,is_default)
 SELECT ?,?,?,coalesce(max(position),-1)+1,0 FROM task_statuses HAVING count(*)<64
 ON CONFLICT DO NOTHING`, value.ID, name, value.Category))
	})
}

func (s *Store) EditStatus(ctx context.Context, value StatusEdit) error {
	name, err := validateCustomStatus(value.CustomStatus)
	if err != nil {
		return err
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := uniqueStatusName(ctx, tx, value.ID, name); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, `UPDATE task_statuses SET name=?,category=?
 WHERE id=? AND is_default=0 AND name=? AND category=?`, name, value.Category, value.ID, value.ExpectedName, value.ExpectedCategory))
	})
}

func (s *Store) DeleteStatus(ctx context.Context, value CustomStatus) error {
	if !local.ValidID(value.ID) {
		return local.Invalid()
	}
	return local.Changed(s.ExecContext(ctx, `DELETE FROM task_statuses WHERE id=? AND name=? AND category=? AND is_default=0
 AND NOT EXISTS(SELECT 1 FROM tasks WHERE status=?)`, value.ID, value.Name, value.Category, value.ID))
}
