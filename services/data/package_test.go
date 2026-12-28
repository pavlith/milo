package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestPackageImportAtomicOwnerAndDependencies(t *testing.T) {
	ctx := t.Context()
	s, _ := startService(t, t.TempDir())
	a, b, f, r := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("f", 32), strings.Repeat("d", 32)
	for _, cid := range []string{a, b} {
		if _, err := s.CreateCollection(ctx, UserOwner, cid, cid); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ReplaceSchema(ctx, UserOwner, cid, 1, "", []Field{{ID: f, Name: "Target", Kind: FieldReference}}); err != nil {
			t.Fatal(err)
		}
	}
	ref, _ := RecordReference(b, r)
	raw, _ := json.Marshal(ref.URI())
	if _, err := s.CreateRecord(ctx, UserOwner, b, 2, r, nil); err != nil {
		t.Fatal(err)
	}
	for i := range 105 {
		if _, err := s.CreateRecord(ctx, UserOwner, a, 2, fmt.Sprintf("%032x", i), RecordValues{f: raw}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.ReplaceIndexes(ctx, UserOwner, a, 2, []IndexSpec{{ID: b, Fields: []string{f}, Kind: "normal"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceComputed(ctx, UserOwner, a, 3, []ComputedSpec{{ID: r, Name: "Count", Kind: "rollup", SourceCollection: b, Direction: "outgoing", RelationField: f, Operation: "count"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceViews(ctx, UserOwner, a, 4, []ViewSpec{{ID: b, Name: "List", Kind: "list", Query: SavedQuery{Fields: []string{f}}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExportPackage(ctx, "other.plugin", []string{a}); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	payload, err := s.ExportPackage(ctx, UserOwner, []string{a, b})
	if err != nil {
		t.Fatal(err)
	}
	dest, _ := startService(t, t.TempDir())
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := dest.ImportPackage(cancelled, UserOwner, payload, false); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	summary, err := dest.ImportPackage(ctx, UserOwner, payload, true)
	if err != nil || summary.Records != 106 {
		t.Fatal(summary, err)
	}
	if _, err := dest.GetCollection(ctx, UserOwner, a); !errors.Is(err, ErrNotFound) {
		t.Fatal("preview published", err)
	}
	bad := strings.Replace(payload, ref.URI(), strings.Replace(ref.URI(), r, a, 1), 1)
	if _, err := dest.ImportPackage(ctx, UserOwner, bad, false); !errors.Is(err, ErrRelation) {
		t.Fatal("missing target", err)
	}
	if _, err := dest.ImportPackage(ctx, UserOwner, payload, false); err != nil {
		t.Fatal(err)
	}
	if _, err := dest.ImportPackage(ctx, UserOwner, payload, false); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	roundtrip, err := dest.ExportPackage(ctx, UserOwner, []string{a, b})
	if err != nil || roundtrip != payload {
		t.Fatal("package mismatch", err)
	}
}
