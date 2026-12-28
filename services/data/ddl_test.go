package data

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
)

func TestDDLReconcilePreservesRecords(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	id := func(c string) string { return strings.Repeat(c, 32) }
	owner := "milo.user"
	cid, fid, rid := id("a"), id("b"), id("c")
	if _, err := s.CreateCollection(ctx, owner, cid, "Unsafe \" display name"); err != nil {
		t.Fatal(err)
	}
	table, _ := tableName(cid)
	col, _ := columnName(fid)
	fields := []Field{{ID: fid, Name: "Name", Kind: FieldText, Required: true}}
	if _, err := s.ReplaceSchema(ctx, owner, cid, 1, "", fields); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "INSERT INTO "+table+" (__id,__created,__updated,"+col+") VALUES(?,?,?,?)", rid, 10, 20, "Alice"); err != nil {
		t.Fatal(err)
	}
	fields[0].Name = "Full name"
	fields = append(fields, Field{ID: id("d"), Name: "Active", Kind: FieldCheckbox})
	if _, err := s.ReplaceSchema(ctx, owner, cid, 2, "", fields); err != nil {
		t.Fatal(err)
	}
	var value string
	var revision, created, updated int
	if err := s.db.QueryRowContext(ctx, "SELECT "+col+",__revision,__created,__updated FROM "+table+" WHERE __id=?", rid).Scan(&value, &revision, &created, &updated); err != nil || value != "Alice" || revision != 1 || created != 10 || updated != 20 {
		t.Fatalf("record lost: %q %d %d %d %v", value, revision, created, updated, err)
	}
	if _, err := s.ReplaceSchema(ctx, owner, cid, 3, "", fields[1:]); !errors.Is(err, ErrUnsafeSchema) {
		t.Fatalf("populated drop: %v", err)
	}
	converted := append([]Field(nil), fields...)
	converted[0].Kind = FieldNumber
	if _, err := s.ReplaceSchema(ctx, owner, cid, 3, "", converted); !errors.Is(err, ErrUnsafeSchema) {
		t.Fatalf("populated conversion: %v", err)
	}
	fields[1].Required = true
	if _, err := s.ReplaceSchema(ctx, owner, cid, 3, "", fields); !errors.Is(err, ErrUnsafeSchema) {
		t.Fatalf("missing required: %v", err)
	}
	got, err := s.GetSchema(ctx, owner, cid)
	if err != nil || got.Collection.Revision != 3 || got.Fields[1].Required {
		t.Fatalf("failed change mutated catalog: %+v %v", got, err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE "+table+" SET "+col+"=NULL WHERE __id=?", rid); err == nil {
		t.Fatal("required constraint missing")
	}
	boolCol, _ := columnName(id("d"))
	if _, err := s.db.ExecContext(ctx, "UPDATE "+table+" SET "+boolCol+"=2 WHERE __id=?", rid); err == nil {
		t.Fatal("checkbox constraint missing")
	}
}

func TestDDLBackfillsVersionTwo(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	db, err := local.OpenSQLite(ctx, filepath.Join(dir, "data"), "data.sqlite", schema, registryMigration)
	if err != nil {
		t.Fatal(err)
	}
	cid, fid := strings.Repeat("a", 32), strings.Repeat("b", 32)
	if _, err := db.ExecContext(ctx, "INSERT INTO data_collections VALUES(?,?,?,?,?,?,?)", cid, "milo.user", "Old", "old", 2, 1, 1); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO data_fields VALUES(?,?,?,?,?,?,?)", cid, fid, "Name", "name", "text", 1, 0); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	s, _ := startService(t, dir)
	table, _ := tableName(cid)
	col, _ := columnName(fid)
	if _, err := s.db.ExecContext(ctx, "INSERT INTO "+table+" (__id,__created,__updated,"+col+") VALUES(?,?,?,?)", strings.Repeat("c", 32), 1, 1, "Preserved"); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSchema(ctx, "milo.user", cid)
	if err != nil || got.Collection.Revision != 2 || len(got.Fields) != 1 {
		t.Fatalf("backfill changed catalog: %+v %v", got, err)
	}
}
