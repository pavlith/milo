package backend

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestTemplateTransferRecoveryAndKnowledgeIsolation(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	c, id := strings.Repeat("a", 32), strings.Repeat("b", 32)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Collection"}))
	must(t, s.SaveTemplate(ctx, TemplateSaveRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 1}, TemplateID: id}, Title: "Template"}))
	raw := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + strings.Repeat("Шаблон ", 12000) + `"}]}]}}`)
	digest := sha256.Sum256(raw)
	header := BeginWrite{Ref: Ref{ID: id, Revision: 1}, TemplateCollection: c, CollectionRevision: 2, Title: "Updated template", Transfer: strings.Repeat("c", 32), Size: len(raw), SHA256: hex.EncodeToString(digest[:])}
	must(t, s.Begin(ctx, header))
	if s.Commit(ctx, TransferID{Transfer: header.Transfer}) == nil {
		t.Fatal("incomplete body committed")
	}
	for offset := 0; offset < len(raw); offset += WriteChunkBytes {
		must(t, s.Write(ctx, WriteChunk{Transfer: header.Transfer, Offset: offset, Data: base64.StdEncoding.EncodeToString(raw[offset:min(offset+WriteChunkBytes, len(raw))])}))
	}
	must(t, s.Commit(ctx, TransferID{Transfer: header.Transfer}))
	if s.Begin(ctx, header) == nil {
		t.Fatal("stale template body accepted")
	}
	h, err := s.TemplateReadHeader(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 2}, TemplateID: id})
	must(t, err)
	if h == nil || h.Revision != 2 || h.Title != "Updated template" {
		t.Fatalf("header: %+v", h)
	}
	bytes := []byte{}
	for offset := 0; offset < h.Size; offset += ReadChunkBytes {
		part, err := s.TemplateRead(ctx, ReadRequest{Ref: h.Ref, Offset: offset})
		must(t, err)
		chunk, err := base64.StdEncoding.DecodeString(part.Data)
		must(t, err)
		bytes = append(bytes, chunk...)
	}
	if !strings.Contains(string(bytes), "Шаблон") {
		t.Fatal("body missing")
	}
	// Recovery uses the existing transport but a separate identity namespace.
	header.TemplateCollection = ""
	header.CollectionRevision = 0
	header.ID = "template:" + id
	header.Revision = 2
	header.Recovery = true
	header.Transfer = strings.Repeat("d", 32)
	header.Title = ""
	must(t, s.Begin(ctx, header))
	for offset := 0; offset < len(raw); offset += WriteChunkBytes {
		must(t, s.Write(ctx, WriteChunk{Transfer: header.Transfer, Offset: offset, Data: base64.StdEncoding.EncodeToString(raw[offset:min(offset+WriteChunkBytes, len(raw))])}))
	}
	must(t, s.Commit(ctx, TransferID{Transfer: header.Transfer}))
	recovery, err := s.RecoveryHeader(ctx, documentID{ID: header.ID})
	must(t, err)
	if recovery == nil || recovery.Title != "" {
		t.Fatal("template recovery missing")
	}
	normal, err := s.RecoveryHeader(ctx, documentID{ID: id})
	must(t, err)
	if normal != nil {
		t.Fatal("template recovery collides with document")
	}
	shortcuts, err := s.PageShortcuts(ctx, ShortcutRequest{Kind: "draft"})
	must(t, err)
	if len(shortcuts) != 0 {
		t.Fatal("template recovery leaked into page sidebar")
	}
	for _, kind := range []string{"document", "record", "block"} {
		input, _ := json.Marshal(protocol.ResourceRef{Owner: ID, Type: kind, ID: id})
		result, err := s.ResolveKnowledge(ctx, input)
		must(t, err)
		var lookup protocol.ResourceLookup
		must(t, json.Unmarshal(result.Value, &lookup))
		if lookup.Status != "missing" {
			t.Fatalf("template leaked as %s", kind)
		}
	}
	var n int
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM knowledge_resource_changes WHERE resource_id=?", id).Scan(&n))
	if n != 0 {
		t.Fatal("template entered knowledge index")
	}
}

func TestConcurrentTemplateCreation(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	c := strings.Repeat("a", 32)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Collection"}))
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, char := range []string{"b", "c"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			<-start
			results <- s.SaveTemplate(ctx, TemplateSaveRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 1}, TemplateID: id}, Title: "Template"})
		}(strings.Repeat(char, 32))
	}
	close(start)
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("successful concurrent writes: %d", successes)
	}
	var n int
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM collection_templates").Scan(&n))
	if n != 1 {
		t.Fatal("partial concurrent write")
	}
}

