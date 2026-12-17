package data

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCatalogDeletionIsAtomicAndIdentityIsDurable(t *testing.T) {
	s, _ := startService(t, t.TempDir())
	ctx := t.Context()
	owner := "milo.user"
	cid, source, fid, rid := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	for _, id := range []string{cid, source} {
		if _, err := s.CreateCollection(ctx, owner, id, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.ReplaceSchema(ctx, owner, source, 1, "", []Field{{ID: fid, Name: "Target", Kind: FieldReference}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateRecord(ctx, owner, cid, 1, rid, nil); err != nil {
		t.Fatal(err)
	}
	ref, _ := RecordReference(cid, rid)
	raw, _ := json.Marshal(ref.URI())
	if _, err := s.CreateRecord(ctx, owner, source, 2, rid, RecordValues{fid: raw}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCollection(ctx, owner, cid, 1, true); !errors.Is(err, ErrRelation) {
		t.Fatalf("referenced delete: %v", err)
	}
	if _, err := s.UpdateRecord(ctx, owner, source, 2, rid, 1, RecordValues{fid: json.RawMessage("null")}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCollection(ctx, owner, cid, 1, false); !errors.Is(err, ErrUnsafeSchema) {
		t.Fatalf("unconfirmed delete: %v", err)
	}
	if _, err := s.GetRecord(ctx, owner, cid, rid); err != nil {
		t.Fatal("failed delete lost data", err)
	}
	if err := s.DeleteCollection(ctx, "other.owner", cid, 1, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("isolation: %v", err)
	}
	c, err := s.UpdateCollection(ctx, owner, cid, 1, "Archived", true)
	if err != nil || !c.Archived || c.Revision != 2 {
		t.Fatalf("archive: %+v %v", c, err)
	}
	if err := s.DeleteCollection(ctx, owner, cid, 1, true); !errors.Is(err, ErrRevision) {
		t.Fatal(err)
	}
	if err := s.DeleteCollection(ctx, owner, cid, 2, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCollection(ctx, owner, cid, "Reused"); !errors.Is(err, ErrConflict) {
		t.Fatalf("reused ID: %v", err)
	}
}
