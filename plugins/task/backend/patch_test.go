package backend

import (
	"strings"
	"testing"
)

func TestTaskPatchAtomic(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	label := Label{ID: strings.Repeat("c", 32), Name: "UI", Color: "blue"}
	must(t, s.CreateLabel(ctx, label))
	a := Task{Ref: Ref{ID: strings.Repeat("a", 32)}, Title: "A", Notes: "preserve notes", Status: "todo", Priority: "normal", LabelIDs: []string{label.ID}}
	b := Task{Ref: Ref{ID: strings.Repeat("b", 32)}, Title: "B", Status: "todo", Priority: "normal"}
	must(t, s.Save(ctx, a))
	must(t, s.Save(ctx, b))
	a.Revision, b.Revision = 1, 1
	must(t, s.PatchTasks(ctx, TaskPatch{Tasks: []Ref{a.Ref, b.Ref}, Field: "priority", Value: "high"}))
	got, err := s.Get(ctx, a.ID)
	must(t, err)
	if got.Priority != "high" || got.Notes != a.Notes || got.Revision != 2 || len(got.LabelIDs) != 1 || got.LabelIDs[0] != label.ID {
		t.Fatalf("patch changed unrelated data: %+v", got)
	}
	if s.PatchTasks(ctx, TaskPatch{Tasks: []Ref{got.Ref, b.Ref}, Field: "status", Value: "done"}) == nil {
		t.Fatal("stale revision accepted")
	}
	got, err = s.Get(ctx, a.ID)
	must(t, err)
	if got.Status != "todo" || got.Revision != 2 {
		t.Fatalf("partial update committed: %+v", got)
	}
	if s.PatchTasks(ctx, TaskPatch{Tasks: []Ref{got.Ref, got.Ref}, Field: "priority", Value: "low"}) == nil {
		t.Fatal("duplicate reference accepted")
	}
	if s.PatchTasks(ctx, TaskPatch{Tasks: []Ref{got.Ref}, Field: "due", Value: "2026-02-31"}) == nil {
		t.Fatal("invalid date accepted")
	}
	must(t, s.PatchTasks(ctx, TaskPatch{Tasks: []Ref{got.Ref}, Field: "due", Value: "2026-12-16"}))
	got, err = s.Get(ctx, a.ID)
	must(t, err)
	if got.Due != "2026-12-16" || got.Revision != 3 {
		t.Fatal(got)
	}
	must(t, s.PatchTasks(ctx, TaskPatch{Tasks: []Ref{got.Ref}, Field: "due", Value: ""}))
	got, err = s.Get(ctx, a.ID)
	must(t, err)
	if got.Due != "" {
		t.Fatal(got)
	}
}

func TestCreateTaskByStableProjectID(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	project := Project{ID: strings.Repeat("a", 32), Name: "Milo"}
	must(t, s.CreateProject(ctx, project))
	must(t, s.RenameProject(ctx, ProjectRename{ID: project.ID, ExpectedName: project.Name, Name: "Milo next"}))
	task := Task{Ref: Ref{ID: strings.Repeat("b", 32)}, Title: "Quick", Project: project.Name, ProjectID: project.ID, Status: "todo", Priority: "normal"}
	must(t, s.Save(ctx, task))
	got, err := s.Get(ctx, task.ID)
	must(t, err)
	if got.ProjectID != project.ID || got.Project != "Milo next" {
		t.Fatalf("project identity lost: %+v", got)
	}
	task.ID = strings.Repeat("c", 32)
	task.ProjectID = strings.Repeat("d", 32)
	if s.Save(ctx, task) == nil {
		t.Fatal("unknown project ID accepted")
	}
	catalog, err := s.ProjectCatalog(ctx)
	must(t, err)
	if len(catalog) != 1 || catalog[0].ID != project.ID {
		t.Fatal(catalog)
	}
}
