package backend

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestBlockKindMigrationPreservesReferencesAndSupportsNewKinds(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	db, err := local.OpenSQLite(ctx, dir, "documents.sqlite", schema+blockSchema+collectionSchema+recordSchema+collectionViewSchema+collectionLinkSchema+collectionRollupSchema+indexChangesSchema, treeSchema)
	must(t, err)
	existing := &Store{NativeRepository: testRepository{db}}
	id := func(char string) string { return strings.Repeat(char, 32) }
	page, paragraph, column, row := id("a"), id("b"), id("c"), id("d")
	body := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":%q}}]}}`, paragraph))
	must(t, existing.Save(ctx, SaveRequest{Ref: Ref{ID: page}, Title: "Page", Content: body}))
	must(t, existing.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: column}, Title: "Collection"}))
	must(t, existing.SaveRecord(ctx, RecordSaveRequest{TemplateID:new(string),Ref: Ref{ID: column, Revision: 1}, RecordID: row, Title: "Record", BlockID: paragraph}))
	must(t, existing.Close())
	s, err := openTest(t,ctx,dir)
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

func TestTaskBlocksExposeCheckboxStateAndNestedContent(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	t.Cleanup(func() { _ = s.Close() })
	page, item, paragraph := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	body := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"taskList","content":[{"type":"taskItem","attrs":{"blockId":%q,"checked":true},"content":[{"type":"paragraph","attrs":{"blockId":%q},"content":[{"type":"text","text":"Ship Pages"}]}]}]}]}}`, item, paragraph))
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: page}, Title: "Tasks", Content: body}))
	metadata, err := s.BlockMetadata(ctx, item)
	must(t, err)
	if metadata == nil || metadata.Kind != "taskItem" {
		t.Fatalf("task identity was not projected: %+v", metadata)
	}
	pageRef := protocol.ResourceRef{Owner: ID, Type: "document", ID: page}
	taskRef := protocol.ResourceRef{Owner: ID, Type: "block", ID: item}
	if !slices.Contains(readDocumentRelations(t, s, pageRef).Edges, protocol.ResourceEdge{Target: taskRef, Kind: "contains"}) {
		t.Fatal("page is missing its containment edge to the task")
	}
	projection, _, err := extractOwnedText(body, item, true, 256)
	must(t, err)
	if !strings.Contains(projection, "[x]") || !strings.Contains(projection, "Ship Pages") {
		t.Fatalf("task projection omitted status or text: %q", projection)
	}
	request := protocol.ResourceContentRequest{Version: protocol.ResourceContentVersion, Ref: protocol.ResourceRef{Owner: ID, Type: "document", ID: page}, Revision: "1", MaxBytes: 256}
	content, err := s.ownedDocumentPassages(ctx, request)
	must(t, err)
	if len(content.Fragments) != 1 || content.Fragments[0].FragmentID != paragraph || content.Fragments[0].Text != "[x] Ship Pages" {
		t.Fatalf("task passage lacks status or its paragraph citation: %+v", content.Fragments)
	}
	if ValidateContent(json.RawMessage(strings.Replace(string(body), `"checked":true`, `"checked":"true"`, 1))) == nil {
		t.Fatal("accepted a non-boolean checkbox state")
	}
}

func TestNestedColumnsValidateAndAllocate(t *testing.T) {
	paragraph := `{"type":"paragraph"}`
	column := func(block string) string { return `{"type":"column","content":[` + block + `]}` }
	layout := func(columns string) string { return `{"type":"columnLayout","content":[` + columns + `]}` }
	body := func(block string) json.RawMessage {
		return json.RawMessage(`{"version":1,"content":{"type":"doc","content":[` + block + `]}}`)
	}
	base := layout(column(paragraph) + "," + column(paragraph))
	nested := body(layout(column(base) + "," + column(paragraph)))
	_, entries, err := prepareBlocks(nested, true)
	must(t, err)
	if len(entries) != 9 || entries[0].kind != "columnLayout" || entries[1].kind != "column" || entries[2].kind != "columnLayout" {
		t.Fatalf("nested columns are missing from the catalog: %+v", entries)
	}
	for _, invalid := range []string{column(paragraph), layout(column(paragraph)), layout(column(paragraph) + "," + paragraph)} {
		if ValidateContent(body(invalid)) == nil {
			t.Errorf("invalid column structure accepted: %s", invalid)
		}
	}
}

func TestToggleBlocksValidateAndExtractTheirContents(t *testing.T) {
	id := strings.Repeat("a", 32)
	detail := `{"type":"details","attrs":{"blockId":"` + id + `"},"content":[{"type":"detailsSummary","content":[{"type":"text","text":"Summary"}]},{"type":"detailsContent","content":[{"type":"paragraph","content":[{"type":"text","text":"Folded text"}]}]}]}`
	body := func(block string) json.RawMessage {
		return json.RawMessage(`{"version":1,"content":{"type":"doc","content":[` + block + `]}}`)
	}
	prepared, entries, err := prepareBlocks(body(detail), true)
	must(t, err)
	if len(entries) != 2 || entries[0].id != id || entries[0].kind != "details" {
		t.Fatalf("toggle block missing stable addresses: %+v", entries)
	}
	text, _, err := extractOwnedText(prepared, id, true, 256)
	must(t, err)
	if !strings.Contains(text, "Summary") || !strings.Contains(text, "Folded text") {
		t.Fatalf("toggle content was not projected: %q", text)
	}
	for _, invalid := range []string{
		strings.Replace(detail, `"blockId":`, `"open":true,"blockId":`, 1),
		strings.Replace(detail, `"detailsSummary"`, `"paragraph"`, 1),
		`{"type":"detailsContent","content":[{"type":"paragraph"}]}`,
	} {
		if ValidateContent(body(invalid)) == nil {
			t.Errorf("invalid toggle accepted: %s", invalid)
		}
	}
}

func TestResourceAttachmentValidationAndRelations(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	doc := protocol.ResourceRef{Owner: ID, Type: "document", ID: strings.Repeat("a", 32)}
	block := protocol.ResourceRef{Owner: ID, Type: "block", ID: strings.Repeat("b", 32)}
	target := protocol.ResourceRef{Owner: "pavlith.drive", Type: "entry", ID: strings.Repeat("c", 32)}
	atom := fmt.Sprintf(`{"type":"resourceReference","attrs":{"uri":%q,"label":"private label"}}`, target.URI())
	attachment := func(children string) string {
		return fmt.Sprintf(`{"type":"resourceAttachment","attrs":{"blockId":%q},"content":[%s]}`, block.ID, children)
	}
	body := func(node string) json.RawMessage {
		return json.RawMessage(`{"version":1,"content":{"type":"doc","content":[` + node + `]}}`)
	}
	raw := body(attachment(atom))
	must(t, ValidateContent(raw))
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID}, Title: "Attachments", Content: raw}))
	got := readDocumentRelations(t, s, block).Edges
	want := []protocol.ResourceEdge{{Target: target, Kind: "references"}}
	if !slices.Equal(got, want) {
		t.Fatalf("attachment relations: %+v, want %+v", got, want)
	}
	for _, invalid := range []string{
		attachment(""),
		attachment(atom + "," + atom),
		attachment(`{"type":"paragraph"}`),
		attachment(strings.Replace(atom, `"attrs":`, `"marks":[],"attrs":`, 1)),
		attachment(strings.Replace(atom, `"label":`, `"payload":"bytes","label":`, 1)),
		attachment(strings.Replace(atom, target.URI(), "https://example.test/image.png", 1)),
	} {
		if ValidateContent(body(invalid)) == nil {
			t.Errorf("invalid attachment accepted: %s", invalid)
		}
	}
}

func TestResourceAttachmentLayout(t *testing.T) {
	atom := `{"type":"resourceReference","attrs":{"uri":"milo://pavlith.drive/entry/file","label":"File"}}`
	body := func(attrs string) json.RawMessage {
		return json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"resourceAttachment","attrs":` + attrs + `,"content":[` + atom + `]}]}}`)
	}
	for _, attrs := range []string{`{}`, `{"width":75,"align":"center","caption":"Diagram"}`, `{"width":25,"align":"right","caption":""}`} {
		if err := ValidateContent(body(attrs)); err != nil { t.Fatalf("valid layout rejected: %s: %v", attrs, err) }
	}
	for _, attrs := range []string{`{"width":24}`, `{"width":101}`, `{"width":50.5}`, `{"width":"50%"}`,
		`{"align":"url(x)"}`, `{"align":[]}`, `{"caption":null}`, `{"caption":"bad\u0000"}`, `{"caption":"` + strings.Repeat("x", 513) + `"}`} {
		if err := ValidateContent(body(attrs)); err == nil { t.Fatalf("invalid layout accepted: %s", attrs) }
	}
}

