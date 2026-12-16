package backend

import (
	"strings"
	"testing"
)

func TestExplicitProjectSelection(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	a := Project{ID: strings.Repeat("a", 32), Name: "Milo"}
	b := Project{ID: strings.Repeat("b", 32), Name: "Website"}
	must(t, s.CreateProject(ctx, a))
	must(t, s.CreateProject(ctx, b))
	task := Task{Ref: Ref{ID: strings.Repeat("c", 32)}, Title: "Document", Notes: "Preserved notes", Status: "todo", Priority: "normal", Project: a.Name}
	must(t, s.Save(ctx, task))
	got, err := s.Get(ctx, task.ID)
	must(t, err)
	got.ProjectSelection = &b.ID
	must(t, s.Save(ctx, *got))
	got, err = s.Get(ctx, task.ID)
	must(t, err)
	if got.ProjectID != b.ID || got.Project != b.Name || got.Notes != task.Notes || got.Revision != 2 || got.ProjectSelection != nil {
		t.Fatalf("unexpected saved task: %+v", got)
	}
	stale := *got
	must(t, s.RenameProject(ctx, ProjectRename{ID: b.ID, ExpectedName: b.Name, Name: "Renamed"}))
	stale.ProjectSelection = &a.ID
	if s.Save(ctx, stale) == nil {
		t.Fatal("stale editor overwrote renamed project")
	}
	got, err = s.Get(ctx, task.ID)
	must(t, err)
	missing := strings.Repeat("d", 32)
	got.ProjectSelection = &missing
	if s.Save(ctx, *got) == nil {
		t.Fatal("missing explicit project accepted")
	}
	got, err = s.Get(ctx, task.ID)
	must(t, err)
	if got.ProjectID != b.ID || got.Project != "Renamed" || got.Notes != task.Notes || got.Revision != 3 {
		t.Fatalf("failed edit changed task: %+v", got)
	}
	empty := ""
	got.ProjectSelection = &empty
	must(t, s.Save(ctx, *got))
	got, err = s.Get(ctx, task.ID)
	must(t, err)
	if got.ProjectID != "" || got.Project != "" || got.Revision != 4 {
		t.Fatalf("clear: %+v", got)
	}
	got.Project = a.Name
	must(t, s.Save(ctx, *got))
	got, err = s.Get(ctx, task.ID)
	must(t, err)
	if got.ProjectID != a.ID {
		t.Fatal("legacy name-based save lost", got)
	}
}
