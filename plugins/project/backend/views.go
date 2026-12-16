package backend

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
)

const viewsSchema = `
CREATE TABLE saved_views(
 id TEXT PRIMARY KEY, name TEXT NOT NULL, name_key TEXT NOT NULL UNIQUE,
 revision INTEGER NOT NULL,
 search TEXT NOT NULL, project_id TEXT REFERENCES projects(id) ON DELETE RESTRICT,
 status TEXT REFERENCES task_statuses(id) ON DELETE RESTRICT,
 priority TEXT NOT NULL CHECK(priority IN ('','low','normal','high')),
 label_id TEXT REFERENCES labels(id) ON DELETE RESTRICT,
 sort TEXT NOT NULL CHECK(sort IN ('title','due','priority','manual')),
 layout TEXT NOT NULL CHECK(layout IN ('list','board')),
 group_by TEXT NOT NULL CHECK(group_by IN ('none','status','project','priority')),
 scope TEXT NOT NULL DEFAULT ''
);
CREATE INDEX saved_views_project ON saved_views(project_id);
CREATE INDEX saved_views_status ON saved_views(status);
CREATE INDEX saved_views_label ON saved_views(label_id);
`

type ViewConfig struct {
	Search    string `json:"search"`
	ProjectID string `json:"projectId"`
	Status    string `json:"status"`
	Priority  string `json:"priority"`
	LabelID   string `json:"labelId"`
	Sort      string `json:"sort"`
	Layout    string `json:"layout"`
	GroupBy   string `json:"groupBy"`
	Scope     string `json:"scope"`
}

type SavedView struct {
	Ref
	Name   string     `json:"name"`
	Config ViewConfig `json:"config"`
}

const viewColumns = "id,revision,name,search,coalesce(project_id,''),coalesce(status,''),priority,coalesce(label_id,''),sort,layout,group_by,scope"

func scanView(row scanner, view *SavedView) error {
	c := &view.Config
	return row.Scan(&view.ID, &view.Revision, &view.Name, &c.Search, &c.ProjectID, &c.Status, &c.Priority, &c.LabelID, &c.Sort, &c.Layout, &c.GroupBy, &c.Scope)
}

func (s *Store) GetView(ctx context.Context, id string) (*SavedView, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var view SavedView
	err := scanView(s.QueryRowContext(ctx, "SELECT "+viewColumns+" FROM saved_views WHERE id=?", id), &view)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &view, err
}

func (s *Store) SavedViews(ctx context.Context) ([]SavedView, error) {
	rows, err := s.QueryContext(ctx, "SELECT "+viewColumns+" FROM saved_views ORDER BY name_key,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SavedView{}
	for rows.Next() {
		var view SavedView
		if err := scanView(rows, &view); err != nil {
			return nil, err
		}
		items = append(items, view)
	}
	return items, rows.Err()
}

func (s *Store) SaveView(ctx context.Context, view SavedView) error {
	name, ok := catalogName(view.Name)
	c := view.Config
	if !ok || !local.ValidID(view.ID) || view.Revision < 0 || !local.TextOK(c.Search, 192) || !validScope(c.Scope) ||
		(c.ProjectID != "" && !local.ValidID(c.ProjectID)) ||
		(c.LabelID != "" && !local.ValidID(c.LabelID)) ||
		(c.Status != "" && c.Status != "todo" && c.Status != "doing" && c.Status != "done" && !local.ValidID(c.Status)) ||
		(c.Priority != "" && !slices.Contains(priorities, c.Priority)) ||
		!slices.Contains([]string{"title", "due", "priority", "manual"}, c.Sort) ||
		!slices.Contains([]string{"list", "board"}, c.Layout) ||
		!slices.Contains([]string{"none", "status", "project", "priority"}, c.GroupBy) {
		return local.Invalid()
	}
	args := []any{name, strings.ToLower(name), c.Search, c.ProjectID, c.Status, c.Priority, c.LabelID, c.Sort, c.Layout, c.GroupBy, c.Scope}
	if view.Revision == 0 {
		return local.Changed(s.ExecContext(ctx, `INSERT INTO saved_views(id,revision,name,name_key,search,project_id,status,priority,label_id,sort,layout,group_by,scope)
 SELECT ?,1,?,?,?,nullif(?,''),nullif(?,''),?,nullif(?,''),?,?,?,?
 WHERE (SELECT count(*) FROM saved_views)<200 ON CONFLICT DO NOTHING`, append([]any{view.ID}, args...)...))
	}
	return local.Changed(s.ExecContext(ctx, `UPDATE OR IGNORE saved_views SET name=?,name_key=?,search=?,project_id=nullif(?,''),status=nullif(?,''),priority=?,
 label_id=nullif(?,''),sort=?,layout=?,group_by=?,scope=?,revision=revision+1 WHERE id=? AND revision=?`, append(args, view.ID, view.Revision)...))
}

func (s *Store) DeleteView(ctx context.Context, ref Ref) error {
	if !validRef(ref) {
		return local.Invalid()
	}
	return local.Changed(s.ExecContext(ctx, "DELETE FROM saved_views WHERE id=? AND revision=?", ref.ID, ref.Revision))
}
