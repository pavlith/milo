package backend

import (
	"fmt"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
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
	if s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(11), Kind: "references", Target: "milo://pavlith.mail/message/42", Title: "Subject"}}) == nil {
		t.Fatal("cross-table relation ID collision accepted")
	}
	must(t, s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(20), Kind: "references", Target: "milo://pavlith.mail/message/42", Title: "Subject"}}))
	if s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(21), Kind: "references", Target: "milo://pavlith.mail/message/4/2", Title: "Subject"}}) == nil {
		t.Fatal("invalid resource URI accepted")
	}
	if s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(22), Kind: "references", Target: "milo://pavlith.mail/message/42", Title: "Duplicate"}}) == nil {
		t.Fatal("duplicate reference accepted")
	}
	if s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(23), Kind: "references", Target: "milo://pavlith.task/task/" + id(1), Title: "Self"}}) == nil {
		t.Fatal("self reference accepted")
	}
	if s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(24), Kind: "mail", Target: "42", Title: "Legacy"}}) == nil {
		t.Fatal("legacy relation kind accepted")
	}
	must(t, s.AddRelation(ctx, RelationChange{TaskID: id(1), Relation: Relation{ID: id(25), Kind: "references", Target: "milo://pavlith.document/block/" + id(30), Title: "Block"}}))
	items, err = s.Relations(ctx, id(1))
	must(t, err)
	if len(items) != 3 || items[0].Kind != "references" || items[0].Target != "milo://pavlith.document/block/" + id(30) {
		t.Fatalf("canonical references: %+v", items)
	}
	must(t, s.Delete(ctx, Ref{ID: id(1), Revision: 1}))
	var links int
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM task_links").Scan(&links))
	if links != 0 {
		t.Fatal("external links survived task deletion")
	}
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

func TestResourceLinksMigration(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "tasks.sqlite", []string{schema, preferencesSchema, domainSchema, labelSchema, orderSchema, viewsSchema, scopeSchema, relationsSchema})
	must(t, err)
	s := &Store{db}
	id := fmt.Sprintf("%032x", 1)
	must(t, s.Save(ctx, Task{Ref: Ref{ID: id}, Title: "Task", Status: "todo", Priority: "normal"}))
	fixtures := []struct{ kind, target, uri string }{
		{"contact", "12345678-1234-1234-1234-123456789abc", "milo://pavlith.contact/contact/12345678-1234-1234-1234-123456789abc"},
		{"mail", "42", "milo://pavlith.mail/message/42"},
		{"drive", id, "milo://pavlith.drive/entry/" + id},
	}
	for i, f := range fixtures {
		_, err := db.ExecContext(ctx, "INSERT INTO task_links(id,task_id,kind,target,title) VALUES(?,?,?,?,?)", fmt.Sprintf("%032x", i+2), id, f.kind, f.target, f.kind)
		must(t, err)
	}
	must(t, db.Close())
	s, err = Open(ctx, dir)
	must(t, err)
	defer s.Close()
	items, err := s.Relations(ctx, id)
	must(t, err)
	if len(items) != len(fixtures) {
		t.Fatal(items)
	}
	for i, f := range fixtures {
		var uri, title string
		must(t, s.QueryRowContext(ctx, "SELECT target_uri,title FROM task_links WHERE id=? AND task_id=?", fmt.Sprintf("%032x", i+2), id).Scan(&uri, &title))
		if uri != f.uri || title != f.kind {
			t.Fatalf("migration: %q %q", uri, title)
		}
	}
	var version int
	must(t, s.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	if version != 9 {
		t.Fatal(version)
	}
}
