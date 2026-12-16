package backend

import (
	"strings"
	"testing"
)

func TestCatalogManagement(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	project := Project{ID: strings.Repeat("a", 32), Name: "Milo"}
	must(t, s.CreateProject(ctx, project))
	if s.CreateProject(ctx, Project{ID: strings.Repeat("b", 32), Name: "milo"}) == nil {
		t.Fatal("duplicate project accepted")
	}
	custom := CustomStatus{ID: strings.Repeat("c", 32), Name: "Review", Category: "started"}
	must(t, s.CreateStatus(ctx, custom))
	if s.CreateStatus(ctx, CustomStatus{ID: strings.Repeat("d", 32), Name: "review", Category: "started"}) == nil {
		t.Fatal("duplicate status accepted")
	}
	task := Task{Ref: Ref{ID: strings.Repeat("e", 32)}, Title: "Test", Project: project.Name, Status: custom.ID, Priority: "normal"}
	must(t, s.Save(ctx, task))
	before, err := s.Get(ctx, task.ID)
	must(t, err)
	if s.DeleteProject(ctx, project) == nil || s.DeleteStatus(ctx, custom) == nil {
		t.Fatal("referenced catalog entry deleted")
	}
	must(t, s.RenameProject(ctx, ProjectRename{ID: project.ID, ExpectedName: project.Name, Name: "Milo next"}))
	after, err := s.Get(ctx, task.ID)
	must(t, err)
	if after.ProjectID != project.ID || after.Project != "Milo next" || after.Revision != before.Revision+1 {
		t.Fatalf("rename: %+v", after)
	}
	if s.Save(ctx, *before) == nil {
		t.Fatal("stale editor accepted")
	}
	page, err := s.List(ctx, ListRequest{Search: "MILO NEXT", ProjectID: project.ID, Status: custom.ID})
	must(t, err)
	if len(page.Items) != 1 || page.Items[0].ID != task.ID {
		t.Fatalf("search: %+v", page)
	}
	must(t, s.EditStatus(ctx, StatusEdit{CustomStatus: CustomStatus{ID: custom.ID, Name: "QA", Category: "started"}, ExpectedName: custom.Name, ExpectedCategory: custom.Category}))
	if s.EditStatus(ctx, StatusEdit{CustomStatus: custom, ExpectedName: custom.Name, ExpectedCategory: custom.Category}) == nil {
		t.Fatal("stale status edit accepted")
	}
	if s.DeleteStatus(ctx, CustomStatus{ID: "todo", Name: "Todo", Category: "unstarted"}) == nil {
		t.Fatal("system status deleted")
	}
	must(t, s.Delete(ctx, after.Ref))
	must(t, s.DeleteProject(ctx, Project{ID: project.ID, Name: "Milo next"}))
	must(t, s.DeleteStatus(ctx, CustomStatus{ID: custom.ID, Name: "QA", Category: "started"}))
}
