package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestFieldCodec(t *testing.T) {
	for _, tc := range []struct {
		kind  FieldKind
		raw   string
		valid bool
	}{
		{FieldText, `"hello"`, true}, {FieldText, `false`, false},
		{FieldNumber, `1.5`, true}, {FieldNumber, `"1"`, false},
		{FieldCheckbox, `false`, true}, {FieldCheckbox, `0`, false},
		{FieldCurrency, `1234`, true}, {FieldCurrency, `1.5`, false},
		{FieldDate, `"2026-02-28"`, true}, {FieldDate, `"2026-02-30"`, false},
		{FieldDateTime, `"2026-12-17T10:00:00+01:00"`, true},
		{FieldEmail, `"a@example.com"`, true}, {FieldEmail, `"A <a@example.com>"`, false},
		{FieldPhone, `"+31 123456789"`, true},
		{FieldColor, `"#AB1234"`, true},
		{FieldJSON, `{"x":[1,false]}`, true},
		{FieldSelect, `"red"`, true}, {FieldSelect, `"blue"`, false},
		{FieldMultiSelect, `["red","red"]`, false}, {FieldMultiSelect, `["red"]`, true},
		{FieldLocation, `[4.9,52.3]`, true}, {FieldLocation, `[181,0]`, false}, {FieldLocation, `[null,0]`, false},
		{FieldReference, `"milo://pavlith.contact/contact/abc"`, true},
		{FieldFile, `"/etc/passwd"`, false},
		{FieldMultiFile, `["milo://pavlith.drive/entry/abc"]`, true},
	} {
		f := Field{Kind: tc.kind, Options: []string{"red"}}
		value, err := EncodeValue(f, json.RawMessage(tc.raw))
		if (err == nil) != tc.valid {
			t.Fatalf("%s %s: %v", tc.kind, tc.raw, err)
		}
		if tc.valid {
			if _, err := DecodeValue(f, value); err != nil {
				t.Fatalf("decode %s: %v", tc.kind, err)
			}
		}
	}
	if _, err := EncodeValue(Field{Kind: FieldText, Required: true}, json.RawMessage("null")); !errors.Is(err, ErrValue) {
		t.Fatal(err)
	}
}

func TestSelectOptionRemoval(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	cid, fid, rid := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	if _, err := s.CreateCollection(ctx, "milo.user", cid, "Colors"); err != nil {
		t.Fatal(err)
	}
	f := Field{ID: fid, Name: "Color", Kind: FieldSelect, Options: []string{"red", "blue"}}
	if _, err := s.ReplaceSchema(ctx, "milo.user", cid, 1, "", []Field{f}); err != nil {
		t.Fatal(err)
	}
	table, _ := tableName(cid)
	col, _ := columnName(fid)
	if _, err := s.db.ExecContext(ctx, "INSERT INTO "+table+" (__id,__created,__updated,"+col+") VALUES(?,?,?,?)", rid, 1, 1, "red"); err != nil {
		t.Fatal(err)
	}
	f.Options = []string{"blue"}
	if _, err := s.ReplaceSchema(ctx, "milo.user", cid, 2, "", []Field{f}); !errors.Is(err, ErrUnsafeSchema) {
		t.Fatalf("removed live option: %v", err)
	}
	got, err := s.GetSchema(ctx, "milo.user", cid)
	if err != nil || got.Collection.Revision != 2 || len(got.Fields[0].Options) != 2 {
		t.Fatalf("schema: %+v %v", got, err)
	}
}