func TestTemplateMetadataTransferAndConflictCopy(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	c, id := strings.Repeat("a", 32), strings.Repeat("b", 32)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Collection"}))
	cells := []CellChange{}
	for i := 0; i < 4; i++ {
		p := strings.Repeat(string(rune('c'+i)), 32)
		must(t, s.SaveProperty(ctx, PropertySaveRequest{Ref: Ref{ID: c, Revision: i + 1}, PropertyID: p, Name: "Field " + string(rune('A'+i)), Kind: "text", Create: true}))
		cells = append(cells, CellChange{PropertyID: p, Value: json.RawMessage(`"` + strings.Repeat("v", 2048) + `"`)})
	}
	must(t, s.SaveTemplate(ctx, TemplateSaveRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 5}, TemplateID: id}, Title: "Template"}))
	settings := TemplateSaveRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 6}, TemplateID: id, TemplateRevision: 1}, Title: " Template ", Description: "Updated defaults", Cells: cells}
	raw, err := json.Marshal(settings)
	must(t, err)
	digest := sha256.Sum256(raw)
	header := BeginWrite{Ref: Ref{ID: id, Revision: 1}, TemplateCollection: c, CollectionRevision: 6, TemplateMetadata: true, Title: " Template ", Transfer: strings.Repeat("1", 32), Size: len(raw), SHA256: hex.EncodeToString(digest[:])}
	must(t, s.Begin(ctx, header))
	for offset := 0; offset < len(raw); offset += WriteChunkBytes {
		must(t, s.Write(ctx, WriteChunk{Transfer: header.Transfer, Offset: offset, Data: base64.StdEncoding.EncodeToString(raw[offset:min(offset+WriteChunkBytes, len(raw))])}))
	}
	must(t, s.Commit(ctx, TransferID{Transfer: header.Transfer}))
	item, err := s.GetTemplate(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 7}, TemplateID: id})
	must(t, err)
	if item.Title!="Template"||item.Revision != 2 || len(item.Cells) != 4 || item.Description != "Updated defaults" {
		t.Fatal("settings transfer lost values")
	}
	raw = json.RawMessage(emptyTemplateBody)
	recovery := BeginWrite{Ref: Ref{ID: "template:" + id, Revision: 1}, Transfer: strings.Repeat("2", 32), Title: "Conflict draft", Recovery: true}
	must(t, s.saveRecovery(ctx, recovery, raw))
	copy := strings.Repeat("3", 32)
	must(t, s.CopyTemplateRecovery(ctx, TemplateRecoveryCopyRequest{TemplateCopyRequest: TemplateCopyRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 7}, TemplateID: id, TemplateRevision: 2}, NewTemplateID: copy, Title: "Recovered"}, Token: recovery.Transfer}))
	checkpoint, err := s.RecoveryHeader(ctx, documentID{ID: recovery.ID})
	must(t, err)
	if checkpoint != nil {
		t.Fatal("copied checkpoint not cleared")
	}
	item, err = s.GetTemplate(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 8}, TemplateID: copy})
	must(t, err)
	if item == nil || item.Title != "Recovered" || len(item.Cells) != 4 {
		t.Fatal("conflict copy missing")
	}
	var n int
	must(t, s.QueryRowContext(ctx, "SELECT count(*) FROM documents").Scan(&n))
	if n != 0 {
		t.Fatal("template recovery created a public document")
	}
}

func TestDeletedTemplateRecoveryRemainsSalvageable(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	c, id, copy, token := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)
	must(t, s.SaveCollection(ctx, CollectionSaveRequest{Ref: Ref{ID: c}, Title: "Collection"}))
	must(t, s.SaveTemplate(ctx, TemplateSaveRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 1}, TemplateID: id}, Title: "Template"}))
	must(t, s.saveRecovery(ctx, BeginWrite{Ref: Ref{ID: "template:" + id, Revision: 1}, Transfer: token, Title: "Draft", Recovery: true}, json.RawMessage(emptyTemplateBody)))
	must(t, s.DeleteTemplate(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 2}, TemplateID: id, TemplateRevision: 1}))
	must(t, s.CopyTemplateRecovery(ctx, TemplateRecoveryCopyRequest{TemplateCopyRequest: TemplateCopyRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 3}, TemplateID: id, TemplateRevision: 0}, NewTemplateID: copy, Title: "Recovered"}, Token: token}))
	item, err := s.GetTemplate(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 4}, TemplateID: copy})
	must(t, err)
	if item == nil || item.Title != "Recovered" {
		t.Fatal("deleted template draft lost")
	}
	item, err = s.GetTemplate(ctx, TemplateRef{Ref: Ref{ID: c, Revision: 4}, TemplateID: id})
	must(t, err)
	if item != nil {
		t.Fatal("deleted template revived")
	}
	if s.SaveTemplate(ctx, TemplateSaveRequest{TemplateRef: TemplateRef{Ref: Ref{ID: c, Revision: 4}, TemplateID: id}, Title: "Reused"}) == nil {
		t.Fatal("tombstoned template ID reused")
	}
}
