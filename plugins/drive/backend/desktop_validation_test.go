package backend

import (
	"context"
	"testing"
)

func TestMutableResource(t *testing.T) {
	for _, id := range []string{"", "root", "trash", cloudRoot, cloudTrash, cloudShared, cloudRecent} {
		if mutableResource(id) {
			t.Errorf("virtual resource %q can be mutated", id)
		}
	}
	for _, id := range []string{"local-entry-id", "yd:0123456789abcdef0123456789abcdef"} {
		if !mutableResource(id) {
			t.Errorf("real resource %q was rejected", id)
		}
	}
}

func TestOperationValidationRejectsInvalidInputsBeforeDispatch(t *testing.T) {
	d := &desktopDrive{}
	ctx := context.Background()
	cases := []struct {
		name string
		op fileOperation
	}{
		{"empty operation", fileOperation{}},
		{"mkdir missing parent", fileOperation{Operation: "mkdir", Name: "folder"}},
		{"mkdir missing name", fileOperation{Operation: "mkdir", Parent: "root"}},
		{"mkdir with entries", fileOperation{Operation: "mkdir", Parent: "root", Name: "folder", Entries: []Ref{{ID: "one"}}}},
		{"rename missing entries", fileOperation{Operation: "rename", Name: "new"}},
		{"rename missing name", fileOperation{Operation: "rename", Entries: []Ref{{ID: "one"}}}},
		{"move missing destination", fileOperation{Operation: "move", Entries: []Ref{{ID: "one"}}}},
		{"copy across providers", fileOperation{Operation: "copy", Entries: []Ref{{ID: "one"}}, Parent: cloudRoot}},
		{"batch across providers", fileOperation{Operation: "trash", Entries: []Ref{{ID: "one"}, {ID: "yd:0123456789abcdef0123456789abcdef"}}}},
		{"trash root", fileOperation{Operation: "trash", Entries: []Ref{{ID: "root"}}}},
		{"trash cloud trash", fileOperation{Operation: "trash", Entries: []Ref{{ID: cloudTrash}}}},
		{"publish local", fileOperation{Operation: "publish", Entries: []Ref{{ID: "one"}}}},
		{"unpublish local", fileOperation{Operation: "unpublish", Entries: []Ref{{ID: "one"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := d.startOperation(ctx, tc.op)
			if err == nil {
				t.Fatal("invalid operation accepted")
			}
		})
	}
}

func TestDriveColumnPreferences(t *testing.T) {
	for _, columns := range [][]string{
		{"name"}, {"name", "updated", "size"}, {"name", "size", "type", "created", "updated"},
	} {
		if !validDriveColumns(columns) {
			t.Fatalf("valid columns rejected: %v", columns)
		}
	}
	for _, columns := range [][]string{
		nil, {}, {"size"}, {"size", "name"}, {"name", "name"}, {"name", "unknown"},
	} {
		if validDriveColumns(columns) {
			t.Fatalf("invalid columns accepted: %v", columns)
		}
	}
}
