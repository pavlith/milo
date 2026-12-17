package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestTypedSetAndRangeFilters(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	cid, n, tags, text := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	_, err := s.CreateCollection(ctx, "milo.user", cid, "Filters")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.ReplaceSchema(ctx, "milo.user", cid, 1, "", []Field{{ID: n, Name: "N", Kind: FieldNumber}, {ID: tags, Name: "Tags", Kind: FieldMultiSelect, Options: []string{"x", "y"}}, {ID: text, Name: "Text", Kind: FieldText}})
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range []string{"0", "1", "2", "null"} {
		_, err = s.CreateRecord(ctx, "milo.user", cid, 2, strings.Repeat(string(rune('1'+i)), 32), RecordValues{n: json.RawMessage(v), tags: json.RawMessage(`["x","y"]`), text: json.RawMessage(`"O'Reilly %_"`)})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		op, field, value string
		count            int
	}{{"between", n, `[0,1]`, 2}, {"in", n, `[0,2]`, 2}, {"notIn", n, `[0,2]`, 1}, {"hasAny", tags, `["x"]`, 4}, {"hasAll", tags, `["x","y"]`, 4}, {"contains", text, `"%_"`, 4}, {"notContains", text, `"x' OR 1=1 --"`, 4}} {
		r, err := s.QueryRecords(ctx, "milo.user", cid, RecordQuery{SchemaRevision: 2, Limit: 100, Filter: &Filter{Op: tc.op, FieldID: tc.field, Value: json.RawMessage(tc.value)}})
		if err != nil || len(r.Items) != tc.count {
			t.Fatalf("%s: %d %v", tc.op, len(r.Items), err)
		}
	}
	for _, v := range []string{`[]`, `[null]`, `["wrong"]`} {
		_, err := s.QueryRecords(ctx, "milo.user", cid, RecordQuery{SchemaRevision: 2, Limit: 10, Filter: &Filter{Op: "in", FieldID: n, Value: json.RawMessage(v)}})
		if !errors.Is(err, ErrInvalid) && !errors.Is(err, ErrValue) {
			t.Fatalf("invalid set %s: %v", v, err)
		}
	}
}
