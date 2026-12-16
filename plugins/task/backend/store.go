package backend

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
	_ "modernc.org/sqlite"
)

const ID = "pavlith.task"
const pageSize = 24

var priorities = []string{"low", "normal", "high"}

const schema = `
CREATE TABLE tasks(
 id TEXT PRIMARY KEY, parent TEXT REFERENCES tasks(id) ON DELETE SET NULL,
 title TEXT NOT NULL, title_key TEXT NOT NULL, notes TEXT NOT NULL,
 project TEXT NOT NULL, project_key TEXT NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('todo','doing','done')),
 priority TEXT NOT NULL CHECK(priority IN ('low','normal','high')),
 due TEXT NOT NULL, search TEXT NOT NULL, revision INTEGER NOT NULL, updated INTEGER NOT NULL
);
CREATE INDEX tasks_title ON tasks(title_key,id);
CREATE INDEX tasks_due ON tasks(due,id);
CREATE INDEX tasks_parent ON tasks(parent);
CREATE INDEX tasks_project ON tasks(project_key,status,title_key);
`

type Store struct{ *sql.DB }

func Open(ctx context.Context, dir string) (*Store, error) {
	db, err := local.OpenSQLite(ctx, dir, "tasks.sqlite", []string{schema, preferencesSchema, domainSchema, labelSchema, orderSchema, viewsSchema, scopeSchema, relationsSchema})
	if err != nil {
		return nil, err
	}
	return &Store{db}, nil
}

type Ref struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
}

type Task struct {
	Ref
	Parent    string `json:"parent"`
	Title     string `json:"title"`
	Notes     string `json:"notes"`
	Project   string `json:"project"`
	ProjectID string `json:"projectId"`
	Status    string `json:"status"`
	Priority  string `json:"priority"`
	Due       string `json:"due"`
	Updated   int64  `json:"updated"`
	LabelIDs  []string `json:"labelIds"`
	ChildCount int `json:"childCount"`
	// ProjectSelection is write-only. Nil retains legacy name-based editing.
	ProjectSelection *string `json:"projectSelection,omitempty"`
}

const taskRows = " FROM tasks LEFT JOIN projects p ON p.id=tasks.project_id"
const labelColumn = ",coalesce((SELECT group_concat(label_id) FROM (SELECT label_id FROM task_labels WHERE task_id=tasks.id ORDER BY label_id)),'')"
const childCountColumn = ",(SELECT count(*) FROM tasks child WHERE child.parent=tasks.id)"
const columns = "tasks.id,revision,coalesce(parent,''),title,notes,coalesce(p.name,''),coalesce(project_id,''),status,priority,due,updated" + labelColumn + childCountColumn
const listColumns = "tasks.id,revision,coalesce(parent,''),title,'' AS notes,coalesce(p.name,''),coalesce(project_id,''),status,priority,due,updated" + labelColumn + childCountColumn

type scanner interface{ Scan(...any) error }

func scanTask(row scanner, task *Task, extra ...any) error {
	var labels string
	err := row.Scan(append([]any{&task.ID, &task.Revision, &task.Parent, &task.Title, &task.Notes, &task.Project,
		&task.ProjectID, &task.Status, &task.Priority, &task.Due, &task.Updated, &labels, &task.ChildCount}, extra...)...)
	task.LabelIDs = []string{}
	if labels != "" {
		task.LabelIDs = strings.Split(labels, ",")
	}
	return err
}

func (s *Store) Get(ctx context.Context, id string) (*Task, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var task Task
	err := scanTask(s.QueryRowContext(ctx, "SELECT "+columns+taskRows+" WHERE tasks.id=?", id), &task)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &task, err
}

