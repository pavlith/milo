package backend

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
)

func TestBlockKindMigrationPreservesReferencesAndSupportsNewKinds(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", schema+blockSchema+collectionSchema+recordSchema+collectionViewSchema+collectionLinkSchema+collectionRollupSchema+indexChangesSchema, treeSchema)
	must(t, err)
	existing := &Store{DB: db}
	id := func(char string) string { return strings.Repeat(char, 32) }
	page, paragraph, column, row := id("a"), id("b"), id("c"), id("d")
	body := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":%q}}]}}`, paragraph))
	must(t, existing.Save(ctx, SaveRequest{Ref: Ref{ID: page}, Title: "Page", Content: body}))
	must(t, existing.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: column}, Title: "Collection"}))
	must(t, existing.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: column, Revision: 1}, RecordID: row, Title: "Record", BlockID: paragraph}))
	must(t, existing.Close())
	s, err := Open(ctx, dir)
	must(t, err)
	t.Cleanup(func() { _ = s.Close() })
	bound, err := s.RecordMetadata(ctx, row)
	must(t, err)
	if bound == nil || bound.BlockID != paragraph {
		t.Fatalf("record binding lost during migration: %+v", bound)
	}
	var violations int
	must(t, s.QueryRowContext(ctx, `SELECT count(*) FROM pragma_foreign_key_check`).Scan(&violations))
	if violations != 0 {
		t.Fatalf("migration produced %d foreign key violations", violations)
	}
	callout, divider := id("e"), id("f")
	updated := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"callout","attrs":{"blockId":%q},"content":[{"type":"paragraph","attrs":{"blockId":%q}}]},{"type":"horizontalRule","attrs":{"blockId":%q}}]}}`, callout, paragraph, divider))
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: page, Revision: 1}, Title: "Page", Content: updated}))
	for block, kind := range map[string]string{paragraph: "paragraph", callout: "callout", divider: "horizontalRule"} {
		meta, err := s.BlockMetadata(ctx, block)
		must(t, err)
		if meta == nil || meta.Kind != kind || meta.DocumentID != page {
			t.Errorf("unexpected projection for %s: %+v", kind, meta)
		}
	}
}

func TestCalloutAndDividerValidation(t *testing.T) {
	for _, node := range []string{
		`{"type":"callout"}`, `{"type":"callout","content":[]}`,
		`{"type":"callout","content":[{"type":"text","text":"Loose text"}]}`,
		`{"type":"horizontalRule","content":[]}`, `{"type":"horizontalRule","marks":[]}`,
	} {
		body := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[` + node + `]}}`)
		if err := ValidateContent(body); err == nil {
			t.Errorf("invalid block accepted: %s", node)
		}
	}
}
