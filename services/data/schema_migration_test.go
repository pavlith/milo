package data

import (
	"encoding/json"
	"errors"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"strings"
	"testing"
)

func TestExplicitSchemaMigrationPreviewAndRollback(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	cid, fid, added, rid := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	if _, err := s.CreateCollection(ctx, UserOwner, cid, "Migration"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceSchema(ctx, UserOwner, cid, 1, "", []Field{{ID: fid, Name: "Value", Kind: FieldText}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, UserOwner, cid, 2, rid, RecordValues{fid: json.RawMessage(`"42"`)}); err != nil {
		t.Fatal(err)
	}
	req := dataapi.SchemaMigrationRequest{ReplaceSchemaRequest: dataapi.ReplaceSchemaRequest{CollectionID: cid, Revision: 2, Fields: []Field{{ID: fid, Name: "Value", Kind: FieldNumber}, {ID: added, Name: "Required", Kind: FieldCheckbox, Required: true}}}, Preview: true, Backfill: RecordValues{added: json.RawMessage("false")}}
	preview, err := s.MigrateSchema(ctx, UserOwner, req)
	if err != nil || preview.Incompatible != 1 || preview.Applied {
		t.Fatalf("preview: %+v %v", preview, err)
	}
	req.ConvertFields = []string{fid}
	preview, err = s.MigrateSchema(ctx, UserOwner, req)
	if err != nil || preview.Incompatible != 0 || preview.Records != 1 {
		t.Fatalf("valid preview: %+v %v", preview, err)
	}
	r, err := s.GetRecord(ctx, UserOwner, cid, rid)
	if err != nil || string(r.Values[fid]) != `"42"` || r.Revision != 1 {
		t.Fatalf("preview wrote: %+v %v", r, err)
	}
	req.Preview = false
	applied, err := s.MigrateSchema(ctx, UserOwner, req)
	if err != nil || !applied.Applied || applied.Revision != 3 {
		t.Fatalf("apply: %+v %v", applied, err)
	}
	r, err = s.GetRecord(ctx, UserOwner, cid, rid)
	if err != nil || string(r.Values[fid]) != "42" || string(r.Values[added]) != "false" || r.Revision != 2 {
		t.Fatalf("converted: %+v %v", r, err)
	}
	if _, err := s.MigrateSchema(ctx, UserOwner, req); !errors.Is(err, ErrRevision) {
		t.Fatalf("stale preview: %v", err)
	}
	req.Revision = 3
	req.ConvertFields = nil
	req.Fields = req.Fields[1:]
	req.Backfill = nil
	if _, err := s.MigrateSchema(ctx, UserOwner, req); !errors.Is(err, ErrUnsafeSchema) {
		t.Fatalf("unconfirmed drop: %v", err)
	}
	if _, err := s.GetRecord(ctx, UserOwner, cid, rid); err != nil {
		t.Fatal("rollback lost data", err)
	}
	req.DropFields = []string{fid}
	if _, err := s.MigrateSchema(ctx, UserOwner, req); err != nil {
		t.Fatal(err)
	}
}
