package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestExpressionDependenciesAndNullSemantics(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	id := func(v string) string { return strings.Repeat(v, 32) }
	cid, number, flag, title, rid := id("a"), id("b"), id("c"), id("d"), id("e")
	if _, err := s.CreateCollection(ctx, UserOwner, cid, "Expressions"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceSchema(ctx, UserOwner, cid, 1, "", []Field{{ID: number, Name: "N", Kind: FieldNumber}, {ID: flag, Name: "Flag", Kind: FieldCheckbox}, {ID: title, Name: "Title", Kind: FieldText}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, UserOwner, cid, 2, rid, RecordValues{number: json.RawMessage("0"), flag: json.RawMessage("false"), title: json.RawMessage(`" hello "`)}); err != nil {
		t.Fatal(err)
	}
	specs := []ComputedSpec{
		{ID: id("1"), Name: "Numeric", Kind: "formula", Expression: &Expression{Op: "coalesce", Args: []Expression{{Op: "field", FieldID: number}, {Op: "literal", Value: json.RawMessage("99")}}}},
		{ID: id("2"), Name: "Conditional", Kind: "formula", Expression: &Expression{Op: "if", Args: []Expression{{Op: "field", FieldID: flag}, {Op: "literal", Value: json.RawMessage(`"wrong"`)}, {Op: "upper", Args: []Expression{{Op: "trim", Args: []Expression{{Op: "field", FieldID: title}}}}}}}},
		{ID: id("3"), Name: "Dependent", Kind: "formula", Expression: &Expression{Op: "add", Args: []Expression{{Op: "field", FieldID: id("1")}, {Op: "literal", Value: json.RawMessage("2")}}}},
	}
	if _, err := s.ReplaceComputed(ctx, UserOwner, cid, 2, specs); err != nil {
		t.Fatal(err)
	}
	values, err := s.ReadComputed(ctx, UserOwner, cid, rid, 3)
	if err != nil || len(values) != 3 {
		t.Fatal(values, err)
	}
	for i, want := range []string{"0", `"HELLO"`, "2"} {
		if !values[i].Valid || string(values[i].Value) != want {
			t.Fatalf("expression %d: %+v", i, values[i])
		}
	}
	specs[0].Expression = &Expression{Op: "field", FieldID: id("3")}
	if _, err := s.ReplaceComputed(ctx, UserOwner, cid, 3, specs); !errors.Is(err, ErrInvalid) {
		t.Fatalf("cycle accepted: %v", err)
	}
	if _, err := expressionReferences(Expression{Op: "eval", Value: json.RawMessage(`"process.exit()"`)}); !errors.Is(err, ErrInvalid) {
		t.Fatal("script accepted", err)
	}
}

func TestMultiReferenceOutgoingRollup(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	id := func(v string) string { return strings.Repeat(v, 32) }
	a, b, link, amount, r1, r2, r3 := id("a"), id("b"), id("c"), id("d"), id("1"), id("2"), id("3")
	for _, cid := range []string{a, b} {
		if _, err := s.CreateCollection(ctx, UserOwner, cid, cid); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.ReplaceSchema(ctx, UserOwner, a, 1, "", []Field{{ID: link, Name: "Targets", Kind: FieldMultiReference}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceSchema(ctx, UserOwner, b, 1, "", []Field{{ID: amount, Name: "N", Kind: FieldNumber}}); err != nil {
		t.Fatal(err)
	}
	for i, rid := range []string{r2, r3} {
		if _, err := s.CreateRecord(ctx, UserOwner, b, 2, rid, RecordValues{amount: json.RawMessage([]string{"2", "3"}[i])}); err != nil {
			t.Fatal(err)
		}
	}
	ref2, _ := RecordReference(b, r2)
	ref3, _ := RecordReference(b, r3)
	raw, _ := json.Marshal([]string{ref2.URI(), ref3.URI()})
	if _, err := s.CreateRecord(ctx, UserOwner, a, 2, r1, RecordValues{link: raw}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceComputed(ctx, UserOwner, a, 2, []ComputedSpec{{ID: id("4"), Name: "Sum", Kind: "rollup", Direction: "outgoing", Operation: "sum", SourceCollection: b, RelationField: link, ValueField: amount}}); err != nil {
		t.Fatal(err)
	}
	values, err := s.ReadComputed(ctx, UserOwner, a, r1, 3)
	if err != nil || len(values) != 1 || !values[0].Valid || string(values[0].Value) != "5" {
		t.Fatalf("rollup: %+v %v", values, err)
	}
	if err := s.DeleteRecord(ctx, UserOwner, b, 2, r2, 1); !errors.Is(err, ErrRelation) {
		t.Fatalf("referential integrity: %v", err)
	}
}
