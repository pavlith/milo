package native

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationRetryAndCommitBoundary(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	schema := Schema{Owner: "sample", Namespace: "records", Tables: []string{"items"}, Baseline: "CREATE TABLE items(id INTEGER PRIMARY KEY, title TEXT NOT NULL UNIQUE)"}
	var r Registry
	repo, err := r.Register(schema)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Register(schema); err == nil {
		t.Fatal("duplicate namespace")
	}
	if err := repo.QueryRowContext(ctx, "SELECT 1").Scan(new(int)); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if err := r.Start(ctx, root); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Register(Schema{Owner: "extra", Namespace: "extra", Tables: schema.Tables, Baseline: schema.Baseline}); err == nil {
		t.Fatal("late registration")
	}
	events := 0
	r.Changed = func([]Change) { events++ }
	change := Change{Operation: "create"}
	if _, err := repo.Write(ctx, change, "INSERT INTO items VALUES(1,'first')"); err != nil {
		t.Fatal(err)
	}
	err = repo.Mutate(ctx, []Change{change}, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO items VALUES(2,'second'),(3,'first')")
		return err
	})
	if err == nil || events != 1 {
		t.Fatalf("rollback events=%d err=%v", events, err)
	}
	if err := r.Stop(); err != nil {
		t.Fatal(err)
	}
	schema.Migrations = []string{"ALTER TABLE items ADD COLUMN value INTEGER DEFAULT 1; INSERT INTO missing VALUES(1)"}
	var failed Registry
	if _, err := failed.Register(schema); err != nil {
		t.Fatal(err)
	}
	if err := failed.Start(ctx, root); err == nil {
		t.Fatal("failed upgrade accepted")
	}
	backups, err := os.ReadDir(filepath.Join(root, "backups"))
	if err != nil || len(backups) != 1 {
		t.Fatal(backups, err)
	}
	schema.Migrations = []string{"ALTER TABLE items ADD COLUMN value INTEGER DEFAULT 1"}
	var retry Registry
	repo, err = retry.Register(schema)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := retry.Start(ctx, root); err != nil {
			t.Fatal(err)
		}
		var title string
		var value, count int
		if err := repo.QueryRowContext(ctx, "SELECT title,value,count(*) FROM items").Scan(&title, &value, &count); err != nil || title != "first" || value != 1 || count != 1 {
			t.Fatal(title, value, count, err)
		}
		if err := retry.Stop(); err != nil {
			t.Fatal(err)
		}
	}
}
