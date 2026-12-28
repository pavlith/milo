package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	dataapi "github.com/pavlith/milo/sdk/go/data"
)

func TestPluginSchemaRegistrationAndUpgrade(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	owner := "example.notes"
	fid, rid := strings.Repeat("a", 32), strings.Repeat("b", 32)
	declaration := dataapi.Declaration{Namespace: "notes", Version: 1, Name: "Notes", Fields: []Field{{ID: fid, Name: "Title", Kind: FieldText, Required: true}}, Indexes: []IndexSpec{{ID: strings.Repeat("c", 32), Kind: "unique", Fields: []string{fid}}}}
	register := func(d ...dataapi.Declaration) error { return s.RegisterPluginSchemas(ctx, owner, d) }
	if err := register(declaration); err != nil {
		t.Fatal(err)
	}
	reg, err := s.ResolvePluginSchema(ctx, owner, "notes")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, owner, reg.CollectionID, reg.Revision, rid, RecordValues{fid: json.RawMessage(`"existing"`)}); err != nil {
		t.Fatal(err)
	}
	if err := register(declaration); err != nil {
		t.Fatal(err)
	}
	if current, err := s.ResolvePluginSchema(ctx, owner, "notes"); err != nil || current != reg {
		t.Fatal(current, err)
	}
	if _, err := s.ReplaceSchema(ctx, owner, reg.CollectionID, reg.Revision, "", nil); !errors.Is(err, ErrPermission) {
		t.Fatal(err)
	}
	if err := s.DeleteCollection(ctx, owner, reg.CollectionID, reg.Revision, true); !errors.Is(err, ErrPermission) {
		t.Fatal(err)
	}
	if err := s.RegisterPluginSchemas(ctx, "other.notes", []dataapi.Declaration{declaration}); err != nil {
		t.Fatal(err)
	}
	other, err := s.ResolvePluginSchema(ctx, "other.notes", "notes")
	if err != nil || other.CollectionID == reg.CollectionID {
		t.Fatal(other, err)
	}
	if _, err := s.GetRecord(ctx, "other.notes", reg.CollectionID, rid); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	next := declaration
	next.Fields = append(next.Fields, Field{ID: strings.Repeat("d", 32), Name: "Body", Kind: FieldLongText})
	if err := register(next); !errors.Is(err, ErrRevision) {
		t.Fatal(err)
	}
	next.Version = 3
	if err := register(next); !errors.Is(err, ErrRevision) {
		t.Fatal(err)
	}
	next.Version = 2
	unsafe := next
	unsafe.Fields = []Field{{ID: fid, Name: "Title", Kind: FieldNumber}}
	if err := register(unsafe); !errors.Is(err, ErrUnsafeSchema) {
		t.Fatal(err)
	}
	bad := declaration
	bad.Namespace = "invalid"
	bad.Name = "Invalid"
	bad.Version = 2
	if err := register(next, bad); !errors.Is(err, ErrRevision) {
		t.Fatal(err)
	}
	if current, err := s.ResolvePluginSchema(ctx, owner, "notes"); err != nil || current != reg {
		t.Fatal(current, err)
	}
	if err := register(next); err != nil {
		t.Fatal(err)
	}
	current, err := s.ResolvePluginSchema(ctx, owner, "notes")
	if err != nil || current.CollectionID != reg.CollectionID || current.Version != 2 || current.Revision <= reg.Revision {
		t.Fatal(current, err)
	}
	record, err := s.GetRecord(ctx, owner, current.CollectionID, rid)
	if err != nil || string(record.Values[fid]) != `"existing"` {
		t.Fatal(record, err)
	}
	if err := register(declaration); !errors.Is(err, ErrRevision) {
		t.Fatal(err)
	}
}
