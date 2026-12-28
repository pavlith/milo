package backend

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTemplateLifecycle(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := openTest(t,ctx,dir)
	must(t, err)
	c, source, doc, template, copy, record, newdoc, property := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32), strings.Repeat("e", 32), strings.Repeat("f", 32), strings.Repeat("1", 32), strings.Repeat("2", 32)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Collection"}))
	must(t, s.SaveProperty(ctx, PropertySaveRequest{Ref: Ref{ID: c, Revision: 1}, PropertyID: property, Name: "Status", Kind: "text", Create: true}))
	must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: c, Revision: 2}, RecordID: source, Title: "Source", Changes: []CellChange{{PropertyID: property, Value: json.RawMessage(`"default"`)}}}))
	must(t, s.EnsureRecordPage(ctx, EnsureRecordPageRequest{Ref: Ref{ID: c, Revision: 3}, RecordID: source, RecordRevision: 1, DocumentID: doc}))
	body := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"33333333333333333333333333333333"},"content":[{"type":"text","text":"Template body"}]}]}}`)
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc, Revision: 1}, Title: "Source", Content: body}))
	must(t, s.CreateTemplateFromRecord(ctx, RecordTemplateRequest{DuplicateRecordRequest: DuplicateRecordRequest{Ref: Ref{ID: c, Revision: 4}, RecordID: source, RecordRevision: 1, DocumentRevision: 2, Title: "Template"}, TemplateID: template}))
	list, err := s.ListTemplates(ctx, Ref{ID: c, Revision: 5})
	must(t, err)
	if len(list) != 1 || len(list[0].Diagnostics) != 0 {
		t.Fatalf("templates: %+v", list)
	}
	var docs int
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM documents").Scan(&docs))
	if docs != 1 {
		t.Fatal("template leaked into documents")
	}
	req := TemplateCopyRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 5}, TemplateID: template, TemplateRevision: 1}, NewTemplateID: copy, Title: "Copy"}
	must(t, s.DuplicateTemplate(ctx, req))
	if s.DuplicateTemplate(ctx, req) == nil {
		t.Fatal("stale duplicate accepted")
	}
	must(t, s.SetDefaultTemplate(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 6}, TemplateID: template, TemplateRevision: 1}))
	must(t, s.CreateRecordFromTemplate(ctx, InstantiateTemplateRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 7}, TemplateID: template, TemplateRevision: 2}, RecordID: record, DocumentID: newdoc, Title: "Created", Changes: []CellChange{{PropertyID: property, Value: json.RawMessage(`"override"`)}}}))
	got, err := s.Get(ctx, newdoc)
	must(t, err)
	if got == nil || !strings.Contains(string(got.Content), "Template body") || strings.Contains(string(got.Content), "33333333333333333333333333333333") {
		t.Fatal("body not cloned")
	}
	cells, err := s.ReadCells(ctx, CellReadRequest{Ref: Ref{ID: c, Revision: 8}, RecordID: record})
	must(t, err)
	if len(cells.Items) != 1 || string(cells.Items[0].Value) != `"override"` {
		t.Fatal("override lost")
	}
	defaultRecord := strings.Repeat("4", 32)
	must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: c, Revision: 8}, RecordID: defaultRecord, Title: "Default"}))
	page, err := s.RecordPageDocument(ctx, documentID{ID: defaultRecord})
	must(t, err)
	if page == nil {
		t.Fatal("default not applied")
	}
	emptyID := ""
	emptyRecord := strings.Repeat("5", 32)
	must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: c, Revision: 9}, RecordID: emptyRecord, Title: "Empty", TemplateID: &emptyID}))
	page, err = s.RecordPageDocument(ctx, documentID{ID: emptyRecord})
	must(t, err)
	if page != nil {
		t.Fatal("empty record applied default")
	}
	must(t, s.DeleteTemplate(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 10}, TemplateID: template, TemplateRevision: 2}))
	got, err = s.Get(ctx, newdoc)
	must(t, err)
	if got == nil {
		t.Fatal("template deletion affected instance")
	}
	var count int
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM collection_templates WHERE deleted=0 AND is_default=1").Scan(&count))
	if count != 0 {
		t.Fatal("default not cleared")
	}
	var integrity string
	must(t, s.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity))
	if integrity != "ok" {
		t.Fatal(integrity)
	}
	rows, err := s.QueryContext(ctx, "PRAGMA foreign_key_check")
	must(t, err)
	if rows.Next() {
		t.Fatal("foreign key violation")
	}
	must(t, rows.Close())
	must(t, s.Close())
	s, err = openTest(t,ctx,dir)
	must(t, err)
	defer s.Close()
	list, err = s.ListTemplates(ctx, Ref{ID: c, Revision: 11})
	must(t, err)
	if len(list) != 1 || list[0].ID != copy {
		t.Fatal("template not persisted")
	}
}

func TestTemplateConflictsRollbackAndIsolation(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	c, a, b, record, doc := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32), strings.Repeat("e", 32)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Collection"}))
	create := TemplateSaveRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 1}, TemplateID: a}, Title: "A"}
	must(t, s.SaveTemplate(ctx, create))
	if s.SaveTemplate(ctx, create) == nil {
		t.Fatal("stale create accepted")
	}
	create.TemplateID = b
	create.Revision = 2
	create.Title = "B"
	must(t, s.SaveTemplate(ctx, create))
	must(t, s.SetDefaultTemplate(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 3}, TemplateID: a, TemplateRevision: 1}))
	must(t, s.SetDefaultTemplate(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 4}, TemplateID: b, TemplateRevision: 1}))
	var n int
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM collection_templates WHERE is_default=1 AND deleted=0").Scan(&n))
	if n != 1 {
		t.Fatal("multiple defaults")
	}
	stale := InstantiateTemplateRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 5}, TemplateID: a, TemplateRevision: 1}, RecordID: record, DocumentID: doc, Title: "Stale"}
	if s.CreateRecordFromTemplate(ctx, stale) == nil {
		t.Fatal("stale template accepted")
	}
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM documents").Scan(&n))
	if n != 0 {
		t.Fatal("partial document")
	}
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM collection_records").Scan(&n))
	if n != 0 {
		t.Fatal("partial record")
	}
	must(t, s.QueryRowContext(ctx, "SELECT revision FROM collections WHERE id=?", c).Scan(&n))
	if n != 5 {
		t.Fatal("failed transaction bumped collection")
	}
	stale.TemplateID = b
	stale.TemplateRevision = 2
	must(t, s.CreateRecordFromTemplate(ctx, stale))
	// A block catalog failure after document insertion rolls back all new entities.
	_, err = s.ExecContext(ctx, `CREATE TRIGGER template_failure BEFORE INSERT ON record_pages BEGIN SELECT RAISE(ABORT,'injected failure'); END;`)
	must(t, err)
	stale.Revision = 6
	stale.RecordID = strings.Repeat("f", 32)
	stale.DocumentID = strings.Repeat("1", 32)
	if s.CreateRecordFromTemplate(ctx, stale) == nil {
		t.Fatal("injected failure ignored")
	}
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM documents WHERE id=?", stale.DocumentID).Scan(&n))
	if n != 0 {
		t.Fatal("orphan document after failure")
	}
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM document_blocks WHERE document_id=?", stale.DocumentID).Scan(&n))
	if n != 0 {
		t.Fatal("orphan blocks after failure")
	}
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM collection_records WHERE id=?", stale.RecordID).Scan(&n))
	if n != 0 {
		t.Fatal("partial record after failure")
	}
	_, err = s.ExecContext(ctx, "DROP TRIGGER template_failure")
	must(t, err)
	must(t, s.DeleteCollection(ctx, Ref{ID: c, Revision: 6}))
	if s.CreateRecordFromTemplate(ctx, stale) == nil {
		t.Fatal("deleted collection instantiated")
	}
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM collection_templates WHERE deleted=0").Scan(&n))
	if n != 0 {
		t.Fatal("collection deletion retained live templates")
	}
}

func TestTemplateRejectsDeletedDefaults(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	id := func(v string) string { return strings.Repeat(v, 32) }
	c, target, property, relation, targetRecord, template := id("a"), id("b"), id("c"), id("d"), id("e"), id("f")
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Source"}))
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: target}, Title: "Target"}))
	must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: target, Revision: 1}, RecordID: targetRecord, Title: "Linked"}))
	must(t, s.SaveProperty(ctx, PropertySaveRequest{Ref: Ref{ID: c, Revision: 1}, PropertyID: property, Name: "Status", Kind: "text", Create: true}))
	must(t, s.SaveRelation(ctx, RelationSaveRequest{Ref: Ref{ID: c, Revision: 2}, RelationID: relation, TargetCollectionID: target, Name: "Related", Cardinality: "one"}))
	must(t, s.SaveTemplate(ctx, TemplateSaveRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 3}, TemplateID: template}, Title: "Template", Cells: []CellChange{{PropertyID: property, Value: json.RawMessage(`"Ready"`)}}, Links: []TemplateLinks{{RelationID: relation, TargetIDs: []string{targetRecord}}}}))
	request := InstantiateTemplateRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 4}, TemplateID: template, TemplateRevision: 1}, RecordID: id("1"), DocumentID: id("2"), Title: "Instance"}
	must(t, s.CreateRecordFromTemplate(ctx, request))
	links, err := s.ReadRelationLinks(ctx, RelationLinksRequest{Ref: Ref{ID: c, Revision: 5}, RelationID: relation, RecordID: id("1")})
	must(t, err)
	if len(links) != 1 || links[0] != targetRecord {
		t.Fatal("relation not copied")
	}
	must(t, s.DeleteRecord(ctx, RecordDeleteRequest{Ref: Ref{ID: target, Revision: 2}, RecordID: targetRecord, RecordRevision: 1}))
	cmeta, err := s.Collection(ctx, c)
	must(t, err)
	item, err := s.GetTemplate(ctx, TemplateRef{Ref: cmeta.Ref, TemplateID: template})
	must(t, err)
	if len(item.Diagnostics) == 0 {
		t.Fatal("deleted target not diagnosed")
	}
	request.Ref = cmeta.Ref
	request.RecordID = id("3")
	request.DocumentID = id("4")
	if s.CreateRecordFromTemplate(ctx, request) == nil {
		t.Fatal("deleted target instantiated")
	}
	must(t, s.DeleteProperty(ctx, PropertyDeleteRequest{Ref: cmeta.Ref, PropertyID: property}))
	cmeta, err = s.Collection(ctx, c)
	must(t, err)
	item, err = s.GetTemplate(ctx, TemplateRef{Ref: cmeta.Ref, TemplateID: template})
	must(t, err)
	if len(item.Diagnostics) == 0 {
		t.Fatal("deleted property not diagnosed")
	}
	request.Ref = cmeta.Ref
	if s.CreateRecordFromTemplate(ctx, request) == nil {
		t.Fatal("deleted property silently discarded")
	}
	page, err := s.Get(ctx, id("4"))
	must(t, err)
	if page != nil {
		t.Fatal("failed validation left partial page")
	}
}

func TestTemplateCloneRemapsInternalReferences(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	id := func(v string) string { return strings.Repeat(v, 32) }
	c, r, d, b, tpl, copy, nr, nd := id("a"), id("b"), id("c"), id("d"), id("e"), id("f"), id("1"), id("2")
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Collection"}))
	must(t, s.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: c, Revision: 1}, RecordID: r, Title: "Source"}))
	must(t, s.EnsureRecordPage(ctx, EnsureRecordPageRequest{Ref: Ref{ID: c, Revision: 2}, RecordID: r, RecordRevision: 1, DocumentID: d}))
	body := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"` + b + `"},"content":[{"type":"resourceReference","attrs":{"uri":"milo://pavlith.document/record/` + r + `","label":"self"}},{"type":"resourceReference","attrs":{"uri":"milo://pavlith.document/document/` + d + `","label":"body"}},{"type":"resourceReference","attrs":{"uri":"milo://pavlith.document/block/` + b + `","label":"block"}},{"type":"resourceReference","attrs":{"uri":"milo://pavlith.task/task/external","label":"external"}}]}]}}`)
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: d, Revision: 1}, Title: "Source", Content: body}))
	must(t, s.SetPageOptions(ctx, SetPageOptionsRequest{ID: d, PageOptions: PageOptions{Icon: "📘", Wide: true, Small: true, Favorite: true, Locked: true}}))
	must(t, s.CreateTemplateFromRecord(ctx, RecordTemplateRequest{DuplicateRecordRequest: DuplicateRecordRequest{Ref: Ref{ID: c, Revision: 3}, RecordID: r, RecordRevision: 1, DocumentRevision: 2, Title: "Template"}, TemplateID: tpl}))
	must(t, s.DuplicateTemplate(ctx, TemplateCopyRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 4}, TemplateID: tpl, TemplateRevision: 1}, NewTemplateID: copy, Title: "Copy"}))
	must(t, s.CreateRecordFromTemplate(ctx, InstantiateTemplateRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 5}, TemplateID: copy, TemplateRevision: 1}, RecordID: nr, DocumentID: nd, Title: "Instance"}))
	got, err := s.Get(ctx, nd)
	must(t, err)
	raw := string(got.Content)
	for _, old := range []string{r, d, b} {
		if strings.Contains(raw, old) {
			t.Fatal("source identity retained")
		}
	}
	for _, expected := range []string{"milo://pavlith.document/record/" + nr, "milo://pavlith.document/document/" + nd, "milo://pavlith.task/task/external"} {
		if !strings.Contains(raw, expected) {
			t.Fatal("missing mapped/external reference: " + expected)
		}
	}
	opts, err := s.PageContext(ctx, PageContextRequest{ID: nd})
	must(t, err)
	if !opts.Options.Wide || !opts.Options.Small || opts.Options.Icon != "📘" || opts.Options.Locked || opts.Options.Favorite {
		t.Fatal("presentation clone mismatch")
	}
	original, err := s.Get(ctx, d)
	must(t, err)
	if !strings.Contains(string(original.Content), r) || original.Revision != 2 {
		t.Fatal("source was changed")
	}
}
