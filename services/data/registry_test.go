package data

import (
	"errors"
	"strings"
	"testing"
)

func TestSchemaRegistry(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	id := func(c string) string { return strings.Repeat(c, 32) }
	owner := "milo.user"
	if _, err := s.CreateCollection(ctx, owner, id("a"), "Contacts"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateGroup(ctx, owner, id("b"), "CRM"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateGroup(ctx, "other.plugin", id("c"), "CRM"); err != nil {
		t.Fatal(err)
	}
	groups, err := s.ListGroups(ctx, owner, "", 10)
	if err != nil || len(groups.Items) != 1 || groups.Items[0].ID != id("b") {
		t.Fatalf("groups: %+v %v", groups, err)
	}
	fields := []Field{{ID: id("d"), Name: " Name ", Kind: FieldText, Required: true}, {ID: id("e"), Name: "Active", Kind: FieldCheckbox}}
	got, err := s.ReplaceSchema(ctx, owner, id("a"), 1, id("b"), fields)
	if err != nil || got.Collection.Revision != 2 || got.GroupID != id("b") || len(got.Fields) != 2 || got.Fields[0].Name != "Name" || !got.Fields[0].Required {
		t.Fatalf("schema: %+v %v", got, err)
	}
	if fields[0].Name != " Name " {
		t.Fatal("input mutated")
	}
	if _, err := s.ReplaceSchema(ctx, owner, id("a"), 1, "", nil); !errors.Is(err, ErrRevision) {
		t.Fatalf("stale revision: %v", err)
	}
	if _, err := s.ReplaceSchema(ctx, owner, id("a"), 2, id("c"), nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign group: %v", err)
	}
	if _, err := s.GetSchema(ctx, "other.plugin", id("a")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign read: %v", err)
	}
	bad := []Field{{ID: id("d"), Name: "Name", Kind: FieldText}, {ID: id("e"), Name: "name", Kind: FieldText}}
	if _, err := s.ReplaceSchema(ctx, owner, id("a"), 2, "", bad); !errors.Is(err, ErrInvalid) {
		t.Fatalf("duplicate field name: %v", err)
	}
	persisted, err := s.GetSchema(ctx, owner, id("a"))
	if err != nil || persisted.Collection.Revision != 2 || persisted.GroupID != id("b") || len(persisted.Fields) != 2 {
		t.Fatalf("failed mutation changed schema: %+v %v", persisted, err)
	}
	changed, err := s.ReplaceSchema(ctx, owner, id("a"), 2, "", []Field{{ID: id("d"), Name: "Full name", Kind: FieldText}})
	if err != nil || changed.Collection.Revision != 3 || changed.GroupID != "" || len(changed.Fields) != 1 || changed.Fields[0].ID != id("d") {
		t.Fatalf("rename: %+v %v", changed, err)
	}
}
