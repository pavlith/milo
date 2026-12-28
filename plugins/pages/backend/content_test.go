package backend

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestContentEnvelope(t *testing.T) {
	id := strings.Repeat("a", 32)
	valid := `{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"`+id+`"},"content":[{"type":"resourceReference","attrs":{"uri":"milo://example.notes/block/abc","label":"A"}},{"type":"text","text":"Hello","marks":[{"type":"bold"}]}]},{"type":"futureCollection","attrs":{"config":{"filter":[1,true,null]}}}]}}`
	for _, input := range []string{empty, valid} {
		must(t, ValidateContent(json.RawMessage(input)))
	}
	for _, input := range []string{
		`{"version":2,"content":{"type":"doc"}}`,
		`{"version":1,"version":1,"content":{"type":"doc"}}`,
		`{"version":1,"content":{"type":"doc","attrs":{"__proto__":{}}}}`,
		`{"version":1,"content":{"type":"doc","content":[{"type":"text"}]}}`,
		`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"bad"}}]}}`,
		`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"`+id+`"}},{"type":"heading","attrs":{"blockId":"`+id+`"}}]}}`,
		`{"version":1,"content":{"type":"doc","content":[{"type":"resourceReference","attrs":{"uri":"https://example.test","label":"A"}}]}}`,
		`{"version":1,"content":{"type":"doc","attrs":{"n":1e999}}}`,
		empty + " {}",
		strings.Repeat(" ", MaxContentBytes+1),
		`{"version":1,"content":{"type":"doc","attrs":{"nested":` + strings.Repeat("[", 70) + "0" + strings.Repeat("]", 70) + "}}}",
	} {
		if err := ValidateContent(json.RawMessage(input)); err == nil {
			t.Fatalf("invalid content accepted: %.160s", input)
		}
	}
}

func TestCollectionEmbedContent(t *testing.T) {
	collectionID, viewID := strings.Repeat("a", 32), strings.Repeat("b", 32)
	wrap := func(node string) json.RawMessage {
		return json.RawMessage(`{"version":1,"content":{"type":"doc","content":[` + node + `]}}`)
	}
	embed := func(attrs string) string {
		return `{"type":"collectionEmbed","attrs":` + attrs + `}`
	}
	for _, attrs := range []string{
		`{"collectionId":"` + collectionID + `"}`,
		`{"collectionId":"` + collectionID + `","viewId":null}`,
		`{"collectionId":"` + collectionID + `","viewId":"` + viewID + `"}`,
		`{"collectionId":"` + collectionID + `","blockId":"` + viewID + `"}`,
	} {
		must(t, ValidateContent(wrap(embed(attrs))))
	}
	for _, attrs := range []string{
		`{}`, `{"collectionId":"bad"}`, `{"collectionId":123}`,
		`{"collectionId":"` + collectionID + `","viewId":false}`,
		`{"collectionId":"` + collectionID + `","viewId":""}`,
		`{"collectionId":"` + collectionID + `","records":[]}`,
		`{"collectionId":"` + collectionID + `","blockId":"bad"}`,
	} {
		if ValidateContent(wrap(embed(attrs))) == nil {
			t.Fatalf("invalid embed accepted: %s", attrs)
		}
	}
	for _, extra := range []string{`,"content":[]`, `,"marks":[]`} {
		node := `{"type":"collectionEmbed","attrs":{"collectionId":"` + collectionID + `"}` + extra + `}`
		if ValidateContent(wrap(node)) == nil {
			t.Fatalf("invalid embed accepted: %s", node)
		}
	}
}

func TestCollectionEmbedPersistsWithoutCopyingRecords(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := openTest(t,ctx,dir)
	must(t, err)
	docID, collectionID, viewID := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	// A missing target must remain recoverable, not destroy a document.
	raw := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"collectionEmbed","attrs":{"collectionId":"` + collectionID + `","viewId":"` + viewID + `"}}]}}`)
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: docID}, Title: "Project", Content: raw}))
	must(t, s.Close())
	s, err = openTest(t,ctx,dir)
	must(t, err)
	defer s.Close()
	stored, err := s.Get(ctx, docID)
	must(t, err)
	if stored == nil { t.Fatal("missing document") }
	_, entries, err := prepareBlocks(stored.Content, false)
	must(t, err)
	if len(entries) != 1 || entries[0].kind != "collectionEmbed" {
		t.Fatalf("missing embed identity: %+v", entries)
	}
	var body map[string]any
	must(t, json.Unmarshal(stored.Content, &body))
	attrs := body["content"].(map[string]any)["content"].([]any)[0].(map[string]any)["attrs"].(map[string]any)
	if attrs["collectionId"] != collectionID || attrs["viewId"] != viewID || attrs["blockId"] != entries[0].id || len(attrs) != 3 {
		t.Fatalf("embed payload changed: %+v", attrs)
	}
	must(t, s.Delete(ctx, stored.Ref))
}

func TestTableCellGeometry(t *testing.T) {
	body := func(kind, attrs string) json.RawMessage {
		return json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"` + kind + `","attrs":` + attrs + `,"content":[{"type":"paragraph"}]}]}]}]}}`)
	}
	for _, kind := range []string{"tableCell", "tableHeader"} {
		must(t, ValidateContent(body(kind, `{"align":"left","colspan":2,"rowspan":1,"colwidth":[0,128]}`)))
		for _, invalid := range []string{
			`{"colwidth":[-1]}`, `{"colwidth":[10001]}`, `{"colwidth":[128.1]}`, `{"colwidth":"0,128"}`,
			`{"colspan":0}`, `{"rowspan":65}`, `{"align":"justify"}`, `{"style":"width:20px"}`,
		} {
			if ValidateContent(body(kind, invalid)) == nil {
				t.Errorf("invalid %s geometry accepted: %s", kind, invalid)
			}
		}
	}
}

func TestEditorPaletteValidation(t *testing.T) {
	for _, mark := range []string{"textColor", "highlight"} {
		body := func(background, color string) json.RawMessage {
			return json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"heading","attrs":{"background":` + background + `},"content":[{"type":"text","text":"Color","marks":[{"type":"` + mark + `","attrs":{"color":` + color + `}}]}]}]}}`)
		}
		must(t, ValidateContent(body(`"blue"`, `"red"`)))
		must(t, ValidateContent(body(`null`, `"amber"`)))
		for _, value := range []string{`"url(https://example.test/)"`, `true`, `"chartreuse"`} {
			if ValidateContent(body(value, `"green"`)) == nil || ValidateContent(body(`"green"`, value)) == nil {
				t.Errorf("unsupported editor color accepted: %s", value)
			}
		}
	}
}
