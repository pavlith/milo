package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestKnowledgeContentProjectsOnlyOwnedResources(t *testing.T) {
	ctx := t.Context()
	store, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer store.Close()

	id := func(digit string) string { return strings.Repeat(digit, 32) }
	doc, heading, body, collection, score, link, record, other, view := id("a"), id("b"), id("c"), id("d"), id("e"), id("f"), id("1"), id("2"), id("3")
	raw := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[
		{"type":"heading","attrs":{"blockId":%q,"level":2},"content":[{"type":"text","text":"Итог"}]},
		{"type":"paragraph","attrs":{"blockId":%q},"content":[{"type":"text","text":"Unrelated paragraph"},{"type":"resourceReference","attrs":{"uri":"milo://pavlith.task/task/hidden-target","label":"Private label"}}]}
	]}}`, heading, body))
	must(t, store.Save(ctx, SaveRequest{Ref: Ref{ID: doc}, Title: "Document", Content: raw}))
	must(t, store.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: collection}, Title: "Collection"}))
	must(t, store.SaveProperty(ctx, PropertySaveRequest{Ref: Ref{ID: collection, Revision: 1}, PropertyID: score, Name: "Score", Kind: "number", Create: true}))
	must(t, store.SaveProperty(ctx, PropertySaveRequest{Ref: Ref{ID: collection, Revision: 2}, PropertyID: link, Name: "Link", Kind: "reference", Create: true}))
	must(t, store.SaveRecord(ctx, RecordSaveRequest{
		Ref: Ref{ID: collection, Revision: 3}, RecordID: record, Title: "Selected", BlockID: body,
		Changes: []CellChange{
			{PropertyID: score, Value: json.RawMessage("42")},
			{PropertyID: link, Value: json.RawMessage(`"milo://pavlith.task/task/hidden-target"`)},
		},
	}))
	must(t, store.SaveRecord(ctx, RecordSaveRequest{Ref: Ref{ID: collection, Revision: 4}, RecordID: other, Title: "Hidden row"}))
	must(t, store.SaveView(ctx, ViewSaveRequest{
		ViewReadRequest: ViewReadRequest{Ref: Ref{ID: collection, Revision: 5}, ViewID: view},
		Title:           "Saved view",
		Config: CollectionViewConfig{Version: 1, Layout: "grid", Columns: []string{score}, Query: RecordViewSpec{
			Filter: &ViewFilter{Field: "title", Operator: "eq", Value: json.RawMessage(`"Filter secret"`)},
		}},
	}))

	read := func(kind, ident, revision string, maxBytes int) (protocol.ResourceContent, error) {
		t.Helper()
		req := protocol.ResourceContentRequest{
			Version: protocol.ResourceContentVersion, Ref: protocol.ResourceRef{Owner: ID, Type: kind, ID: ident},
			Revision: revision, MaxBytes: maxBytes,
		}
		raw, err := json.Marshal(req)
		must(t, err)
		res, err := store.KnowledgeContent(ctx, raw)
		var got protocol.ResourceContent
		if err == nil {
			must(t, protocol.Decode(res.Value, &got))
			if !got.ValidFor(req) || !got.Supported {
				t.Fatalf("invalid projection for %s: %+v", req.Ref.URI(), got)
			}
		}
		return got, err
	}
	document, err := read("document", doc, "1", 256)
	must(t, err)
	if document.Fragments[0].Text != "Heading: Итог" || !document.Fragments[0].Partial {
		t.Fatalf("document content: %+v", document)
	}
	block, err := read("block", heading, "1", 256)
	must(t, err)
	if block.Fragments[0].Text != "Heading: Итог" || block.Fragments[0].Partial {
		t.Fatalf("block content: %+v", block)
	}
	bounded, err := read("block", heading, "1", 12)
	must(t, err)
	if bounded.Fragments[0].Text != "Heading: И" || !bounded.Fragments[0].Partial || !utf8.ValidString(bounded.Fragments[0].Text) {
		t.Fatalf("bounded UTF-8 content: %+v", bounded)
	}
	row, err := read("record", record, "6:p3", 256)
	must(t, err)
	if row.Fragments[0].Text != "Selected\nCollection: Collection (milo://pavlith.document/collection/"+collection+")\nRecord revision: 1\nCollection revision: 6\nScore (number): 42" || !row.Fragments[0].Partial {
		t.Fatalf("record content: %+v", row)
	}
	schema, err := read("collection", collection, "6", 256)
	must(t, err)
	if schema.Fragments[0].Text != "Collection\nScore (number)\nLink (reference)" || !schema.Fragments[0].Partial {
		t.Fatalf("collection content: %+v", schema)
	}
	saved, err := read("view", view, "1", 256)
	must(t, err)
	if saved.Fragments[0].Text != "Saved view\nLayout: grid\nColumn count: 1\nSort fields: 0\nGrouped: false\nFiltered: true" || !saved.Fragments[0].Partial {
		t.Fatalf("view content: %+v", saved)
	}
	if _, err := read("record", record, "5:p3", 256); err == nil {
		t.Fatal("stale record revision accepted")
	}
	must(t, store.DeleteRecord(ctx, RecordDeleteRequest{Ref: Ref{ID: collection, Revision: 6}, RecordID: record, RecordRevision: 1}))
	if _, err := read("record", record, "7:p3", 256); err == nil {
		t.Fatal("deleted record returned content")
	}
}

func TestDocumentPassagesSelectPersistentBlocks(t *testing.T) {
	ctx := t.Context()
	store, err := openTest(t,ctx,t.TempDir())
	must(t,err)
	defer store.Close()
	doc, first, heading, body := strings.Repeat("a",32),strings.Repeat("b",32),strings.Repeat("c",32),strings.Repeat("d",32)
	raw := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[
		{"type":"paragraph","attrs":{"blockId":%q},"content":[{"type":"text","text":"Unrelated opening"}]},
		{"type":"heading","attrs":{"blockId":%q,"level":2},"content":[{"type":"text","text":"Release"}]},
		{"type":"paragraph","attrs":{"blockId":%q},"content":[{"type":"text","text":"Итог готов к выпуску"},{"type":"resourceReference","attrs":{"uri":"milo://pavlith.task/task/hidden-target","label":"Private label"}}]}
	]}}`,first,heading,body))
	must(t,store.Save(ctx,SaveRequest{Ref:Ref{ID:doc},Title:"Doc",Content:raw}))
	q := protocol.ResourceContentRequest{Version:1,Ref:protocol.ResourceRef{Owner:ID,Type:"document",ID:doc},Revision:"1",MaxBytes:256,MaxFragments:2,Query:"выпуску"}
	input, err := json.Marshal(q)
	must(t,err)
	response, err := store.KnowledgeContent(ctx,input)
	must(t,err)
	var got protocol.ResourceContent
	must(t,protocol.Decode(response.Value,&got))
	if !got.ValidFor(q) || got.Fragments[0].FragmentID != body || got.Fragments[0].Position == nil || *got.Fragments[0].Position != 2 ||
		!strings.Contains(got.Fragments[0].Text,"Итог") || len(got.Fragments) != 2 || got.Fragments[1].FragmentID != heading ||
		strings.Contains(string(response.Value),"Private label") || strings.Contains(string(response.Value),"hidden-target") {
		t.Fatalf("unexpected passages: %+v",got)
	}
	q.Revision = "old"
	input,err = json.Marshal(q)
	must(t,err)
	if _,err := store.KnowledgeContent(ctx,input); err == nil { t.Fatal("stale revision accepted") }
}

