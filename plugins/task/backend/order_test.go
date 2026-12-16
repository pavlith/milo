package backend

import (
	"fmt"
	"strings"
	"testing"
)

func TestManualOrder(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	must(t, err)
	defer s.Close()
	ids := []string{strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)}
	for i, id := range ids {
		must(t, s.Save(ctx, Task{Ref: Ref{ID: id}, Title: fmt.Sprint(3-i), Status: "todo", Priority: "normal"}))
	}
	assertOrder := func(expected ...string) {
		t.Helper()
		page, err := s.List(ctx, ListRequest{Sort: "manual"})
		must(t, err)
		if len(page.Items) != len(expected) {
			t.Fatalf("order length: %+v", page)
		}
		for i, id := range expected {
			if page.Items[i].ID != id {
				t.Fatalf("order: %+v", page)
			}
		}
	}
	assertOrder(ids...)
	a, err := s.Get(ctx, ids[0])
	must(t, err)
	c, err := s.Get(ctx, ids[2])
	must(t, err)
	must(t, s.Move(ctx, MoveRequest{Ref: c.Ref, Anchor: &a.Ref, Placement: "before"}))
	assertOrder(ids[2], ids[0], ids[1])
	if s.Move(ctx, MoveRequest{Ref: c.Ref, Anchor: &a.Ref, Placement: "after"}) == nil {
		t.Fatal("stale move accepted")
	}
	c, err = s.Get(ctx, ids[2])
	must(t, err)
	must(t, s.Move(ctx, MoveRequest{Ref: c.Ref, Status: "doing", Placement: "end"}))
	assertOrder(ids...)
	c, err = s.Get(ctx, ids[2])
	must(t, err)
	if c.Status != "doing" || c.Revision != 3 {
		t.Fatal(c)
	}
	if s.Move(ctx, MoveRequest{Ref: a.Ref, Status: "todo", Anchor: &c.Ref, Placement: "before"}) == nil {
		t.Fatal("wrong column anchor accepted")
	}
	must(t, s.Move(ctx, MoveRequest{Ref: a.Ref, Status: "doing", Anchor: &c.Ref, Placement: "after"}))
	assertOrder(ids[1], ids[2], ids[0])
	must(t, s.Close())
	s, err = Open(ctx, dir)
	must(t, err)
	defer s.Close()
	assertOrder(ids[1], ids[2], ids[0])
}

func TestManualOrderPagination(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	for i := range pageSize + 2 {
		must(t, s.Save(ctx, Task{Ref: Ref{ID: fmt.Sprintf("%032x", i+1)}, Title: "Same", Status: "todo", Priority: "normal"}))
	}
	first, err := s.List(ctx, ListRequest{Sort: "manual"})
	must(t, err)
	second, err := s.List(ctx, ListRequest{Sort: "manual", After: first.Next})
	must(t, err)
	if len(first.Items) != pageSize || len(second.Items) != 2 || second.Next != "" {
		t.Fatalf("pages: %+v %+v", first, second)
	}
	must(t, s.Move(ctx, MoveRequest{Ref: first.Items[0].Ref, Status: "todo", Placement: "end"}))
	first, err = s.List(ctx, ListRequest{Sort: "manual"})
	must(t, err)
	second, err = s.List(ctx, ListRequest{Sort: "manual", After: first.Next})
	must(t, err)
	if len(second.Items) != 2 || second.Items[1].ID != fmt.Sprintf("%032x", 1) {
		t.Fatalf("append after unloaded tasks: %+v", second)
	}
}