func TestBookmarkValidationAndOwnedText(t *testing.T) {
	body := func(address string) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"bookmark","attrs":{"blockId":%q,"url":%q,"title":"Project reference","description":"Architecture notes"}}]}}`, strings.Repeat("a", 32), address))
	}
	valid := body("https://example.com:443/docs?token=private")
	must(t, ValidateContent(valid))
	text, _, err := searchDocumentText(valid)
	must(t, err)
	if !strings.Contains(text, "Architecture notes") || strings.Contains(text, "private") {
		t.Fatalf("unexpected bookmark projection: %q", text)
	}
	for _, address := range []string{"javascript:alert(1)", "file:///etc/passwd", "data:text/html,x", "https://user@example.com", "https://example.com:0", "https://example.com:65536", "https://example.com/%zz", "https://example.com/a b", "https://example.com\\evil"} {
		if ValidateContent(body(address)) == nil {
			t.Fatalf("invalid bookmark accepted: %s", address)
		}
	}
}

func TestTableOfContentsValidationAndIdentity(t *testing.T) {
	id := strings.Repeat("a", 32)
	wrap := func(attrs string, suffix string) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[
			{"type":"heading","attrs":{"blockId":%q,"level":1},"content":[{"type":"text","text":"Introduction"}]},
			{"type":"tableOfContents","attrs":%s%s}]}}`, id, attrs, suffix))
	}
	must(t, ValidateContent(wrap(`{"blockId":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}`, "")))
	must(t, ValidateContent(wrap(`{}`, "")))
	for _, raw := range []json.RawMessage{
		wrap(`{"blockId":"cccccccccccccccccccccccccccccccc","items":["Introduction"]}`, ""),
		wrap(`{}`, `,"content":[{"type":"text","text":"stale heading"}]`),
		wrap(`{}`, `,"marks":[]`),
	} {
		if ValidateContent(raw) == nil {
			t.Fatalf("invalid table of contents accepted: %s", raw)
		}
	}
	text, _, err := searchDocumentText(wrap(`{"blockId":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}`, ""))
	must(t, err)
	if strings.Count(text, "Introduction") != 1 { t.Fatalf("duplicate indexed heading: %q", text) }
}
