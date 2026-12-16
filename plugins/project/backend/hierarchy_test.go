package backend

import (
	"fmt"
	"testing"
)

func TestTaskHierarchyAndCounts(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	id := func(n int) string { return fmt.Sprintf("%032x", n) }
	project := Project{ID: id(200), Name: "Milo"}
	must(t, s.CreateProject(ctx, project))
	must(t, s.Save(ctx, Task{Ref: Ref{ID: id(1)}, Title: "Root", Status: "todo", Priority: "normal", ProjectID: project.ID}))
	for i := 2; i < pageSize+4; i++ {
		must(t, s.Save(ctx, Task{Ref: Ref{ID: id(i)}, Parent: id(1), Title: "Child", Status: "doing", Priority: "normal", ProjectID: project.ID}))
	}
	must(t, s.Save(ctx, Task{Ref: Ref{ID: id(100)}, Parent: id(2), Title: "Grandchild", Status: "done", Priority: "normal"}))
	root, err := s.List(ctx, ListRequest{RootsOnly: true})
	must(t, err)
	if len(root.Items) != 1 || root.Items[0].ChildCount != pageSize+2 || root.Next != "" {
		t.Fatalf("roots: %+v", root)
	}
	first, err := s.List(ctx, ListRequest{Parent: id(1)})
	must(t, err)
	second, err := s.List(ctx, ListRequest{Parent: id(1), After: first.Next})
	must(t, err)
	if len(first.Items) != pageSize || len(second.Items) != 2 || first.Items[0].ChildCount != 1 {
		t.Fatalf("children: %+v %+v", first, second)
	}
	grand, err := s.List(ctx, ListRequest{Parent: id(2)})
	must(t, err)
	if len(grand.Items) != 1 || grand.Items[0].ID != id(100) {
		t.Fatal(grand)
	}
	counts, err := s.StatusCounts(ctx, ListRequest{ProjectID: project.ID, After: first.Next})
	must(t, err)
	if counts["todo"] != 1 || counts["doing"] != pageSize+2 || counts["done"] != 0 {
		t.Fatal(counts)
	}
	counts, err = s.StatusCounts(ctx, ListRequest{Scope: "completed"})
	must(t, err)
	if counts["done"] != 1 || len(counts) != 1 {
		t.Fatal(counts)
	}
	if _, err := s.List(ctx, ListRequest{RootsOnly: true, Parent: id(1)}); err == nil {
		t.Fatal("conflicting tree filters accepted")
	}
	must(t, s.Delete(ctx, root.Items[0].Ref))
	root, err = s.List(ctx, ListRequest{RootsOnly: true})
	must(t, err)
	if len(root.Items) != pageSize || root.Next == "" {
		t.Fatalf("detached children: %+v", root)
	}
}
