package backend

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func relationInput(t *testing.T, ref protocol.ResourceRef) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(ref)
	must(t, err)
	return raw
}

func readDocumentRelations(t *testing.T, s *Store, ref protocol.ResourceRef) protocol.ResourceRelations {
	t.Helper()
	reply, err := s.KnowledgeRelations(t.Context(), relationInput(t, ref))
	must(t, err)
	if reply.Action != nil || strings.Contains(string(reply.Value), "private label") || strings.Contains(string(reply.Value), "private text") {
		t.Fatal("relation metadata leaked body or action")
	}
	var snapshot protocol.ResourceRelations
	must(t, protocol.Decode(reply.Value, &snapshot))
	if snapshot.Source != ref || snapshot.Edges == nil {
		t.Fatalf("invalid snapshot: %+v", snapshot)
	}
	return snapshot
}

func TestDocumentRelationsLifecycle(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := openTest(t,ctx,dir)
	must(t, err)
	defer func() { _ = s.Close() }()
	doc := protocol.ResourceRef{Owner: ID, Type: "document", ID: strings.Repeat("a", 32)}
	first := protocol.ResourceRef{Owner: ID, Type: "block", ID: strings.Repeat("b", 32)}
	second := protocol.ResourceRef{Owner: ID, Type: "block", ID: strings.Repeat("c", 32)}
	task := protocol.ResourceRef{Owner: "pavlith.task", Type: "task", ID: strings.Repeat("d", 32)}
	atom := func(ref protocol.ResourceRef) string {
		return fmt.Sprintf(`{"type":"resourceReference","attrs":{"uri":%q,"label":"private label"}}`, ref.URI())
	}
	raw := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[
 {"type":"heading","attrs":{"blockId":%q,"level":2},"content":[%s,%s,%s,%s,{"type":"text","text":"private text"}]},
 {"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","attrs":{"blockId":%q},"content":[%s]}]}]}
 ]}}`, first.ID, atom(task), atom(task), atom(second), atom(first), second.ID, atom(doc)))
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID}, Title: "Project", Content: raw}))
	check := func(ref protocol.ResourceRef, expected ...protocol.ResourceEdge) {
		t.Helper()
		got := readDocumentRelations(t, s, ref).Edges
		if len(got) != len(expected) {
			t.Fatalf("edges for %s: %+v, want %+v", ref.URI(), got, expected)
		}
		for i, edge := range expected {
			if got[i] != edge {
				t.Fatalf("edge %d: %+v, want %+v", i, got[i], edge)
			}
		}
	}
	check(doc, protocol.ResourceEdge{Target: first, Kind: "contains"}, protocol.ResourceEdge{Target: second, Kind: "contains"})
	check(first, protocol.ResourceEdge{Target: task, Kind: "references"}, protocol.ResourceEdge{Target: second, Kind: "references"})
	check(second, protocol.ResourceEdge{Target: doc, Kind: "references"})
	updated := json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":%q}}]}}`, first.ID))
	if err := s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID}, Title: "Stale", Content: updated}); err == nil {
		t.Fatal("stale write accepted")
	}
	check(first, protocol.ResourceEdge{Target: task, Kind: "references"}, protocol.ResourceEdge{Target: second, Kind: "references"})
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID, Revision: 1}, Title: "Project", Content: updated}))
	check(doc, protocol.ResourceEdge{Target: first, Kind: "contains"})
	check(first)
	if _, err := s.KnowledgeRelations(ctx, relationInput(t, second)); err == nil {
		t.Fatal("removed block returned a snapshot")
	}
	must(t, s.Close())
	s, err = openTest(t,ctx,dir)
	must(t, err)
	check(first)
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID, Revision: 2}, Title: "Project", Content: raw}))
	check(second, protocol.ResourceEdge{Target: doc, Kind: "references"})
	must(t, s.Delete(ctx, Ref{ID: doc.ID, Revision: 3}))
	for _, ref := range []protocol.ResourceRef{doc, first, second, {Owner: "other.plugin", Type: "block", ID: first.ID}} {
		if _, err := s.KnowledgeRelations(ctx, relationInput(t, ref)); err == nil {
			t.Fatalf("unavailable source returned snapshot: %+v", ref)
		}
	}
}

