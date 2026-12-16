package backend

import (
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
)

func TestTaskDomainPersistsProjectAndHierarchy(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := Open(ctx, dir)
	must(t, err)
	parent := strings.Repeat("a", 32)
	child := strings.Repeat("b", 32)
	projectID := strings.Repeat("c", 32)
	must(t, db.CreateProject(ctx, Project{ID: projectID, Name: "Milo"}))
	_, err = db.ExecContext(ctx, `INSERT INTO tasks(id,parent,title,title_key,notes,project_id,status,priority,due,search,revision,updated) VALUES
 (?,NULL,'Проверка','проверка','Тест',?,'doing','high','2026-12-20','проверка тест',5,123),
 (?,?,'Child','child','',?,'done','normal','','child ',2,456)`, parent, projectID, child, parent, projectID)
	must(t, err)
	_, err = db.ExecContext(ctx, "INSERT INTO directory_preferences(id,layout) VALUES(1,'board')")
	must(t, err)
	must(t, db.Close())

	store, err := Open(ctx, dir)
	must(t, err)
	defer store.Close()
	projects, err := store.ProjectCatalog(ctx)
	must(t, err)
	if len(projects) != 1 || !local.ValidID(projects[0].ID) {
		t.Fatalf("projects: %+v", projects)
	}
	task, err := store.Get(ctx, parent)
	must(t, err)
	if task == nil || task.Revision != 5 || task.Updated != 123 || task.Status != "doing" ||
		task.Notes != "Тест" || task.Due != "2026-12-20" || task.ProjectID != projects[0].ID {
		t.Fatalf("parent: %+v", task)
	}
	subtask, err := store.Get(ctx, child)
	must(t, err)
	if subtask == nil || subtask.Parent != parent || subtask.Revision != 2 || subtask.ProjectID != task.ProjectID {
		t.Fatalf("child: %+v", subtask)
	}
	page, err := store.List(ctx, ListRequest{ProjectID: task.ProjectID, Search: "ТЕСТ MILO"})
	must(t, err)
	if len(page.Items) != 1 || page.Items[0].ID != parent {
		t.Fatalf("search: %+v", page)
	}
	prefs, err := store.Preferences(ctx, preferencesRequest{})
	must(t, err)
	if prefs.Layout != "board" {
		t.Fatal(prefs)
	}
	var violations int
	must(t, store.QueryRowContext(ctx, "SELECT count(*) FROM pragma_foreign_key_check").Scan(&violations))
	if violations != 0 {
		t.Fatalf("foreign key violations: %d", violations)
	}
	must(t, store.Close())
	store, err = Open(ctx, dir)
	must(t, err)
	defer store.Close()
	persisted, err := store.Get(ctx, parent)
	must(t, err)
	if persisted == nil || persisted.ProjectID != task.ProjectID {
		t.Fatalf("project ID not stable: %+v", persisted)
	}
	must(t, store.Delete(ctx, persisted.Ref))
	detached, err := store.Get(ctx, child)
	must(t, err)
	if detached == nil || detached.Parent != "" || detached.Revision != 3 {
		t.Fatalf("child not detached: %+v", detached)
	}
}

func TestProjectAndStatusCatalogs(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()

	statuses, err := store.StatusCatalog(ctx)
	must(t, err)
	if len(statuses) != 3 || statuses[0].ID != "todo" || !statuses[0].IsDefault ||
		statuses[1].Category != "started" || statuses[2].Category != "completed" {
		t.Fatalf("statuses: %+v", statuses)
	}
	project := Project{ID: strings.Repeat("c", 32), Name: "Milo"}
	must(t, store.CreateProject(ctx, project))
	first := Task{Ref: Ref{ID: strings.Repeat("a", 32)}, Title: "One", ProjectID: project.ID, Status: "todo", Priority: "normal"}
	second := Task{Ref: Ref{ID: strings.Repeat("b", 32)}, Title: "Two", ProjectID: project.ID, Status: "doing", Priority: "normal"}
	must(t, store.Save(ctx, first))
	must(t, store.Save(ctx, second))
	a, err := store.Get(ctx, first.ID)
	must(t, err)
	b, err := store.Get(ctx, second.ID)
	must(t, err)
	if a == nil || b == nil || !local.ValidID(a.ProjectID) || a.ProjectID != b.ProjectID {
		t.Fatalf("project identity: %+v, %+v", a, b)
	}
	stale := first
	stale.Revision = 42
	stale.Project = "Ignored display name"
	if store.Save(ctx, stale) == nil {
		t.Fatal("stale write accepted")
	}
	if store.SetStatus(ctx, StatusChange{Ref: a.Ref, Status: "unknown"}) == nil {
		t.Fatal("unknown status accepted")
	}
	projects, err := store.ProjectCatalog(ctx)
	must(t, err)
	if len(projects) != 1 || projects[0].ID != a.ProjectID {
		t.Fatalf("orphan project after stale write: %+v", projects)
	}
	a.ProjectID = ""
	must(t, store.Save(ctx, *a))
	cleared, err := store.Get(ctx, a.ID)
	must(t, err)
	if cleared == nil || cleared.ProjectID != "" || cleared.Project != "" {
		t.Fatalf("project not cleared: %+v", cleared)
	}
	must(t, store.Delete(ctx, b.Ref))
	projects, err = store.ProjectCatalog(ctx)
	must(t, err)
	if len(projects) != 1 || projects[0].ID != b.ProjectID {
		t.Fatalf("empty project not retained: %+v", projects)
	}
}