func (s *Store) Save(ctx context.Context, task Task) error {
	task.Title, task.Project = strings.TrimSpace(task.Title), strings.TrimSpace(task.Project)
	if !local.ValidID(task.ID) || task.Revision < 0 || !local.TextOK(task.Title, 220) || task.Title == "" ||
		!local.TextOK(task.Project, 120) || !local.TextOK(task.Notes, 3800) ||
		!slices.Contains(priorities, task.Priority) || strings.ContainsFunc(task.Title+task.Project, unicode.IsControl) ||
		(task.Parent != "" && (!local.ValidID(task.Parent) || task.Parent == task.ID)) {
		return local.Invalid()
	}
	if task.Due != "" {
		if _, err := time.Parse(time.DateOnly, task.Due); err != nil {
			return local.Invalid()
		}
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := validateStatus(ctx, tx, task.Status); err != nil {
			return err
		}
		var projectID string
		if task.ProjectSelection != nil || (task.Revision == 0 && task.ProjectID != "") {
			// An explicit selection can assign or clear a project without
			// resurrecting a renamed/deleted project from an old draft.
			id := task.ProjectID
			if task.ProjectSelection != nil {
				id = *task.ProjectSelection
			}
			if id != "" {
				if !local.ValidID(id) {
					return local.Invalid()
				}
				if err := tx.QueryRowContext(ctx, "SELECT id FROM projects WHERE id=?", id).Scan(&projectID); err != nil {
					if errors.Is(err, sql.ErrNoRows) {
						return local.Unavailable()
					}
					return err
				}
			}
		} else {
			// Existing name-based editor updates stay backward compatible.
			var err error
			projectID, err = resolveProject(ctx, tx, task.Project)
			if err != nil {
				return err
			}
		}
		now := time.Now().UnixMilli()
		args := []any{task.Title, strings.ToLower(task.Title), task.Notes, projectID,
			task.Status, task.Priority, task.Due, strings.ToLower(task.Title + " " + task.Notes), now}
		if task.Revision == 0 {
			if err := local.Changed(tx.ExecContext(ctx, `INSERT INTO tasks(id,parent,title,title_key,notes,project_id,status,priority,due,search,updated,revision,sort_order)
 SELECT ?,nullif(?,''),?,?,?,nullif(?,''),?,?,?,?,?,1,(SELECT coalesce(max(sort_order),0)+1 FROM tasks) WHERE ?='' OR EXISTS(SELECT 1 FROM tasks WHERE id=?) ON CONFLICT DO NOTHING`,
				append(append([]any{task.ID, task.Parent}, args...), task.Parent, task.Parent)...)); err != nil {
				return err
			}
		} else if err := local.Changed(tx.ExecContext(ctx, `UPDATE tasks SET title=?,title_key=?,notes=?,project_id=nullif(?,''),status=?,
 priority=?,due=?,search=?,updated=?,revision=revision+1 WHERE id=? AND revision=? AND coalesce(parent,'')=?`,
			append(args, task.ID, task.Revision, task.Parent)...)); err != nil {
			return err
		}
		return replaceTaskLabels(ctx, tx, task.ID, task.LabelIDs)
	})
}

type StatusChange struct {
	Ref
	Status string `json:"status"`
}

func (s *Store) SetStatus(ctx context.Context, change StatusChange) error {
	if !validRef(change.Ref) {
		return local.Invalid()
	}
	if err := validateStatus(ctx, s.DB, change.Status); err != nil {
		return err
	}
	return local.Changed(s.ExecContext(ctx, "UPDATE tasks SET status=?,updated=?,revision=revision+1 WHERE id=? AND revision=?",
		change.Status, time.Now().UnixMilli(), change.ID, change.Revision))
}

func validRef(ref Ref) bool {
	return local.ValidID(ref.ID) && ref.Revision > 0
}

func (s *Store) Delete(ctx context.Context, ref Ref) error {
	if !validRef(ref) {
		return local.Invalid()
	}
	return local.Transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE tasks SET revision=revision+1 WHERE parent=?", ref.ID); err != nil {
			return err
		}
		return local.Changed(tx.ExecContext(ctx, "DELETE FROM tasks WHERE id=? AND revision=?", ref.ID, ref.Revision))
	})
}

