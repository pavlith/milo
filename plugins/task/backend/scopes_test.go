package backend

import (
	"fmt"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
)

func TestNavigationScopes(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	cancelled := fmt.Sprintf("%032x", 100)
	completed := fmt.Sprintf("%032x", 101)
	must(t, s.CreateStatus(ctx, CustomStatus{ID: cancelled, Name: "Cancelled", Category: "cancelled"}))
	must(t, s.CreateStatus(ctx, CustomStatus{ID: completed, Name: "Released", Category: "completed"}))
	project := Project{ID: fmt.Sprintf("%032x", 102), Name: "Milo"}
	must(t, s.CreateProject(ctx, project))
	rows := []struct{ title, due, status string }{
		{"Past", "2026-12-15", "todo"}, {"Today", "2026-12-16", "doing"},
		{"Future", "2026-12-17", "todo"}, {"Undated", "", "todo"},
		{"Done", "2026-12-15", "done"}, {"Cancelled", "2026-12-16", cancelled},
		{"Released", "", completed}, {"Done today", "2026-12-16", "done"},
	}
	for i, row := range rows {
		must(t, s.Save(ctx, Task{Ref: Ref{ID: fmt.Sprintf("%032x", i+1)}, Title: row.title, Due: row.due, Status: row.status, Priority: "normal", ProjectID: project.ID}))
	}
	for scope, count := range map[string]int{"": 8, "today": 1, "upcoming": 1, "overdue": 1, "completed": 3} {
		page, err := s.List(ctx, ListRequest{Scope: scope, Today: "2026-12-16"})
		must(t, err)
		if len(page.Items) != count {
			t.Fatalf("%s: %+v", scope, page)
		}
	}
	projects, err := s.ProjectCatalog(ctx)
	must(t, err)
	page, err := s.List(ctx, ListRequest{Scope: "today", Today: "2026-12-16", ProjectID: projects[0].ID, Search: "today"})
	must(t, err)
	if len(page.Items) != 1 || page.Items[0].Title != "Today" {
		t.Fatal(page)
	}
	if _, err := s.List(ctx, ListRequest{Scope: "today", Today: "2026-02-31"}); err == nil {
		t.Fatal("invalid date accepted")
	}
	if _, err := s.List(ctx, ListRequest{Scope: "unknown"}); err == nil {
		t.Fatal("invalid scope accepted")
	}
	view := SavedView{Ref: Ref{ID: fmt.Sprintf("%032x", 200)}, Name: "Late", Config: ViewConfig{
		Scope: "overdue", Sort: "due", Layout: "list", GroupBy: "none",
	}}
	must(t, s.SaveView(ctx, view))
	got, err := s.GetView(ctx, view.ID)
	must(t, err)
	if got == nil || got.Config.Scope != "overdue" {
		t.Fatal(got)
	}
}

func TestScopeMigrationFromV6(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "tasks.sqlite", []string{schema, preferencesSchema, domainSchema, labelSchema, orderSchema, viewsSchema})
	must(t, err)
	id := fmt.Sprintf("%032x", 1)
	_, err = db.ExecContext(ctx, `INSERT INTO saved_views(id,name,name_key,revision,search,priority,sort,layout,group_by)
 VALUES(?,'Old view','old view',5,'search','high','due','list','none')`, id)
	must(t, err)
	must(t, db.Close())
	s, err := Open(ctx, dir)
	must(t, err)
	defer s.Close()
	view, err := s.GetView(ctx, id)
	must(t, err)
	if view == nil || view.Revision != 5 || view.Config.Scope != "" ||
		view.Config.Search != "search" || view.Config.Priority != "high" {
		t.Fatalf("migrated view: %+v", view)
	}
}
