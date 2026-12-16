package backend

import (
	"strings"
	"testing"
)

func TestTaskLabels(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	a := Label{ID: strings.Repeat("a", 32), Name: "UI", Color: "blue"}
	b := Label{ID: strings.Repeat("b", 32), Name: "Bug", Color: "red"}
	must(t, s.CreateLabel(ctx, a))
	must(t, s.CreateLabel(ctx, b))
	if s.CreateLabel(ctx, Label{ID: strings.Repeat("c", 32), Name: "ui", Color: "gray"}) == nil {
		t.Fatal("duplicate label")
	}
	task := Task{Ref: Ref{ID: strings.Repeat("d", 32)}, Title: "Task", Status: "todo", Priority: "normal", LabelIDs: []string{b.ID, a.ID}}
	must(t, s.Save(ctx, task))
	got, err := s.Get(ctx, task.ID)
	must(t, err)
	if len(got.LabelIDs) != 2 || got.LabelIDs[0] != a.ID {
		t.Fatal(got)
	}
	page, err := s.List(ctx, ListRequest{LabelID: b.ID})
	must(t, err)
	if len(page.Items) != 1 || len(page.Items[0].LabelIDs) != 2 {
		t.Fatal(page)
	}
	if s.DeleteLabel(ctx, a) == nil {
		t.Fatal("deleted assigned label")
	}
	bad := *got
	bad.Title = "Not committed"
	bad.LabelIDs = []string{strings.Repeat("f", 32)}
	if s.Save(ctx, bad) == nil {
		t.Fatal("unknown label accepted")
	}
	got, err = s.Get(ctx, task.ID)
	must(t, err)
	if got.Title != task.Title || got.Revision != 1 || len(got.LabelIDs) != 2 {
		t.Fatal("failed save changed task", got)
	}
	got.LabelIDs = nil
	must(t, s.Save(ctx, *got))
	got, err = s.Get(ctx, task.ID)
	must(t, err)
	if len(got.LabelIDs) != 2 {
		t.Fatal("omitted assignments lost")
	}
	got.LabelIDs = []string{}
	must(t, s.Save(ctx, *got))
	must(t, s.DeleteLabel(ctx, a))
	got, err = s.Get(ctx, task.ID)
	must(t, err)
	got.LabelIDs = []string{b.ID}
	must(t, s.Save(ctx, *got))
	got, err = s.Get(ctx, task.ID)
	must(t, err)
	must(t, s.Delete(ctx, got.Ref))
	must(t, s.DeleteLabel(ctx, b))
}