func TestDocumentRelationsRejectOversizedSnapshot(t *testing.T) {
	s, err := openTest(t,t.Context(),t.TempDir())
	must(t, err)
	defer s.Close()
	doc := protocol.ResourceRef{Owner: ID, Type: "document", ID: strings.Repeat("a", 32)}
	var nodes []string
	for i := 0; i <= protocol.MaxResourceEdges; i++ {
		nodes = append(nodes, fmt.Sprintf(`{"type":"paragraph","attrs":{"blockId":"%032x"}}`, i+1))
	}
	raw := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[` + strings.Join(nodes[:protocol.MaxResourceEdges], ",") + `]}}`)
	must(t, s.Save(t.Context(), SaveRequest{Ref: Ref{ID: doc.ID}, Title: "Large", Content: raw}))
	if got := readDocumentRelations(t, s, doc); len(got.Edges) != protocol.MaxResourceEdges {
		t.Fatalf("boundary: %d", len(got.Edges))
	}
	raw = json.RawMessage(`{"version":1,"content":{"type":"doc","content":[` + strings.Join(nodes, ",") + `]}}`)
	must(t, s.Save(t.Context(), SaveRequest{Ref: Ref{ID: doc.ID, Revision: 1}, Title: "Large", Content: raw}))
	if _, err := s.KnowledgeRelations(t.Context(), relationInput(t, doc)); err == nil {
		t.Fatal("partial snapshot accepted")
	}
}

func TestLegacyRelationsIgnoreArbitraryExtensionAttributes(t *testing.T) {
	doc := protocol.ResourceRef{Owner: ID, Type: "document", ID: strings.Repeat("a", 32)}
	raw := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"extension":{"type":"resourceReference","attrs":{"uri":"milo://pavlith.task/task/hidden"}}},"content":[{"type":"resourceReference","attrs":{"uri":"milo://pavlith.contact/contact/visible","label":"Contact"}}]}]}}`)
	got, err := documentRelations(doc, doc.ID, raw)
	must(t, err)
	if len(got.Edges) != 1 || got.Edges[0].Target.ID != "visible" || got.Edges[0].Kind != "references" {
		t.Fatalf("legacy snapshot: %+v", got)
	}
}

func TestDocumentRelationPagesPinnedToRevision(t *testing.T) {
	ctx := t.Context()
	s, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer s.Close()
	doc := protocol.ResourceRef{Owner: ID, Type: "document", ID: strings.Repeat("a", 32)}
	var nodes []string
	for i := 1; i <= 130; i++ {
		nodes = append(nodes, fmt.Sprintf(`{"type":"paragraph","attrs":{"blockId":"%032x"}}`, i))
	}
	raw := json.RawMessage(`{"version":1,"content":{"type":"doc","content":[` + strings.Join(nodes, ",") + `]}}`)
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID}, Title: "Large", Content: raw}))
	read := func(offset int, revision string) (protocol.ResourceRelationPage, error) {
		input, err := json.Marshal(protocol.ResourceRelationRequest{Source: doc, Revision: revision, Offset: offset})
		must(t, err)
		reply, err := s.KnowledgeRelationPage(ctx, input)
		if err != nil {
			return protocol.ResourceRelationPage{}, err
		}
		var page protocol.ResourceRelationPage
		must(t, protocol.Decode(reply.Value, &page))
		return page, nil
	}
	for offset, want := range map[int]int{0:64, 64:64, 128:2} {
		page, err := read(offset, "1")
		must(t, err)
		if len(page.Edges) != want || page.Revision != "1" || page.Offset != offset ||
			page.Edges[0].Target.ID != fmt.Sprintf("%032x", offset+1) ||
			(want == 64 && page.Next != offset+64) || (want < 64 && page.Next != 0) {
			t.Fatalf("page: %+v", page)
		}
	}
	must(t, s.Save(ctx, SaveRequest{Ref: Ref{ID: doc.ID, Revision: 1}, Title: "Changed", Content: raw}))
	if _, err := read(64, "1"); err == nil {
		t.Fatal("mixed revisions accepted")
	}
	if _, err := read(1, "2"); err == nil {
		t.Fatal("invalid offset accepted")
	}
}

func TestCollectionEmbedGraphIdentity(t *testing.T) {
	s,err:=openTest(t,t.Context(),t.TempDir())
	must(t,err)
	defer s.Close()
	doc:=protocol.ResourceRef{Owner:ID,Type:"document",ID:strings.Repeat("a",32)}
	block:=protocol.ResourceRef{Owner:ID,Type:"block",ID:strings.Repeat("b",32)}
	collection:=protocol.ResourceRef{Owner:ID,Type:"collection",ID:strings.Repeat("c",32)}
	raw:=json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"collectionEmbed","attrs":{"blockId":%q,"collectionId":%q}}]}}`,block.ID,collection.ID))
	must(t,s.Save(t.Context(),SaveRequest{Ref:Ref{ID:doc.ID},Title:"Project",Content:raw}))
	if got:=readDocumentRelations(t,s,doc).Edges;len(got)!=1 || got[0]!=(protocol.ResourceEdge{Target:block,Kind:"contains"}) { t.Fatalf("document edges: %+v",got) }
	if got:=readDocumentRelations(t,s,block).Edges;len(got)!=1 || got[0]!=(protocol.ResourceEdge{Target:collection,Kind:"embeds"}) { t.Fatalf("embed edges: %+v",got) }
	must(t,s.Save(t.Context(),SaveRequest{Ref:Ref{ID:doc.ID,Revision:1},Title:"Project",Content:json.RawMessage(empty)}))
	if _,err:=s.KnowledgeRelations(t.Context(),relationInput(t,block));err==nil { t.Fatal("deleted embed resolved") }
}
