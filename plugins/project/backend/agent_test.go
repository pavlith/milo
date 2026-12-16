package backend

import "testing"

func TestAgentCreateIsInsertOnly(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()

	must(t, store.AgentCreate(ctx, map[string]string{"title": "Prepare report", "due": "2026-12-20"}))
	page, err := store.List(ctx, ListRequest{Search: "Prepare report"})
	must(t, err)
	if len(page.Items) != 1 || page.Items[0].Revision != 1 || page.Items[0].Priority != "normal" ||
		page.Items[0].Status != "todo" || page.Items[0].Due != "2026-12-20" {
		t.Fatalf("unexpected task: %+v", page)
	}
	for _, args := range []map[string]string{
		{"title": ""}, {"title": "Invalid", "due": "tomorrow"},
		{"title": "Invalid", "priority": "urgent"}, {"title": "Invalid", "id": page.Items[0].ID},
	} {
		if err := store.AgentCreate(ctx, args); err == nil {
			t.Fatalf("accepted invalid arguments: %+v", args)
		}
	}
	must(t, store.AgentCreate(ctx, map[string]string{"title": "Prepare report"}))
	next, err := store.List(ctx, ListRequest{Search: "Prepare report"})
	must(t, err)
	if len(next.Items) != 2 || next.Items[0].ID == next.Items[1].ID {
		t.Fatalf("expected two distinct tasks: %+v", next)
	}
}
