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

var statuses = []string{"todo", "doing", "done"}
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
	db, err := local.OpenSQLite(ctx, dir, "tasks.sqlite", []string{schema, `CREATE TABLE directory_preferences (id INTEGER PRIMARY KEY CHECK(id=1), layout TEXT NOT NULL);`})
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
	Parent   string `json:"parent"`
	Title    string `json:"title"`
	Notes    string `json:"notes"`
	Project  string `json:"project"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
	Due      string `json:"due"`
	Updated  int64  `json:"updated"`
}

const columns = "id,revision,coalesce(parent,''),title,notes,project,status,priority,due,updated"
const listColumns = "id,revision,coalesce(parent,''),title,'' AS notes,project,status,priority,due,updated"

type scanner interface{ Scan(...any) error }

func scanTask(row scanner, task *Task, extra ...any) error {
	return row.Scan(append([]any{&task.ID, &task.Revision, &task.Parent, &task.Title, &task.Notes, &task.Project,
		&task.Status, &task.Priority, &task.Due, &task.Updated}, extra...)...)
}

func (s *Store) Get(ctx context.Context, id string) (*Task, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var task Task
	err := scanTask(s.QueryRowContext(ctx, "SELECT "+columns+" FROM tasks WHERE id=?", id), &task)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &task, err
}

func (s *Store) Save(ctx context.Context, task Task) error {
	task.Title, task.Project = strings.TrimSpace(task.Title), strings.TrimSpace(task.Project)
	if !local.ValidID(task.ID) || task.Revision < 0 || !local.TextOK(task.Title, 220) || task.Title == "" ||
		!local.TextOK(task.Project, 120) || !local.TextOK(task.Notes, 3800) || !slices.Contains(statuses, task.Status) ||
		!slices.Contains(priorities, task.Priority) || strings.ContainsFunc(task.Title+task.Project, unicode.IsControl) ||
		(task.Parent != "" && (!local.ValidID(task.Parent) || task.Parent == task.ID)) {
		return local.Invalid()
	}
	if task.Due != "" {
		if _, err := time.Parse(time.DateOnly, task.Due); err != nil {
			return local.Invalid()
		}
	}
	now := time.Now().UnixMilli()
	args := []any{task.Title, strings.ToLower(task.Title), task.Notes, task.Project, strings.ToLower(task.Project),
		task.Status, task.Priority, task.Due, strings.ToLower(strings.Join([]string{task.Title, task.Notes, task.Project}, " ")), now}
	if task.Revision == 0 {
		return local.Changed(s.ExecContext(ctx, `INSERT INTO tasks(id,parent,title,title_key,notes,project,project_key,status,priority,due,search,updated,revision)
 SELECT ?,nullif(?,''),?,?,?,?,?,?,?,?,?,?,1 WHERE ?='' OR EXISTS(SELECT 1 FROM tasks WHERE id=?) ON CONFLICT DO NOTHING`,
			append(append([]any{task.ID, task.Parent}, args...), task.Parent, task.Parent)...))
	}
	return local.Changed(s.ExecContext(ctx, `UPDATE tasks SET title=?,title_key=?,notes=?,project=?,project_key=?,status=?,
 priority=?,due=?,search=?,updated=?,revision=revision+1 WHERE id=? AND revision=? AND coalesce(parent,'')=?`,
		append(args, task.ID, task.Revision, task.Parent)...))
}

type StatusChange struct {
	Ref
	Status string `json:"status"`
}

func (s *Store) SetStatus(ctx context.Context, change StatusChange) error {
	if !validRef(change.Ref) || !slices.Contains(statuses, change.Status) {
		return local.Invalid()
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
	Search   string `json:"search"`
	Project  string `json:"project"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
	Sort     string `json:"sort"`
	Parent   string `json:"parent"`
	After    string `json:"after"`
}

type Page struct {
	Items []Task `json:"items"`
	Next  string `json:"next"`
}

func (s *Store) List(ctx context.Context, input ListRequest) (Page, error) {
	page := Page{Items: []Task{}}
	cursor, err := local.DecodeCursor(input.After)
	if err != nil || !local.TextOK(input.Search, 192) || !local.TextOK(input.Project, 120) ||
		(input.Parent != "" && !local.ValidID(input.Parent)) ||
		(input.Status != "" && !slices.Contains(statuses, input.Status)) ||
		(input.Priority != "" && !slices.Contains(priorities, input.Priority)) {
		return page, local.Invalid()
	}
	conditions := []string{"1=1"}
	args := []any{}
	add := func(condition, value string) {
		if value != "" {
			conditions = append(conditions, condition)
			args = append(args, value)
		}
	}
	for _, term := range strings.Fields(strings.ToLower(input.Search)) {
		add("instr(search,?)>0", term)
	}
	add("project_key=?", strings.ToLower(input.Project))
	add("status=?", input.Status)
	add("priority=?", input.Priority)
	add("parent=?", input.Parent)
	key := "title_key"
	switch input.Sort {
	case "", "title":
	case "due":
		key = "CASE WHEN due='' THEN '9999-99-99' ELSE due END"
	case "priority":
		key = "CASE priority WHEN 'high' THEN '0' WHEN 'normal' THEN '1' ELSE '2' END || title_key"
	default:
		return page, local.Invalid()
	}
	if cursor.ID != "" {
		conditions = append(conditions, "("+key+",id)>(?,?)")
		args = append(args, cursor.Key, cursor.ID)
	}
	rows, err := s.QueryContext(ctx, "SELECT "+listColumns+","+key+" FROM tasks WHERE "+
		strings.Join(conditions, " AND ")+" ORDER BY "+key+",id LIMIT ?", append(args, pageSize+1)...)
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

func (s *Store) Projects(ctx context.Context) ([]string, error) {
	rows, err := s.QueryContext(ctx, "SELECT min(project) FROM tasks WHERE project_key<>'' GROUP BY project_key ORDER BY project_key LIMIT 200")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	projects := []string{}
	for rows.Next() {
		var project string
		if err := rows.Scan(&project); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}