type ListRequest struct {
	Search    string `json:"search"`
	Project   string `json:"project"`
	ProjectID string `json:"projectId"`
	Status    string `json:"status"`
	Priority  string `json:"priority"`
	Sort      string `json:"sort"`
	Parent    string `json:"parent"`
	After     string `json:"after"`
	LabelID   string `json:"labelId"`
	Scope     string `json:"scope"`
	Today     string `json:"today"`
	RootsOnly bool   `json:"rootsOnly"`
}

type Page struct {
	Items []Task `json:"items"`
	Next  string `json:"next"`
}

func (s *Store) listConditions(ctx context.Context, input ListRequest) ([]string, []any, error) {
	if !local.TextOK(input.Search, 192) || !local.TextOK(input.Project, 120) ||
		(input.Parent != "" && (!local.ValidID(input.Parent) || input.RootsOnly)) ||
		(input.ProjectID != "" && !local.ValidID(input.ProjectID)) ||
		(input.LabelID != "" && !local.ValidID(input.LabelID)) ||
		(input.Priority != "" && !slices.Contains(priorities, input.Priority)) {
		return nil, nil, local.Invalid()
	}
	if input.Status != "" {
		if err := validateStatus(ctx, s.DB, input.Status); err != nil {
			return nil, nil, err
		}
	}
	conditions, args, err := scopeConditions(input.Scope, input.Today)
	if err != nil {
		return nil, nil, err
	}
	conditions = append(conditions, "1=1")
	add := func(condition, value string) {
		if value != "" {
			conditions = append(conditions, condition)
			args = append(args, value)
		}
	}
	for _, term := range strings.Fields(strings.ToLower(input.Search)) {
		add("instr(search || ' ' || coalesce(p.name_key,''),?)>0", term)
	}
	add("p.name_key=?", strings.ToLower(input.Project))
	add("project_id=?", input.ProjectID)
	add("status=?", input.Status)
	add("priority=?", input.Priority)
	add("parent=?", input.Parent)
	add("EXISTS(SELECT 1 FROM task_labels WHERE task_id=tasks.id AND label_id=?)", input.LabelID)
	if input.RootsOnly {
		conditions = append(conditions, "tasks.parent IS NULL")
	}
	return conditions, args, nil
}

func (s *Store) List(ctx context.Context, input ListRequest) (Page, error) {
	page := Page{Items: []Task{}}
	cursor, err := local.DecodeCursor(input.After)
	if err != nil {
		return page, local.Invalid()
	}
	conditions, args, err := s.listConditions(ctx, input)
	if err != nil {
		return page, err
	}
	key := "title_key"
	switch input.Sort {
	case "", "title":
	case "due":
		key = "CASE WHEN due='' THEN '9999-99-99' ELSE due END"
	case "manual":
		key = "printf('%020d',sort_order)"
	case "priority":
		key = "CASE priority WHEN 'high' THEN '0' WHEN 'normal' THEN '1' ELSE '2' END || title_key"
	default:
		return page, local.Invalid()
	}
	if cursor.ID != "" {
		conditions = append(conditions, "("+key+",tasks.id)>(?,?)")
		args = append(args, cursor.Key, cursor.ID)
	}
	rows, err := s.QueryContext(ctx, "SELECT "+listColumns+","+key+taskRows+" WHERE "+
		strings.Join(conditions, " AND ")+" ORDER BY "+key+",tasks.id LIMIT ?", append(args, pageSize+1)...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(page.Items) == pageSize {
			page.Next = cursor.Encode()
			break
		}
		var item Task
		if err := scanTask(rows, &item, &cursor.Key); err != nil {
			return page, err
		}
		cursor.ID = item.ID
		page.Items = append(page.Items, item)
	}
	return page, rows.Err()
}

// StatusCounts uses precisely the list filters, without the page cursor.
func (s *Store) StatusCounts(ctx context.Context, input ListRequest) (map[string]int, error) {
	conditions, args, err := s.listConditions(ctx, input)
	if err != nil {
		return nil, err
	}
	rows, err := s.QueryContext(ctx, "SELECT tasks.status,count(*)"+taskRows+" WHERE "+strings.Join(conditions, " AND ")+" GROUP BY tasks.status", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		counts[status] = count
	}
	return counts, rows.Err()
}
