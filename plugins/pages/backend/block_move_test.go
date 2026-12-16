package backend

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestMoveBlockRetainsIdentityAndUpdatesKnowledge(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	t.Cleanup(func() { _ = s.Close() })
	from := protocol.ResourceRef{Owner: ID, Type: "document", ID: strings.Repeat("a", 32)}
	into := protocol.ResourceRef{Owner: ID, Type: "document", ID: strings.Repeat("b", 32)}
	block := protocol.ResourceRef{Owner: ID, Type: "block", ID: strings.Repeat("c", 32)}
	reference := protocol.ResourceRef{Owner: ID, Type: "document", ID: strings.Repeat("d", 32)}
	body := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":%q},"content":[{"type":"text","text":"Moved text"},{"type":"resourceReference","attrs":{"uri":%q,"label":"Citation"}}]}]}}`, block.ID, reference.URI()))
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: from.ID}, Title: "Source", Content: body}))
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: from.ID, Revision: 1}, Title: "Source", Content: body}))
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: into.ID}, Title: "Destination", Content: json.RawMessage(empty)}))
	var before int64
	must(t, s.QueryRowContext(ctx, `SELECT MAX(sequence) FROM knowledge_resource_changes`).Scan(&before))
	request := BlockMoveRequest{Source: Ref{ID: from.ID, Revision: 2}, Destination: Ref{ID: into.ID, Revision: 2}, BlockID: block.ID}
	if err := s.MoveBlock(ctx, request); err == nil {
		t.Fatal("accepted a stale destination revision")
	}
	request.Destination.Revision = 1
	must(t, s.MoveBlock(ctx, request))
	metadata, err := s.BlockMetadata(ctx, block.ID)
	must(t, err)
	if metadata == nil || metadata.DocumentID != into.ID || metadata.Revision != 3 {
		t.Fatalf("moved block was not resolved at the destination: %+v", metadata)
	}
	source, err := s.Get(ctx, from.ID)
	must(t, err)
	if source == nil || source.Revision != 3 || strings.Contains(string(source.Content), block.ID) {
		t.Fatalf("source still contains the moved block: %+v", source)
	}
	if slices.Contains(readDocumentRelations(t, s, from).Edges, protocol.ResourceEdge{Target: block, Kind: "contains"}) ||
		!slices.Contains(readDocumentRelations(t, s, into).Edges, protocol.ResourceEdge{Target: block, Kind: "contains"}) ||
		!slices.Contains(readDocumentRelations(t, s, block).Edges, protocol.ResourceEdge{Target: reference, Kind: "references"}) {
		t.Fatal("move lost containment or reference edges")
	}
	contentRequest := protocol.ResourceContentRequest{Version: protocol.ResourceContentVersion, Ref: block, Revision: "3", MaxBytes: 256}
	raw, err := json.Marshal(contentRequest)
	must(t, err)
	result, err := s.KnowledgeContent(ctx, raw)
	must(t, err)
	var content protocol.ResourceContent
	must(t, protocol.Decode(result.Value, &content))
	if !content.ValidFor(contentRequest) || len(content.Fragments) == 0 || !strings.Contains(content.Fragments[0].Text, "Moved text") {
		t.Fatalf("moved block content is no longer available for citations: %+v", content)
	}
	for _, key := range []protocol.ResourceRef{from, into, block} {
		var version int64
		must(t, s.QueryRowContext(ctx, `SELECT sequence FROM knowledge_resource_changes WHERE resource_type=? AND resource_id=?`, key.Type, key.ID).Scan(&version))
		if version <= before {
			t.Errorf("missing index change for %s", key.URI())
		}
	}
	if err := s.MoveBlock(ctx, request); err == nil {
		t.Fatal("repeating the old move changed documents")
	}
}

func TestMoveBlockRollsBackWhenDestinationExceedsBodyLimit(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	t.Cleanup(func() { _ = s.Close() })
	source := Ref{ID: strings.Repeat("a", 32), Revision: 1}
	destination := Ref{ID: strings.Repeat("b", 32), Revision: 1}
	blockID := strings.Repeat("c", 32)
	for _, item := range []struct{ id, block string }{{source.ID, blockID}, {destination.ID, strings.Repeat("d", 32)}} {
		body := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":%q},"content":[{"type":"text","text":%q}]}]}}`, item.block, strings.Repeat("x", MaxContentBytes/2)))
		must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: item.id}, Title: "Page", Content: body}))
	}
	var before int64
	must(t, s.QueryRowContext(ctx, `SELECT MAX(sequence) FROM knowledge_resource_changes`).Scan(&before))
	if err := s.MoveBlock(ctx, BlockMoveRequest{Source: source, Destination: destination, BlockID: blockID}); err == nil {
		t.Fatal("accepted a move exceeding the destination body limit")
	}
	for _, ref := range []Ref{source, destination} {
		header, err := s.ReadHeader(ctx, ref.ID)
		must(t, err)
		if header == nil || header.Ref != ref {
			t.Errorf("failed move changed a document revision: %+v", header)
		}
	}
	metadata, err := s.BlockMetadata(ctx, blockID)
	must(t, err)
	if metadata == nil || metadata.DocumentID != source.ID {
		t.Errorf("failed move changed the block owner: %+v", metadata)
	}
	var after int64
	must(t, s.QueryRowContext(ctx, `SELECT MAX(sequence) FROM knowledge_resource_changes`).Scan(&after))
	if after != before {
		t.Fatal("failed move published index changes")
	}
}
