package backend

import (
	"context"
	"database/sql"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
)

type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Status struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Position  int    `json:"position"`
	Color     string `json:"color"`
	IsDefault bool   `json:"isDefault"`
}

// resolveProject keeps the existing name-based editor compatible while tasks
// reference a stable project ID. The surrounding save transaction rolls back
// newly created projects on stale or otherwise failed task writes.
func resolveProject(ctx context.Context, tx *sql.Tx, name string) (string, error) {
	if name == "" {
		return "", nil
	}
	key := strings.ToLower(name)
	if _, err := tx.ExecContext(ctx, `INSERT INTO projects(id,name,name_key)
 VALUES(lower(hex(randomblob(16))),?,?) ON CONFLICT(name_key) DO NOTHING`, name, key); err != nil {
		return "", err
	}
	var id string
	err := tx.QueryRowContext(ctx, "SELECT id FROM projects WHERE name_key=?", key).Scan(&id)
	return id, err
}

type statusQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func validateStatus(ctx context.Context, db statusQuerier, id string) error {
	var exists bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM task_statuses WHERE id=?)", id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return local.Invalid()
	}
	return nil
}

func (s *Store) ProjectCatalog(ctx context.Context) ([]Project, error) {
	rows, err := s.QueryContext(ctx, "SELECT id,name FROM projects ORDER BY name_key,id LIMIT 200")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Project{}
	for rows.Next() {
		var item Project
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) Projects(ctx context.Context) ([]string, error) {
	items, err := s.ProjectCatalog(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.Name)
	}
	return names, nil
}

func (s *Store) StatusCatalog(ctx context.Context) ([]Status, error) {
	rows, err := s.QueryContext(ctx, "SELECT id,name,category,position,color,is_default FROM task_statuses ORDER BY position")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Status{}
	for rows.Next() {
		var item Status
		if err := rows.Scan(&item.ID, &item.Name, &item.Category, &item.Position, &item.Color, &item.IsDefault); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
