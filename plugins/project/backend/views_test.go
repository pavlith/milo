package backend

import (
	"strings"
	"testing"
)

func TestSavedViews(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	must(t, err)
	defer s.Close()
	project := Project{ID: strings.Repeat("a", 32), Name: "Milo"}
	label := Label{ID: strings.Repeat("b", 32), Name: "UI", Color: "blue"}
	must(t, s.CreateProject(ctx, project))
	must(t, s.CreateLabel(ctx, label))
	view := SavedView{Ref: Ref{ID: strings.Repeat("c", 32)}, Name: "Frontend", Config: ViewConfig{
		Search: "screen", ProjectID: project.ID, LabelID: label.ID, Status: "todo",
		Priority: "high", Sort: "manual", Layout: "list", GroupBy: "priority",
	}}
	must(t, s.SaveView(ctx, view))
	got, err := s.GetView(ctx, view.ID)
	must(t, err)
	if got == nil || got.Config != view.Config || got.Revision != 1 {
		t.Fatalf("view: %+v", got)
	}
	duplicate := view
	duplicate.ID = strings.Repeat("d", 32)
	duplicate.Name = "frontend"
	if s.SaveView(ctx, duplicate) == nil {
		t.Fatal("duplicate name accepted")
	}
	if s.DeleteProject(ctx, project) == nil || s.DeleteLabel(ctx, label) == nil {
		t.Fatal("view references not protected")
	}
	must(t, s.RenameProject(ctx, ProjectRename{ID: project.ID, ExpectedName: project.Name, Name: "Milo next"}))
	got.Name = "UI work"
	got.Config.Layout = "board"
	must(t, s.SaveView(ctx, *got))
	if s.SaveView(ctx, *got) == nil || s.DeleteView(ctx, got.Ref) == nil {
		t.Fatal("stale revision accepted")
	}
	must(t, s.Close())
	s, err = Open(ctx, dir)
	must(t, err)
	defer s.Close()
	items, err := s.SavedViews(ctx)
	must(t, err)
	if len(items) != 1 || items[0].Name != "UI work" || items[0].Config.ProjectID != project.ID || items[0].Revision != 2 {
		t.Fatalf("persisted views: %+v", items)
	}
	must(t, s.DeleteView(ctx, items[0].Ref))
	must(t, s.DeleteProject(ctx, Project{ID: project.ID, Name: "Milo next"}))
	must(t, s.DeleteLabel(ctx, label))
}

func TestSavedViewValidation(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	view := SavedView{Ref: Ref{ID: strings.Repeat("a", 32)}, Name: "View", Config: ViewConfig{Sort: "due", Layout: "list", GroupBy: "invalid"}}
	if s.SaveView(ctx, view) == nil {
		t.Fatal("invalid group accepted")
	}
	view.Config.GroupBy = "none"
	view.Config.LabelID = strings.Repeat("b", 32)
	if s.SaveView(ctx, view) == nil {
		t.Fatal("missing label accepted")
	}
	view.Config.LabelID = ""
	must(t, s.SaveView(ctx, view))
}
