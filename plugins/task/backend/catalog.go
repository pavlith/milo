package backend

import (
	"context"
	"database/sql"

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
