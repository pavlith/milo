package data

import (
	"encoding/json"
	"errors"
	dataapi "github.com/pavlith/milo/sdk/go/data"
	"strings"
	"testing"
)

func TestFieldConfigurationPersistsWithoutRenamingValues(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	cid, fid, rid := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	_, err := s.CreateCollection(ctx, UserOwner, cid, "Options")
	if err != nil {
		t.Fatal(err)
	}
	field := Field{ID: fid, Name: "Status", Kind: FieldSelect, Required: true, Options: []string{"stable"}, Config: dataapi.FieldConfig{OptionLabels: map[string]string{"stable": "Original"}, Default: json.RawMessage(`"stable"`)}}
	schema, err := s.ReplaceSchema(ctx, UserOwner, cid, 1, "", []Field{field})
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.CreateRecord(ctx, UserOwner, cid, schema.Collection.Revision, rid, nil)
	if err != nil || string(r.Values[fid]) != `"stable"` {
		t.Fatalf("default: %+v %v", r, err)
	}
	field.Config.OptionLabels["stable"] = "Renamed"
	if _, err := s.ReplaceSchema(ctx, UserOwner, cid, 2, "", []Field{field}); err != nil {
		t.Fatal(err)
	}
	r, err = s.GetRecord(ctx, UserOwner, cid, rid)
	if err != nil || string(r.Values[fid]) != `"stable"` {
		t.Fatal("label changed identity", err)
	}
	f := Field{Kind: FieldReference}
	f.Config.AllowedOwners = []string{"milo.data"}
	if _, err := EncodeValue(f, json.RawMessage(`"milo://other.plugin/record/a"`)); !errors.Is(err, ErrValue) {
		t.Fatal("reference constraint", err)
	}
}
