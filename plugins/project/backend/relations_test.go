package backend

import (
	"database/sql"
	"fmt"
	"path/filepath"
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
	if len(items) != 3 || items[0].Kind != "references" || items[0].Target != "milo://pavlith.document/block/"+id(30) {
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

func TestCanonicalResourceLinksReopen(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	must(t, err)
	id := fmt.Sprintf("%032x", 1)
	must(t, s.Save(ctx, Task{Ref: Ref{ID: id}, Title: "Task", Status: "todo", Priority: "normal"}))
	target := "milo://example.custom/record/r1"
	must(t, s.AddRelation(ctx, RelationChange{TaskID: id, Relation: Relation{
		ID: fmt.Sprintf("%032x", 2), Kind: "references", Target: target, Title: "Record",
	}}))
	must(t, s.Close())
	s, err = Open(ctx, dir)
	must(t, err)
	defer s.Close()
	items, err := s.Relations(ctx, id)
	must(t, err)
	if len(items) != 1 || items[0].Target != target || items[0].Kind != "references" {
		t.Fatalf("canonical references: %+v", items)
	}
	var version int
	must(t, s.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	if version != 1 {
		t.Fatal(version)
	}
	var oldColumns int
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('task_links') WHERE name IN ('kind','target')").Scan(&oldColumns))
	if oldColumns != 0 {
		t.Fatal("legacy columns exist in fresh schema")
	}
}

func TestPreReleaseResourceLinksRejectedWithoutDataLoss(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	const oldLinks = `
CREATE TABLE task_links(
 id TEXT PRIMARY KEY, task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
 kind TEXT NOT NULL, target TEXT NOT NULL, title TEXT NOT NULL
);
`
	oldSchema := schema + oldLinks + indexChangesSchema
	db, err := local.OpenSQLite(ctx, dir, "tasks.sqlite", oldSchema)
	must(t, err)
	id := fmt.Sprintf("%032x", 1)
	s := &Store{db}
	must(t, s.Save(ctx, Task{Ref: Ref{ID: id}, Title: "Task", Status: "todo", Priority: "normal"}))
	_, err = db.ExecContext(ctx, "INSERT INTO task_links(id,task_id,kind,target,title) VALUES(?,?,?,?,?)", fmt.Sprintf("%032x", 2), id, "mail", "42", "Subject")
	must(t, err)
	_, err = db.ExecContext(ctx, "PRAGMA application_id=0; PRAGMA user_version=8")
	must(t, err)
	must(t, db.Close())
	if store, err := Open(ctx, dir); err == nil {
		store.Close()
		t.Fatal("pre-release link schema accepted")
	}
	db, err = sql.Open("sqlite", filepath.Join(dir, "tasks.sqlite"))
	must(t, err)
	defer db.Close()
	var version int
	must(t, db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version))
	var target string
	must(t, db.QueryRowContext(ctx, "SELECT target FROM task_links WHERE task_id=?", id).Scan(&target))
	if version != 8 || target != "42" {
		t.Fatalf("pre-release data changed: version=%d target=%q", version, target)
	}
}
