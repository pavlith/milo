package backend

import (
	"fmt"
	"testing"
)

func TestTaskRelations(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	id := func(n int) string { return fmt.Sprintf("%032x", n) }
	for i := 1; i <= 3; i++ {
		must(t, s.Save(ctx, Task{Ref: Ref{ID: id(i)}, Title: fmt.Sprint(i), Status: "todo", Priority: "normal"}))
	}
	add := func(n, source, target int, kind string) error {
		return s.AddRelation(ctx, RelationChange{TaskID: id(source), Relation: Relation{ID: id(n), Kind: kind, Target: id(target)}})
	}
	must(t, add(10, 1, 2, "blocks"))
	must(t, add(11, 3, 2, "blockedBy"))
	if add(12, 3, 1, "blocks") == nil || add(13, 1, 1, "related") == nil || add(14, 2, 1, "blockedBy") == nil {
		t.Fatal("cycle, self or duplicate accepted")
	}
	must(t, add(15, 3, 1, "related"))
	if add(16, 1, 3, "related") == nil {
		t.Fatal("symmetric duplicate accepted")
	}
	items, err := s.Relations(ctx, id(2))
	must(t, err)
	if len(items) != 2 || items[0].Kind != "blockedBy" || items[1].Kind != "blocks" {
		t.Fatal(items)
	}
	if s.RemoveRelation(ctx, RelationRemove{TaskID: id(3), ID: id(10)}) == nil {
		t.Fatal("unrelated task removed edge")
	}
	must(t, s.RemoveRelation(ctx, RelationRemove{TaskID: id(2), ID: id(10)}))
	if s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(11), Kind: "mail", Target: "42", Title: "Subject"}}) == nil {
		t.Fatal("cross-table relation ID collision accepted")
	}
	must(t, s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(20), Kind: "mail", Target: "42", Title: "Subject"}}))
	if s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(21), Kind: "mail", Target: "042", Title: "Subject"}}) == nil {
		t.Fatal("noncanonical mail ID accepted")
	}
	must(t, s.Delete(ctx, Ref{ID: id(1), Revision: 1}))
	items, err = s.Relations(ctx, id(3))
	must(t, err)
	if len(items) != 1 || items[0].Kind != "blockedBy" {
		t.Fatalf("cascade: %+v", items)
	}
	remaining, err := s.Get(ctx, id(3))
	must(t, err)
	if remaining == nil || remaining.Revision != 1 {
		t.Fatal(remaining)
	}
}