// The Documents package already registers the SQLite driver. Exercise the
// actual ephemeral FTS5 ranker rather than introducing a driver into the SDK.
func TestPassageRetrievalRankingUnicodeAndCancellation(t *testing.T) {
	ctx := t.Context()
	passages := []local.TextPassage{
		{Text: "Unrelated"},
		{Text: "итог"},
		{Heading: "Итог"},
		{Text: "Context neighbor"},
		{Text: "東京都の資料"},
	}
	ranked, err := local.RankTextPassages(ctx, "ИТОГ", passages, 2)
	if err != nil || len(ranked) != 2 || ranked[0] != 2 || ranked[1] != 1 {
		t.Fatalf("heading-weighted Unicode FTS: %v, %v", ranked, err)
	}
	for i := 0; i < 3; i++ {
		ranked, err = local.RankTextPassages(ctx, "東京", passages, 1)
		if err != nil || len(ranked) != 1 || ranked[0] != 4 {
			t.Fatalf("unsegmented Unicode fallback: %v, %v", ranked, err)
		}
	}
	selected, err := local.SelectTextPassages(ctx, "東京", passages, 2)
	if err != nil || len(selected) != 2 || selected[0] != 4 || selected[1] != 3 {
		t.Fatalf("bounded adjacent passage: %v, %v", selected, err)
	}
	ranked, err = local.RankTextPassages(ctx, `heading:Итог OR "missing"*`, passages, 2)
	if err != nil || len(ranked) != 2 || ranked[0] != 2 {
		t.Fatalf("literal FTS query: %v, %v", ranked, err)
	}
	selected, err = local.SelectTextPassages(ctx, "nomatch", passages, 2)
	if err != nil || len(selected) != 2 || selected[0] != 0 || selected[1] != 1 {
		t.Fatalf("deterministic no-match fallback: %v, %v", selected, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := local.RankTextPassages(cancelled, "Итог", passages, 2); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled ranking returned: %v", err)
	}
}
