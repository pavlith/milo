package backend

import (
	"fmt"
	"testing"
)

func TestTaskEditorAndBoard(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := Open(ctx, dir)
	must(t, err)
	defer func() { _ = store.Close() }()
	project := Project{ID: fmt.Sprintf("%032x", 100), Name: "Milo"}
	must(t, store.CreateProject(ctx, project))
	first := Task{Ref: Ref{ID: fmt.Sprintf("%032x", 1)}, Title: "Проверить сборку", Status: "todo", Priority: "high", ProjectID: project.ID, Due: "2026-12-10", Notes: "Проверка Linux"}
	must(t, store.Save(ctx, first))
	child := Task{Ref: Ref{ID: fmt.Sprintf("%032x", 2)}, Parent: first.ID, Title: "Проверить Android", Status: "todo", Priority: "normal", ProjectID: project.ID}
	must(t, store.Save(ctx, child))
	page, err := store.List(ctx, ListRequest{Search: "ПРОВЕРКА linux", ProjectID: project.ID, Status: "todo", Priority: "high"})
	must(t, err)
	if len(page.Items) != 1 || page.Items[0].ID != first.ID || page.Items[0].Notes != "" {
		t.Fatalf("search: %+v", page)
	}
	must(t, store.SetStatus(ctx, StatusChange{Ref: Ref{ID: first.ID, Revision: 1}, Status: "doing"}))
	if store.SetStatus(ctx, StatusChange{Ref: Ref{ID: first.ID, Revision: 1}, Status: "done"}) == nil {
		t.Fatal("stale update accepted")
	}
	subtasks, err := store.List(ctx, ListRequest{Parent: first.ID})
	must(t, err)
	if len(subtasks.Items) != 1 || subtasks.Items[0].ID != child.ID {
		t.Fatalf("subtasks: %+v", subtasks)
	}
	updated, err := store.Get(ctx, first.ID)
	must(t, err)
	updated.Title = "Проверка завершена"
	updated.Status = "done"
	must(t, store.Save(ctx, *updated))
	must(t, store.Close())
	store, err = Open(ctx, dir)
	must(t, err)
	persisted, err := store.Get(ctx, first.ID)
	must(t, err)
	if persisted.Status != "done" || persisted.Revision != 3 || persisted.Title != updated.Title {
		t.Fatalf("persisted: %+v", persisted)
	}
	must(t, store.Delete(ctx, persisted.Ref))
	childResult, err := store.Get(ctx, child.ID)
	must(t, err)
	if childResult.Parent != "" || childResult.Revision != 2 {
		t.Fatalf("child did not detach: %+v", childResult)
	}
}

func TestTaskPagination(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	for i := range pageSize + 2 {
		must(t, store.Save(ctx, Task{Ref: Ref{ID: fmt.Sprintf("%032x", i+1)}, Title: "Same due date", Due: "2026-12-12", Status: "todo", Priority: "normal"}))
	}
	first, err := store.List(ctx, ListRequest{Sort: "due"})
	must(t, err)
	second, err := store.List(ctx, ListRequest{Sort: "due", After: first.Next})
	must(t, err)
	if len(first.Items) != pageSize || len(second.Items) != 2 || first.Items[pageSize-1].ID >= second.Items[0].ID || second.Next != "" {
		t.Fatalf("invalid pages: %+v, %+v", first, second)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDirectoryPreferencesPersist(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	store, err := Open(ctx, dir)
	must(t, err)
	prefs, err := store.Preferences(ctx, preferencesRequest{})
	must(t, err)
	if prefs.Layout != "list" {
		t.Fatal(prefs)
	}
	board := "board"
	_, err = store.Preferences(ctx, preferencesRequest{Layout: &board})
	must(t, err)
	invalid := "unknown"
	if _, err := store.Preferences(ctx, preferencesRequest{Layout: &invalid}); err == nil {
		t.Fatal("invalid layout accepted")
	}
	must(t, store.Close())
	store, err = Open(ctx, dir)
	must(t, err)
	defer store.Close()
	prefs, err = store.Preferences(ctx, preferencesRequest{})
	must(t, err)
	if prefs.Layout != "board" {
		t.Fatal(prefs)
	}
}
