package data

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func TestComputedFormulaAndRollup(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	id := func(v string) string { return strings.Repeat(v, 32) }
	owner, a, b, x, y, link, amount, r1, r2 := "milo.user", id("a"), id("b"), id("c"), id("d"), id("e"), id("f"), id("1"), id("2")
	for _, cid := range []string{a, b} {
		if _, err := s.CreateCollection(ctx, owner, cid, cid); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.ReplaceSchema(ctx, owner, a, 1, "", []Field{{ID: x, Name: "X", Kind: FieldNumber}, {ID: y, Name: "Y", Kind: FieldNumber}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceSchema(ctx, owner, b, 1, "", []Field{{ID: link, Name: "Target", Kind: FieldReference}, {ID: amount, Name: "Amount", Kind: FieldNumber}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, owner, a, 2, r1, RecordValues{x: json.RawMessage("2"), y: json.RawMessage("3")}); err != nil {
		t.Fatal(err)
	}
	ref, _ := RecordReference(a, r1)
	raw, _ := json.Marshal(ref.URI())
	if _, err := s.CreateRecord(ctx, owner, b, 2, r2, RecordValues{link: raw, amount: json.RawMessage("7")}); err != nil {
		t.Fatal(err)
	}
	specs := []ComputedSpec{{ID: id("3"), Name: "Product", Kind: "formula", Expression: &Expression{Op: "multiply", Args: []Expression{{Op: "field", FieldID: x}, {Op: "field", FieldID: y}}}}, {ID: id("4"), Name: "Total", Kind: "rollup", Operation: "sum", SourceCollection: b, RelationField: link, ValueField: amount}}
	rev, err := s.ReplaceComputed(ctx, owner, a, 2, specs)
	if err != nil || rev != 3 {
		t.Fatalf("save: %d %v", rev, err)
	}
	check := func(want float64) {
		t.Helper()
		got, err := s.ReadComputed(ctx, owner, a, r1, 3)
		if err != nil || len(got) != 2 || !got[0].Valid || string(got[0].Value) != "6" || string(got[1].Value) != strconv.FormatFloat(want, 'f', -1, 64) {
			t.Fatalf("computed: %+v %v", got, err)
		}
	}
	check(7)
	if _, err := s.UpdateRecord(ctx, owner, b, 2, r2, 1, RecordValues{amount: json.RawMessage("9")}); err != nil {
		t.Fatal(err)
	}
	check(9)
	if err := s.DeleteRecord(ctx, owner, b, 2, r2, 2); err != nil {
		t.Fatal(err)
	}
	check(0)
	if _, err := s.ReplaceSchema(ctx, owner, b, 2, "", nil); err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadComputed(ctx, owner, a, r1, 3)
	if err != nil || len(got) != 2 || got[1].Valid || string(got[1].Value) != "null" {
		t.Fatalf("invalid dependency: %+v %v", got, err)
	}
}
